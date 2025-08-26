// internal/http/handlers/mrp_shortages.go
package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/sanjivmadhavan/ERP-PP/internal/mrp"
)

func ShortageHandler(db *sql.DB) http.HandlerFunc {
	type resp struct {
		OpeningPAB float32         `json:"opening_pab"`
		Ledger     []mrp.LedgerRow `json:"ledger"`
		Shortage   []mrp.Shortage  `json:"shortage"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		plant := r.URL.Query().Get("plant")
		mat := r.URL.Query().Get("material")
		fromS := r.URL.Query().Get("from")
		toS := r.URL.Query().Get("to")
		if plant == "" || mat == "" || fromS == "" || toS == "" {
			http.Error(w, "plant, material, from, to required", 400)
			return
		}
		from, _ := time.Parse("2006-01-02", fromS)
		to, _ := time.Parse("2006-01-02", toS)

		out, err := mrp.ComputeShortages(db, r.Context(), mat, plant, from, to)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(resp(out))
	}
}
