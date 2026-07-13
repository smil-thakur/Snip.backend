// Package auth handles session bootstrap: the frontend authenticates
// directly against Firebase (Google/email-password), then calls this
// service once with the resulting ID token to sync a Firestore profile.
package auth

import (
	"context"

	"snips-backend/internal/user"
)

// Service upserts a user profile the first time a Firebase-authenticated
// client checks in.
type Service struct {
	users *user.Service
}

// NewService builds a Service backed by the user service.
func NewService(users *user.Service) *Service {
	return &Service{users: users}
}

// SessionResult is returned to the client after a successful session sync.
type SessionResult struct {
	Profile   *user.User `json:"profile"`
	IsNewUser bool       `json:"isNewUser"`
	// NeedsUsername is true when the profile has no username yet, telling
	// the frontend to route to the onboarding screen.
	NeedsUsername bool `json:"needsUsername"`
}

// Sync ensures a profile document exists for uid, creating one from the
// Firebase token's display name/photo on first login.
//
// Sign-up races: the client's very first session sync can land before an
// in-flight updateProfile() (setting displayName) has been picked up by the
// Firebase ID token, creating the profile with a blank name. Rather than
// fight that timing, EnsureUser is followed by a backfill: any later sync
// that arrives with a non-empty displayName/photoURL fills in fields that
// are still blank, without ever overwriting a name the user has since
// customized via "Edit profile".
func (s *Service) Sync(ctx context.Context, uid, displayName, photoURL string) (*SessionResult, error) {
	profile, isNew, err := s.users.EnsureUser(ctx, uid, displayName, photoURL)
	if err != nil {
		return nil, err
	}

	if !isNew {
		if backfilled, err := s.users.BackfillProfile(ctx, uid, displayName, photoURL); err == nil {
			profile = backfilled
		}
	}

	return &SessionResult{
		Profile:       profile,
		IsNewUser:     isNew,
		NeedsUsername: profile.Username == "",
	}, nil
}
