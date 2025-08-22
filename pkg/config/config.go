package config

import (
	"bytes"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// JWTConfig holds JWT-related configuration
type JWTConfig struct {
	SecretKey        string
	ExpirationHours  float64
	RefreshHours     int
	Issuer          string
	Algorithm       string
}

// AppConfig holds general application configuration
type AppConfig struct {
	Environment string
	Port        string
	DebugMode   bool
}

// LoadAppConfig loads application configuration from environment variables
func LoadAppConfig() *AppConfig {
	return &AppConfig{
		Environment: getEnv("APP_ENV", "development"),
		Port:        getEnv("APP_PORT", "4001"),
		DebugMode:   getEnvAsBool("DEBUG_MODE", false),
	}
}

// LoadJWTConfig loads JWT configuration from environment variables
func LoadJWTConfig() *JWTConfig {
	// Default to 15 minutes for access token (0.25 hours)
	// Default to 7 days for refresh token (168 hours)
	config := &JWTConfig{
		SecretKey:        getEnv("JWT_SECRET_KEY", "dev-secret-key-change-in-production"),
		ExpirationHours:  getEnvAsFloat("JWT_EXPIRATION_HOURS", 0.25), // 15 minutes
		RefreshHours:     getEnvAsInt("JWT_REFRESH_HOURS", 168),       // 7 days
		Issuer:          getEnv("JWT_ISSUER", "siitil-app"),
		Algorithm:       getEnv("JWT_ALGORITHM", "HS256"),
	}
	
	return config
}

// GetExpirationDuration returns the token expiration as time.Duration
func (c *JWTConfig) GetExpirationDuration() time.Duration {
	return time.Duration(c.ExpirationHours * float64(time.Hour))
}

// GetRefreshDuration returns the refresh token expiration as time.Duration
func (c *JWTConfig) GetRefreshDuration() time.Duration {
	return time.Duration(c.RefreshHours) * time.Hour
}

func GetModuleName() string {
	cmd := exec.Command("go", "list", "-m")
	var out bytes.Buffer
	cmd.Stdout = &out

	return out.String()
}

// Helper functions for environment variable handling
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
