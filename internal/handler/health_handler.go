package handler

import (
	"log"
	"net/http"

	"event-ticket-booking/internal/service"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	service *service.HealthService
}

func NewHealthHandler(s *service.HealthService) *HealthHandler {
	return &HealthHandler{
		service: s,
	}
}

func (h *HealthHandler) Check(c *gin.Context) {
	err := h.service.CheckDatabase(c.Request.Context())

	if err != nil {
		log.Printf("Database health check failed: %v", err)

		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":   "unhealthy",
			"database": "disconnected",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"database": "connected",
	})
}
