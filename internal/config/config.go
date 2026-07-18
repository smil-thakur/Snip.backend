// Package config loads runtime configuration for the server from environment
// variables (and a local .env file in development).
package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// FirebaseServiceAccount mirrors the fields of a Firebase Admin SDK service
// account JSON key, sourced from individual env vars instead of a key file
// on disk — keeps deployment down to "copy one .env", no separate secret
// file to transfer to a server. If PrivateKey is left unset, the backend
// falls back to Application Default Credentials (e.g. a VM/Cloud Run
// service's attached service account) instead.
type FirebaseServiceAccount struct {
	Type                    string
	ProjectID               string
	PrivateKeyID            string
	PrivateKey              string
	ClientEmail             string
	ClientID                string
	AuthURI                 string
	TokenURI                string
	AuthProviderX509CertURL string
	ClientX509CertURL       string
	UniverseDomain          string
}

// Config holds all environment-derived settings the server needs to boot.
type Config struct {
	Port                   string
	FirebaseProjectID      string
	FirebaseStorageBucket  string
	FirebaseServiceAccount FirebaseServiceAccount
	AllowedOrigins         []string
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

	projectID := os.Getenv("FIREBASE_PROJECT_ID")

	storageBucket := os.Getenv("FIREBASE_STORAGE_BUCKET")
	if storageBucket == "" {
		storageBucket = projectID + ".firebasestorage.app"
	}

	return Config{
		Port:                   port,
		FirebaseProjectID:      projectID,
		FirebaseStorageBucket:  storageBucket,
		AllowedOrigins:         splitAndTrim(origins),
		FirebaseServiceAccount: FirebaseServiceAccount{
			Type:                    "service_account",
			ProjectID:               projectID,
			PrivateKeyID:            os.Getenv("FIREBASE_SA_PRIVATE_KEY_ID"),
			PrivateKey:              unescapeNewlines(os.Getenv("FIREBASE_SA_PRIVATE_KEY")),
			ClientEmail:             os.Getenv("FIREBASE_SA_CLIENT_EMAIL"),
			ClientID:                os.Getenv("FIREBASE_SA_CLIENT_ID"),
			AuthURI:                 envOrDefault("FIREBASE_SA_AUTH_URI", "https://accounts.google.com/o/oauth2/auth"),
			TokenURI:                envOrDefault("FIREBASE_SA_TOKEN_URI", "https://oauth2.googleapis.com/token"),
			AuthProviderX509CertURL: envOrDefault("FIREBASE_SA_AUTH_PROVIDER_CERT_URL", "https://www.googleapis.com/oauth2/v1/certs"),
			ClientX509CertURL:       os.Getenv("FIREBASE_SA_CLIENT_CERT_URL"),
			UniverseDomain:          envOrDefault("FIREBASE_SA_UNIVERSE_DOMAIN", "googleapis.com"),
		},
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// unescapeNewlines turns literal "\n" sequences (as they appear when a PEM
// private key is flattened into a single .env line) back into real newlines.
func unescapeNewlines(s string) string {
	return strings.ReplaceAll(s, `\n`, "\n")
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
