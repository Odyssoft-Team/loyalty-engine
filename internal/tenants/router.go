package tenants

import "net/http"

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/tenants", handleListTenants)
}

func handleListTenants(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleListTenantsGet(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func handleListTenantsGet(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	tenants := ListTenants()
	_ = tenants // por ahora no usamos el resultado, solo stub
	w.Write([]byte(`[]`))
}
