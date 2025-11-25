package events

import (
	"encoding/json"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			list := svc.ListEvents()
			writeJSON(w, http.StatusOK, list)

		case http.MethodPost:
			var in CreateEventInput
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				http.Error(w, "invalid body", http.StatusBadRequest)
				return
			}
			if in.TenantID == "" || in.UserID == "" || in.ActionKey == "" {
				http.Error(w, "tenantId, userId and actionKey are required", http.StatusBadRequest)
				return
			}

			e := svc.RegisterEvent(in)
			writeJSON(w, http.StatusCreated, e)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
