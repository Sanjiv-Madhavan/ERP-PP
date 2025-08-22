package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/sanjivmadhavan/ERP-PP/internal/constants"
	"github.com/sanjivmadhavan/ERP-PP/internal/models"
)

func ValidateListBOMHeaderComponents(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var requestPayload models.BOMComponentsRequest
		if err := json.NewDecoder(r.Body).Decode(&requestPayload); err != nil {
			http.Error(w, "check the json payload", http.StatusBadRequest)
			return
		}
		if len(requestPayload.MaterialCodes) == 0 {
			http.Error(w, "material codes empty", http.StatusBadRequest)
			return
		}
		if requestPayload.Plant == "" {
			http.Error(w, "plant code empty", http.StatusBadRequest)
			return
		}
		var seen = make(map[string]struct{}, len(requestPayload.MaterialCodes))
		var uniq = make([]string, 0, len(requestPayload.MaterialCodes))
		for _, m := range requestPayload.MaterialCodes {
			m = strings.TrimSpace(m)
			if m == "" {
				continue
			}
			if _, ok := seen[m]; ok {
				continue
			}
			seen[m] = struct{}{}
			uniq = append(uniq, m)
			if len(uniq) > constants.MaxMaterials {
				http.Error(w, "too many materials", http.StatusBadRequest)
				return
			}
		}
		ctx := context.WithValue(r.Context(), "materialCodes", uniq)
		ctx = context.WithValue(ctx, "plant", requestPayload.Plant)
		next(w, r.WithContext(ctx))
	}
}
