package httpclient

import (
	"os"
	"strconv"
	"time"
)

// Config holds configuration for HTTP clients
type Config struct {
	// Base URLs for each domain service
	UserServiceURL         string
	ServiceServiceURL      string
	ChangeRequestServiceURL string
	NotificationServiceURL string
	
	// HTTP client settings
	Timeout         time.Duration
	MaxRetries      int
	RetryDelay      time.Duration
	MaxIdleConns    int
	IdleConnTimeout time.Duration
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	config := &Config{
		// Default URLs (can be overridden by environment variables)
		UserServiceURL:         getEnv("USER_SERVICE_URL", "http://localhost:4001"),
		ServiceServiceURL:      getEnv("SERVICE_SERVICE_URL", "http://localhost:4001"),
		ChangeRequestServiceURL: getEnv("CHANGE_REQUEST_SERVICE_URL", "http://localhost:4001"),
		NotificationServiceURL: getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:4001"),
		
		// HTTP client settings
		Timeout:         getDurationEnv("HTTP_CLIENT_TIMEOUT", 30*time.Second),
		MaxRetries:      getIntEnv("HTTP_CLIENT_MAX_RETRIES", 3),
		RetryDelay:      getDurationEnv("HTTP_CLIENT_RETRY_DELAY", 1*time.Second),
		MaxIdleConns:    getIntEnv("HTTP_CLIENT_MAX_IDLE_CONNS", 100),
		IdleConnTimeout: getDurationEnv("HTTP_CLIENT_IDLE_CONN_TIMEOUT", 90*time.Second),
	}
	
	return config
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getIntEnv gets an integer environment variable with a default value
func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getDurationEnv gets a duration environment variable with a default value
func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}