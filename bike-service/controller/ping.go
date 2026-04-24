package controller

import (
	"bike-service/logger"
	"os"

	"github.com/gin-gonic/gin"
)

var log = logger.SetupLogger(getEnvOrDefault("LOKI_URL", "http://localhost:3100"), "bike-service")

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// add handler for /ping route handler
// it returns a string pong
func Ping(c *gin.Context) {
	log.WithField("endpoint", "/ping").Info("Ping endpoint called")

	c.JSON(200, gin.H{
		"message": "pong",
	})

	log.WithField("endpoint", "/ping").WithField("status", 200).Info("Ping response sent")
}
