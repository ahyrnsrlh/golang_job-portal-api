package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// AppConfig holds all configuration values loaded from environment variables.
//
// Go concept: A struct is similar to a PHP class with only public properties,
// or a plain object in JavaScript. It groups related data together.
// Unlike PHP/JS objects, Go structs have no methods by default — you add
// methods explicitly if needed.
type AppConfig struct {
	AppEnv  string
	AppPort string

	JWTSecret      string
	JWTExpiryHours int

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

// Load reads .env (if it exists) and returns a populated AppConfig.
//
// Go concept: Functions return multiple values. Here we return (*AppConfig, error).
// This is Go's standard way of signaling that something can fail — there are no
// exceptions. The caller MUST check the error. Ignoring errors is a common
// beginner mistake.
func Load() (*AppConfig, error) {
	// godotenv.Load reads the .env file and sets environment variables.
	// If .env does not exist (e.g., in production where env vars are injected
	// by the platform), we don't treat that as a fatal error.
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading configuration from system environment variables")
	}

	jwtExpiryHours, err := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRY_HOURS value: %w", err)
	}

	cfg := &AppConfig{
		AppEnv:  getEnv("APP_ENV", "development"),
		AppPort: getEnv("APP_PORT", "8080"),

		JWTSecret:      getEnv("JWT_SECRET", ""),
		JWTExpiryHours: jwtExpiryHours,

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "job_application_db"),
	}

	// Validate that critical secrets are not empty in non-development environments.
	if cfg.AppEnv != "development" && cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET must be set in non-development environments")
	}

	return cfg, nil
}

// getEnv is a small helper that returns the environment variable value
// or a fallback default if it is not set.
//
// Go concept: This is a package-private function (lowercase first letter).
// In Go, visibility is controlled by casing:
//   - Uppercase (exported): accessible from other packages, like PHP's public
//   - Lowercase (unexported): only accessible within the same package, like PHP's private
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
