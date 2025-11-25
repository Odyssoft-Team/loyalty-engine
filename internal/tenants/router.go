package tenants

import (
	"encoding/json"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("/tenants", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			tenants := svc.ListTenants()
			writeJSON(w, http.StatusOK, tenants)

		case http.MethodPost:
			var in CreateTenantInput
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				http.Error(w, "invalid body", http.StatusBadRequest)
				return
			}
			if in.Name == "" {
				http.Error(w, "name is required", http.StatusBadRequest)
				return
			}

			t := svc.CreateTenant(in)
			writeJSON(w, http.StatusCreated, t)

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
