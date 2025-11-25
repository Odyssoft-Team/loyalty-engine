package points

import (
	"encoding/json"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("/points/balance", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		tenantID := r.URL.Query().Get("tenantId")
		userID := r.URL.Query().Get("userId")

		if tenantID == "" || userID == "" {
			http.Error(w, "tenantId and userId are required", http.StatusBadRequest)
			return
		}

		b := svc.GetBalance(tenantID, userID)
		writeJSON(w, http.StatusOK, b)
	})

	mux.HandleFunc("/points/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var in AddPointsInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}

		if in.TenantID == "" || in.UserID == "" {
			http.Error(w, "tenantId and userId are required", http.StatusBadRequest)
			return
		}
		if in.Points == 0 {
			http.Error(w, "points must be non-zero", http.StatusBadRequest)
			return
		}

		b := svc.AddPoints(in)
		writeJSON(w, http.StatusOK, b)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
