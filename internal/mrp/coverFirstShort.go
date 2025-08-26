package mrp

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/sanjivmadhavan/ERP-PP/internal/schedule"
)

type ProposalOut struct {
	ID          string
	Material    string
	Plant       string
	Type        string // PLANNED_ORDER | PURCHASE_REQ
	Qty         float32
	StartDate   time.Time
	FinishDate  time.Time
	ShortageOn  time.Time
	ShortageQty float32
}

func CoverShortage(ctx context.Context, db *sql.DB, plantCode string, materialCode string, fromDate time.Time, toDate time.Time) (*ProposalOut, bool, error) {
	var proposal ProposalOut
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, false, err
	}
	defer func() {
		if err != nil {
			_ = tx.Commit()
		} else {
			_ = tx.Rollback()
		}
	}()

	var (
		materialID, plantID, procurementType, plantTZ     string
		grDays, purchProcDays, timeFenceDays, inhouseDays int
	)
	err = tx.QueryRowContext(ctx, `
		SELECT m.id, p.id, mp.procurement_type, mp.gr_days, mp.purch_proc_days, mp.time_fence_days,
				COALESCE(r.total_lead_time_days, mp.inhouse_days) AS inhouse_days,
				p.timezone
		FROM mrp.materials m
		JOIN mrp.material_plant mp ON mp.material_id=m.id
		JOIN mrp.plants p ON p.id=mp.plant_id
		LEFT JOIN mrp.routings r ON r.material_id=m.id AND r.plant_id=p.id
		WHERE m.code=$1 AND p.code=$2
		FOR UPDATE of mp`, materialCode, plantCode).
		Scan(&materialID, &plantID, &procurementType, &grDays, &purchProcDays, &timeFenceDays, &inhouseDays, &plantTZ)
	if err != nil {
		return nil, false, err
	}
	shot, err := ComputeShortages(db, ctx, materialCode, plantCode, fromDate, toDate)
	if err != nil {
		return nil, false, err
	}
	if len(shot.Shortage) == 0 {
		return nil, true, nil
	}
	qty := shot.Shortage[0].Amount
	if qty <= 0 {
		return nil, false, errors.New("non-positive shortage qty")
	}

	orderType := "PLANNED_ORDER"
	var vendorId string
	var planned_delivery_days int
	sourceVendor := sql.NullString{}
	if procurementType == "F" || procurementType == "X" {

		e := tx.QueryRowContext(ctx, `
		SELECT s.vendor_id::text, s.planned_delivery_days
		FROM mrp.sources s
		WHERE s.material_id=$1 AND s.is_active
		ORDER BY s.planned_delivery_days NULLS LAST
		LIMIT 1`, materialID).Scan(&vendorId, &planned_delivery_days)
		if e == nil {
			orderType = "PURCHASE_REQ"
			sourceVendor.String = vendorId
			sourceVendor.Valid = true
		}
	} else if procurementType == "F" {
		return nil, false, errors.New("no vendor source")
	}
	pc, _ := schedule.NewPlantClock(plantTZ)
	var sched schedule.Schedule
	req := shot.Shortage[0].Date // need-by (available-on) day

	if orderType == "PURCHASE_REQ" {
		sched = pc.ScheduleExternal(schedule.ExternalInput{
			ReqDate:         req,                   // the need-by (available) date
			GRDays:          grDays,                // goods receipt buffer
			PlannedDelivery: planned_delivery_days, // vendor delivery days from Sources
			PurchProcDays:   purchProcDays,         // PO admin lead time
			TimeFenceDays:   timeFenceDays,         // near-term freeze horizon
			TodayUTC:        time.Now(),            // current instant in UTC
		})
	} else {
		var floatBefore, floatAfter int
		_ = tx.QueryRowContext(ctx, `
		SELECT COALESCE(r.float_before_days,0), COALESCE(r.float_after_days,0)
		FROM mrp.routings r WHERE r.material_id=$1 AND r.plant_id=$2`,
			materialID, plantID).Scan(&floatBefore, &floatAfter)

		sched = pc.ScheduleInhouse(schedule.InhouseInput{
			ReqDate:         req,
			GRDays:          grDays,
			TotalLeadDays:   inhouseDays, // from routing.total_lead_time or mp.inhouse_days
			FloatBeforeDays: floatBefore,
			FloatAfterDays:  floatAfter,
			TimeFenceDays:   timeFenceDays,
			TodayUTC:        time.Now(),
		})
	}
	peg := map[string]any{
		"reason":       "cover_shortage",
		"shortageDate": shot.Shortage[0].Date.Format("2006-01-02"),
		"shortageQty":  shot.Shortage[0].Amount,
		"openingPAB":   shot.OpeningPAB,
		"is_forwarded": sched.IsForwarded,
		"is_late":      sched.IsLate,
	}
	pegJSON, _ := json.Marshal(peg)

	var proposalID string
	err = tx.QueryRowContext(ctx, `
	INSERT INTO MRP.PROPOSALS(material_id, plant_id, type, qty, start_date, finish_date, status, pegged_json)
	VALUES ($1,$2,$3,$4,$5::date,$6::date,'PROPOSED',$7::jsonb)
	RETURNING id`, materialID, plantID, orderType, qty, sched.StartDate, sched.FinishDate, pegJSON).Scan(&proposalID)
	if err != nil {
		return nil, false, errors.New("unable to proceed with the proposal")
	}
	out := &ProposalOut{
		ID:          proposalID,
		Material:    materialCode,
		Plant:       plantCode,
		Type:        orderType,
		Qty:         proposal.Qty,
		StartDate:   sched.StartDate,
		FinishDate:  sched.FinishDate,
		ShortageOn:  shot.Shortage[0].Date,
		ShortageQty: shot.Shortage[0].Amount,
	}
	return out, false, nil
}
