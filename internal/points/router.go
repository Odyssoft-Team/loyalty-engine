package points

import "net/http"

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/points", handleGetPoints)
}

func handleGetPoints(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetPointsGet(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func handleGetPointsGet(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Stub temporal
	w.Write([]byte(`{"points":0}`))
}
