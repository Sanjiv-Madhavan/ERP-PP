package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

func ListPlants(db *sql.DB) http.HandlerFunc {
	type row struct{ Code, Name, Timezone string }
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT code, name, timezone FROM mrp.plants ORDER BY code`)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		var out []row
		for rows.Next() {
			var x row
			if err := rows.Scan(&x.Code, &x.Name, &x.Timezone); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			out = append(out, x)
		}
		json.NewEncoder(w).Encode(out)
	}
}

func ListMaterials(db *sql.DB) http.HandlerFunc {
	type row struct{ Code, Description, Type, UOM string }
	return func(w http.ResponseWriter, r *http.Request) {
		plant := r.URL.Query().Get("plant")
		q := `
      SELECT m.code, m.description, m.type, m.uom
      FROM mrp.materials m
      WHERE NOT EXISTS (
        SELECT 1 FROM mrp.material_plant mp WHERE mp.material_id = m.id
      )`
		args := []any{}
		if plant != "" {
			q = `
        SELECT m.code, m.description, m.type, m.uom
        FROM mrp.materials m
        JOIN mrp.material_plant mp ON mp.material_id=m.id
        JOIN mrp.plants p ON p.id=mp.plant_id
        WHERE p.code=$1
        ORDER BY m.code`
			args = append(args, plant)
		}
		rows, err := db.Query(q, args...)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		var out []row
		for rows.Next() {
			var x row
			if err := rows.Scan(&x.Code, &x.Description, &x.Type, &x.UOM); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			out = append(out, x)
		}
		json.NewEncoder(w).Encode(out)
	}
}
