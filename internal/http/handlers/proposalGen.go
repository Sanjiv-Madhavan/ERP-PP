package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/sanjivmadhavan/ERP-PP/internal/mrp"
)

func CreateShortageProposal(db *sql.DB) http.HandlerFunc {
	type resp struct {
		Status string      `json:"status"`
		Data   interface{} `json:"Data"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		plant := r.URL.Query().Get("plant")
		material := r.URL.Query().Get("material")
		fromS := r.URL.Query().Get("from")
		toS := r.URL.Query().Get("to")

		if plant == "" || material == "" {
			http.Error(w, "plant, material, from, to required", 400)
			return
		}

		var from, to time.Time
		var err error
		nowUTC := time.Now()
		if fromS != "" {
			from, err = time.Parse("2006-01-02", fromS)
			if err != nil {
				http.Error(w, "invalid from date", http.StatusBadRequest)
				return
			}
		} else {
			from = nowUTC
		}

		if toS != "" {
			to, err = time.Parse("2006-01-02", toS)
			if err != nil {
				http.Error(w, "invalid to date", http.StatusBadRequest)
				return
			}
		} else {
			to = from.AddDate(0, 1, 0) // default 1 month ahead
		}
		proposalOut, noShortage, err := mrp.CoverShortage(r.Context(), db, plant, material, from, to)
		if err != nil {
			http.Error(w, "unable to create proposals", http.StatusInternalServerError)
			return
		}
		if noShortage {
			json.NewEncoder(w).Encode(resp{Status: "no_shortage"})
			return
		} else {
			json.NewEncoder(w).Encode(resp{Status: "proposal_created", Data: proposalOut})
			return
		}
	}
}
