// Package firebasepkg initializes the Firebase Admin SDK clients (Auth and
// Firestore) shared across all services.
package firebasepkg

import (
	"context"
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

// New initializes the Firebase app and returns its Auth and Firestore clients.
func New(ctx context.Context, cfg config.Config) (*Clients, error) {
	opts := []option.ClientOption{}
	if cfg.GoogleApplicationCreds != "" {
		opts = append(opts, option.WithCredentialsFile(cfg.GoogleApplicationCreds))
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
