package mrp

import (
	"context"
	"database/sql"
	"sort"
	"time"
)

type LedgerRow struct {
	Date  time.Time
	Kind  string
	Delta float32
}

type Shortage struct {
	Date   time.Time
	Amount float32
}

type Shortages struct {
	OpeningPAB float32
	Ledger     []LedgerRow
	Shortage   []Shortage
}

func ComputeShortages(sqldb *sql.DB, ctx context.Context, materialCode, plantCode string, fromDate, toDate time.Time) (Shortages, error) {
	var short Shortages
	var q = `
		select m.id, s.quantity, p.id from mrp.materials m
		join mrp.stocks s on m.id = s.material_id
		join mrp.plants p on p.id = s.plant_id
		where m.code = $1 and p.code = $2
		`
	var opening float32
	var materialID string
	var plantID string
	if err := sqldb.QueryRowContext(ctx, q, materialCode, plantCode).
		Scan(&materialID, &opening, &plantID); err != nil {
		return short, err
	}
	q = `
	select mp.safety_stock from mrp.materials m
	join mrp.material_plant mp on mp.material_id = m.id
	join mrp.plants p on mp.plant_id = p.id
	where m.id = $1 and p.id = $2
	`
	var safetyStock float32
	if err := sqldb.QueryRowContext(ctx, q, materialID, plantID).
		Scan(&safetyStock); err != nil {
		return short, err
	}
	PAB := opening - safetyStock
	short.OpeningPAB = PAB
	short.Ledger = append(short.Ledger, LedgerRow{
		Date:  time.Now(),
		Kind:  "OPENING_PAB",
		Delta: short.OpeningPAB,
	})

	q = `
	select p."date", sum(p.quantity) from mrp.materials m
	join mrp.pir p on p.material_id = m.id
	join mrp.plants pl on pl.id = p.plant_id
	where p."date" between $1 and $2 and m.id=$3 group by p.date
	`
	issues := map[time.Time]float32{}
	receipts := map[time.Time]float32{}

	rows, err := sqldb.QueryContext(ctx, q, fromDate, toDate, materialID)
	if err != nil {
		return short, err
	}
	for rows.Next() {
		var d time.Time
		var amt float32
		if err := rows.Scan(&d, &amt); err != nil {
			return short, err
		}
		issues[d] += amt
		short.Ledger = append(short.Ledger, LedgerRow{Date: d, Kind: "PIR", Delta: -amt})
	}
	rows.Close()

	q = `
	SELECT soi.req_date, SUM(soi.quantity)
	FROM mrp.sales_order_items soi
	JOIN mrp.sales_orders so ON so.id=soi.so_id
	WHERE soi.material_id=$1 AND so.plant_id=$2 AND soi.status='OPEN'
	AND soi.req_date BETWEEN $3 AND $4
    GROUP BY soi.req_date
	`
	rows, err = sqldb.QueryContext(ctx, q, materialID, plantID, fromDate, toDate)
	if err != nil {
		return short, err
	}
	for rows.Next() {
		var d time.Time
		var amt float32
		if err := rows.Scan(&d, &amt); err != nil {
			return short, err
		}
		issues[d] += amt
		short.Ledger = append(short.Ledger, LedgerRow{Date: d, Kind: "SALES_ORDER", Delta: -amt})
	}
	rows.Close()

	var uniq = make(map[time.Time]struct{})
	for d := range issues {
		uniq[d] = struct{}{}
	}
	for d := range receipts {
		uniq[d] = struct{}{}
	}
	dates := make([]time.Time, 0, len(uniq))
	for d := range uniq {
		dates = append(dates, d)
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })

	for _, d := range dates {
		PAB += receipts[d] - issues[d]
		if PAB < 0 {
			short.Shortage = append(short.Shortage, Shortage{Date: d, Amount: -PAB})
		}
	}
	return short, nil
}
