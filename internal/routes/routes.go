package routes

import (
	"event-ticket-booking/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/health", handler.HealthCheck)

	return router
}
