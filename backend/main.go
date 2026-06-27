package main

import (
	"context"
	"embed"
	"neta/internal/api"
	"neta/internal/db"
	"neta/internal/scanner"
	"os"
	"time"
)

//go:embed static
var staticFS embed.FS

func main() {
	d := db.Open("neta.db")

	hub := api.NewHub()
	go hub.Run()

	mgr := scanner.NewManager(d, hub)
	ctx := context.Background()
	mgr.StartScheduler(ctx, 5*time.Minute)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	machineIP, gatewayIP := scanner.NetworkInfo()
	r := api.SetupRouter(d, hub, mgr, staticFS, machineIP, gatewayIP)
	r.Run(":" + port)
}
