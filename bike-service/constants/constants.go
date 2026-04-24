package constants

const (
	// Service configuration
	ServiceName = "bike-service"
	ServicePort = ":8080"

	// Default URLs
	DefaultLokiURL = "http://localhost:3100"

	// Log levels
	LogLevelInfo  = "info"
	LogLevelError = "error"
	LogLevelWarn  = "warn"
	LogLevelDebug = "debug"

	// Environment variables
	EnvLokiURL = "LOKI_URL"
)
