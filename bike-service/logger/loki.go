package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// LokiHook is a logrus hook for sending logs to Loki
type LokiHook struct {
	LokiURL string
	Labels  map[string]string
	client  *http.Client
}

// LokiLogEntry represents a single log entry for Loki
type LokiLogEntry struct {
	Streams []LokiStream `json:"streams"`
}

// LokiStream represents a stream of logs with labels
type LokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}

// NewLokiHook creates a new Loki hook
func NewLokiHook(lokiURL string, labels map[string]string) *LokiHook {
	return &LokiHook{
		LokiURL: lokiURL,
		Labels:  labels,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Fire sends the log entry to Loki
func (hook *LokiHook) Fire(entry *logrus.Entry) error {
	// Create timestamp in nanoseconds
	timestamp := fmt.Sprintf("%d", entry.Time.UnixNano())

	// Format the log message
	message := entry.Message
	if len(entry.Data) > 0 {
		data, _ := json.Marshal(entry.Data)
		message = fmt.Sprintf("%s %s", message, string(data))
	}

	// Create Loki log entry
	lokiEntry := LokiLogEntry{
		Streams: []LokiStream{
			{
				Stream: hook.Labels,
				Values: [][]string{
					{timestamp, message},
				},
			},
		},
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(lokiEntry)
	if err != nil {
		return err
	}

	// Send to Loki
	req, err := http.NewRequest("POST", hook.LokiURL+"/loki/api/v1/push", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Scope-OrgID", "bike-service")

	resp, err := hook.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("loki returned status code %d", resp.StatusCode)
	}

	return nil
}

// Levels returns the log levels that this hook handles
func (hook *LokiHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// SetupLogger configures logrus with Loki hook
func SetupLogger(lokiURL string, serviceName string) *logrus.Logger {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	// Add Loki hook
	labels := map[string]string{
		"service": serviceName,
		"level":   "info", // This will be dynamically set per log entry
	}

	lokiHook := NewLokiHook(lokiURL, labels)
	logger.AddHook(lokiHook)

	return logger
}
