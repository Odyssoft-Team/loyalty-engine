package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Odyssoft-Team/loyalty-engine/internal/events"
	"github.com/Odyssoft-Team/loyalty-engine/internal/points"
	"github.com/Odyssoft-Team/loyalty-engine/internal/tenants"
)

func main() {
	mux := http.NewServeMux()

	tenants.RegisterRoutes(mux)
	events.RegisterRoutes(mux)
	points.RegisterRoutes(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("loyalty-engine API running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
