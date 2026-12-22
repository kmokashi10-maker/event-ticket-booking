package routes

import (
	"event-ticket-booking/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(healthHandler *handler.HealthHandler) *gin.Engine {
	router := gin.Default()

	router.GET("/health", healthHandler.Check)

	return router
}
