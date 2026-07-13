// Package firebasepkg initializes the Firebase Admin SDK clients (Auth and
// Firestore) shared across all services.
package firebasepkg

import (
	"context"
	"encoding/json"
	"fmt"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"

	"snips-backend/internal/config"
)

// Clients bundles the Firebase Admin clients services depend on.
type Clients struct {
	Auth      *auth.Client
	Firestore *firestore.Client
}

// serviceAccountJSON reconstructs the JSON shape of a Firebase service
// account key from individually-set env vars, so deployment only needs one
// .env file instead of a separate key file to transfer to each server.
func serviceAccountJSON(sa config.FirebaseServiceAccount) ([]byte, error) {
	return json.Marshal(map[string]string{
		"type":                        sa.Type,
		"project_id":                  sa.ProjectID,
		"private_key_id":              sa.PrivateKeyID,
		"private_key":                 sa.PrivateKey,
		"client_email":                sa.ClientEmail,
		"client_id":                   sa.ClientID,
		"auth_uri":                    sa.AuthURI,
		"token_uri":                   sa.TokenURI,
		"auth_provider_x509_cert_url": sa.AuthProviderX509CertURL,
		"client_x509_cert_url":        sa.ClientX509CertURL,
		"universe_domain":             sa.UniverseDomain,
	})
}

// New initializes the Firebase app and returns its Auth and Firestore clients.
func New(ctx context.Context, cfg config.Config) (*Clients, error) {
	opts := []option.ClientOption{}
	// If no private key was configured, fall back to Application Default
	// Credentials — e.g. a Cloud Run/GCE service's attached service account.
	if cfg.FirebaseServiceAccount.PrivateKey != "" {
		saJSON, err := serviceAccountJSON(cfg.FirebaseServiceAccount)
		if err != nil {
			return nil, fmt.Errorf("marshal firebase service account: %w", err)
		}
		opts = append(opts, option.WithCredentialsJSON(saJSON))
	}

	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: cfg.FirebaseProjectID}, opts...)
	if err != nil {
		return nil, fmt.Errorf("firebase.NewApp: %w", err)
	}

	authClient, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("app.Auth: %w", err)
	}

	firestoreClient, err := app.Firestore(ctx)
	if err != nil {
		return nil, fmt.Errorf("app.Firestore: %w", err)
	}

	return &Clients{Auth: authClient, Firestore: firestoreClient}, nil
}
