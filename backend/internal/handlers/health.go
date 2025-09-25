package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "operational",
		"message": "🚀 Starship systems operational",
		"systems": gin.H{
			"database": "online",
			"engines":  "nominal",
			"shields":  "active",
		},
	})
}