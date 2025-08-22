package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func ListBOMHeaderComponents(db *sql.DB) http.HandlerFunc {
	type Root struct {
		ParentCode string `json:"parent"`
		ChildCode  string `json:"child"`
		Qty_per    string `json:"qty_per"`
		Scrap_pct  string `json:"scrap_pct"`
		IsPhantom  string `json:"is_phantom"`
		Status     string `json:"status"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		plantCode := r.Context().Value("plant").(string)
		materialList := r.Context().Value("materialCodes").([]string)
		const q = `
SELECT
  p.code AS parent,
  c.code AS child,
  bi.qty_per::float8,
  COALESCE(bi.scrap_pct,0)::float8 AS scrap_pct,
  bi.is_phantom,
  bh.status
FROM mrp.bom_headers bh
JOIN mrp.materials     p  ON p.id  = bh.material_id
JOIN mrp.bom_items     bi ON bi.header_id = bh.id
JOIN mrp.materials     c  ON c.id  = bi.component_material_id
JOIN mrp.plants        pl ON pl.id = bh.plant_id
WHERE pl.code = $1
  AND p.code = ANY($2::text[])              -- <— multi-parent filter
  AND bh.usage = 1
  AND bh.status = 'RELEASED'
  AND bh.valid_from <= CURRENT_DATE
  AND (bh.valid_to IS NULL OR bh.valid_to > CURRENT_DATE)
ORDER BY parent, child;`

		// With pgx stdlib this usually works directly with []string.
		// If you’re on lib/pq, wrap with pq.Array(materialList).
		rows, err := db.QueryContext(r.Context(), q, plantCode, materialList)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var out []Root
		for rows.Next() {
			var x Root
			if err := rows.Scan(&x.ParentCode, &x.ChildCode, &x.Qty_per, &x.Scrap_pct, &x.IsPhantom, &x.Status); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			out = append(out, x)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	}
}

func BOMExplode(db *sql.DB) http.HandlerFunc {
	type Node struct {
		Level    int     `json:"level"`
		Parent   string  `json:"parent"`
		Material string  `json:"material"`
		Factor   float64 `json:"factor"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		mat := chi.URLParam(r, "materialCode")
		plant := r.URL.Query().Get("plant")
		qtyStr := r.URL.Query().Get("qty")
		if plant == "" {
			http.Error(w, "plant required", 400)
			return
		}
		qty := 1.0
		if qtyStr != "" {
			if f, err := strconv.ParseFloat(qtyStr, 64); err == nil {
				qty = f
			}
		}

		const sqlCTE = `
WITH RECURSIVE
-- 1) Resolve the plant we’re working in
p AS (
  SELECT id AS plant_id
  FROM mrp.plants
  WHERE code = $1   -- change to your plant code
),

-- 2) Pull all parent→child edges for this plant’s RELEASED production BOMs
edges AS (
  SELECT
    h.material_id            AS parent_id,
    bi.component_material_id AS child_id,
    bi.qty_per::numeric      AS qty_per,
    COALESCE(bi.scrap_pct,0)::numeric AS scrap_pct
  FROM mrp.bom_headers h
  JOIN mrp.bom_items bi ON bi.header_id = h.id
  JOIN p ON p.plant_id = h.plant_id
  WHERE h.usage = 1
    AND h.status = 'RELEASED'
),

-- 3) Identify the header we’re exploding and its base quantity
hdr AS (
  SELECT
    h.material_id,
    m.code        AS header_code,
    h.base_qty::numeric
  FROM mrp.bom_headers h
  JOIN mrp.materials m ON m.id = h.material_id
  JOIN p ON p.plant_id = h.plant_id
  WHERE m.code = $2   -- change to your header code
    AND h.usage = 1
    AND h.status = 'RELEASED'
),

-- 4) Recursive traversal: walk down the BOM graph
bt(lvl, parent_id, node_id, factor, path) AS (
  -- 4a) Anchor (seed): header at level 0
  SELECT
    0 AS lvl,
    h.material_id AS parent_id,
    h.material_id AS node_id,
    ($3::numeric / h.base_qty) AS factor,   -- change 1000 to your required qty
    ARRAY[h.material_id]::uuid[] AS path
  FROM hdr h

  UNION ALL

  -- 4b) Recursive step: descend into children
  SELECT
    bt.lvl + 1,
    bt.node_id,
    e.child_id,
    bt.factor * (e.qty_per / NULLIF(1.0 - e.scrap_pct, 0)),
    bt.path || e.child_id
  FROM bt
  JOIN edges e ON e.parent_id = bt.node_id
  WHERE NOT e.child_id = ANY(bt.path)   -- cycle guard
),

-- 5) Map IDs to material codes
out AS (
  SELECT
    bt.lvl,
    pm.code AS parent_code,
    cm.code AS node_code,
    bt.factor
  FROM bt
  JOIN mrp.materials pm ON pm.id = bt.parent_id
  JOIN mrp.materials cm ON cm.id = bt.node_id
)

-- 6) Emit only real children
SELECT lvl, parent_code, node_code, factor
FROM out
WHERE lvl > 0
ORDER BY lvl, node_code;

`
		rows, err := db.Query(sqlCTE, plant, mat, qty)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		var out []Node
		for rows.Next() {
			var n Node
			if err := rows.Scan(&n.Level, &n.Parent, &n.Material, &n.Factor); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			out = append(out, n)
		}
		json.NewEncoder(w).Encode(out)
	}
}
