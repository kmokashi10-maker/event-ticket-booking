package main

import (
	"log"

	"event-ticket-booking/config"
	"event-ticket-booking/internal/handler"
	"event-ticket-booking/internal/repository"
	"event-ticket-booking/internal/routes"
	"event-ticket-booking/internal/service"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatal("Failed to connect to MySQL:", err)
	}
	defer db.Close()

	log.Println("Connected to MySQL successfully!")

	healthRepo := repository.NewHealthRepository(db)

	healthService := service.NewHealthService(healthRepo)

	healthHandler := handler.NewHealthHandler(healthService)

	router := routes.SetupRouter(healthHandler)

	address := ":" + cfg.AppPort

	log.Println("Starting server on port", cfg.AppPort)

	if err := router.Run(address); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
