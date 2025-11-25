package events

import "net/http"

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/events", handleListEvents)
}

func handleListEvents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleListEventsGet(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func handleListEventsGet(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	events := ListEvents()
	_ = events
	w.Write([]byte(`[]`))
}
