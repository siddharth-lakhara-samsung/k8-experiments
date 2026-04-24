package main

import (
	"bike-service/constants"
	"bike-service/logger"
	"bike-service/routes"
	"os"
)

// initialise a gin server
func main() {
	// Setup Loki logger
	lokiURL := os.Getenv(constants.EnvLokiURL)
	if lokiURL == "" {
		lokiURL = constants.DefaultLokiURL
	}

	log := logger.SetupLogger(lokiURL, constants.ServiceName)

	r := routes.SetupRouter()

	log.Info("Starting bike-service server on " + constants.ServicePort)
	if err := r.Run(constants.ServicePort); err != nil {
		log.WithError(err).Fatal("Failed to start server")
	}
}
