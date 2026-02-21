package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	Port            string
	CacheTTLSeconds int
	CachedumpLimit  int
}

// Load reads configuration from environment variables
func Load() *Config {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		Port:            getEnv("PORT", "8080"),
		CacheTTLSeconds: getEnvAsInt("CACHE_TTL_SECONDS", 30),
		CachedumpLimit:  getEnvAsInt("CACHEDUMP_LIMIT", 0),
	}
}

// getEnv reads an environment variable or returns a default value
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// getEnvAsInt reads an environment variable as integer or returns a default value
func getEnvAsInt(key string, fallback int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return fallback
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Invalid value for %s: %s. Using default: %d", key, valueStr, fallback)
		return fallback
	}
	return value
}
