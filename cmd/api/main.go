package main

import (
	"log"

	"event-ticket-booking/config"
	"event-ticket-booking/internal/routes"
)

func main() {
	// Load configuration from .env.
	cfg := config.LoadConfig()

	// Connect to MySQL.
	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatal("Failed to connect to MySQL:", err)
	}
	defer db.Close()

	log.Println("Connected to MySQL successfully!")

	// Set up API routes.
	router := routes.SetupRouter()

	// Start the server.
	address := ":" + cfg.AppPort
	log.Println("Starting server on port", cfg.AppPort)

	if err := router.Run(address); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
