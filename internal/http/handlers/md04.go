package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

func MD04(db *sql.DB) http.HandlerFunc {
	type Row struct {
		Date  string  `json:"date"`
		Kind  string  `json:"kind"`
		Delta float64 `json:"delta"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		plant := r.URL.Query().Get("plant")
		mat := r.URL.Query().Get("material")
		if plant == "" || mat == "" {
			http.Error(w, "plant & material required", 400)
			return
		}

		const q = `
WITH opening AS (
  SELECT CURRENT_DATE::date AS d,
         (s.quantity - mp.safety_stock)::numeric AS delta,
         'OPENING_STOCK' AS kind
  FROM mrp.stocks s
  JOIN mrp.material_plant mp ON mp.material_id=s.material_id AND mp.plant_id=s.plant_id
  JOIN mrp.materials m ON m.id=s.material_id
  JOIN mrp.plants   p ON p.id=s.plant_id
  WHERE m.code=$1 AND p.code=$2
),
issues AS (
  SELECT date AS d, -quantity::numeric AS delta, 'PIR' AS kind
  FROM mrp.pir pi
  JOIN mrp.materials m ON m.id=pi.material_id
  JOIN mrp.plants   p ON p.id=pi.plant_id
  WHERE m.code=$1 AND p.code=$2 AND pi.is_released
  UNION ALL
  SELECT soi.req_date, -soi.quantity::numeric, 'SALES_ORDER'
  FROM mrp.sales_order_items soi
  JOIN mrp.sales_orders so ON so.id=soi.so_id
  JOIN mrp.materials m ON m.id=soi.material_id
  JOIN mrp.plants   p ON p.id=so.plant_id
  WHERE m.code=$1 AND p.code=$2
),
receipts AS (
  SELECT finish_date AS d, qty::numeric, pr.type::text AS kind
  FROM mrp.proposals pr
  JOIN mrp.materials m ON m.id=pr.material_id
  JOIN mrp.plants   p ON p.id=pr.plant_id
  WHERE m.code=$1 AND p.code=$2
)
SELECT d, kind, delta
FROM (
  SELECT * FROM opening
  UNION ALL SELECT * FROM issues
  UNION ALL SELECT * FROM receipts
) x
WHERE d IS NOT NULL
ORDER BY d, kind;
`
		rows, err := db.Query(q, mat, plant)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		var out []Row
		for rows.Next() {
			var r Row
			if err := rows.Scan(&r.Date, &r.Kind, &r.Delta); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			out = append(out, r)
		}
		json.NewEncoder(w).Encode(out)
	}
}
