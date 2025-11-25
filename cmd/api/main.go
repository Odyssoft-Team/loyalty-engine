package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Odyssoft-Team/loyalty-engine/internal/common"
	"github.com/Odyssoft-Team/loyalty-engine/internal/events"
	"github.com/Odyssoft-Team/loyalty-engine/internal/points"
	"github.com/Odyssoft-Team/loyalty-engine/internal/tenants"
)

func main() {
	cfg := common.LoadConfig()

	mux := http.NewServeMux()

	// Tenants
	tenantRepo := tenants.NewInMemoryRepository()
	tenantSvc := tenants.NewService(tenantRepo)
	tenants.RegisterRoutes(mux, tenantSvc)

	// Events
	eventRepo := events.NewInMemoryRepository()
	eventSvc := events.NewService(eventRepo)
	events.RegisterRoutes(mux, eventSvc)

	// Points
	balanceRepo := points.NewInMemoryRepository()
	balanceSvc := points.NewService(balanceRepo)
	points.RegisterRoutes(mux, balanceSvc)

	// Health
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := ":" + cfg.Port
	fmt.Println("loyalty-engine API running on " + addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
