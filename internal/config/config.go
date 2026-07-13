// Package config loads runtime configuration for the server from environment
// variables (and a local .env file in development).
package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all environment-derived settings the server needs to boot.
type Config struct {
	Port                     string
	FirebaseProjectID        string
	GoogleApplicationCreds   string
	AllowedOrigins           []string
}

// Load reads .env (if present) and returns a populated Config, falling back
// to sane development defaults for anything unset.
func Load() Config {
	_ = godotenv.Load()

	origins := os.Getenv("ALLOWED_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return Config{
		Port:                   port,
		FirebaseProjectID:      os.Getenv("FIREBASE_PROJECT_ID"),
		GoogleApplicationCreds: os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
		AllowedOrigins:         splitAndTrim(origins),
	}
}

func splitAndTrim(csv string) []string {
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
