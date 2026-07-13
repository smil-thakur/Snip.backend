package user

import (
	"context"

	"cloud.google.com/go/firestore"
)

// Service contains user profile business logic on top of the Repository.
type Service struct {
	repo *Repository
}

// NewService builds a Service backed by repo.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// EnsureUser creates a profile on first login, or returns the existing one.
func (s *Service) EnsureUser(ctx context.Context, uid, displayName, photoURL string) (*User, bool, error) {
	return s.repo.EnsureUser(ctx, uid, displayName, photoURL)
}

// BackfillProfile fills in displayName/photoURL on an existing profile only
// where those fields are still blank, without touching anything the user
// has since customized. See auth.Service.Sync for why this exists.
func (s *Service) BackfillProfile(ctx context.Context, uid, displayName, photoURL string) (*User, error) {
	return s.repo.BackfillProfile(ctx, uid, displayName, photoURL)
}

// Profile fetches a profile by UID.
func (s *Service) Profile(ctx context.Context, uid string) (*User, error) {
	return s.repo.GetByUID(ctx, uid)
}

// ProfileByUsername fetches a profile by username.
func (s *Service) ProfileByUsername(ctx context.Context, username string) (*User, error) {
	return s.repo.GetByUsername(ctx, username)
}

// UpdateProfile applies profile edits, claiming a new username first if one
// was requested.
func (s *Service) UpdateProfile(ctx context.Context, uid string, req UpdateProfileRequest) (*User, error) {
	if req.Username != nil {
		if _, err := s.repo.ClaimUsername(ctx, uid, *req.Username); err != nil {
			return nil, err
		}
	}
	return s.repo.UpdateProfile(ctx, uid, req)
}

// IncrementSnipsCount bumps a profile's snipsCount within tx.
func (s *Service) IncrementSnipsCount(tx *firestore.Transaction, uid string, delta int64) error {
	return s.repo.IncrementCounter(tx, uid, "snipsCount", delta)
}

// IncrementFollowersCount bumps a profile's followersCount within tx.
func (s *Service) IncrementFollowersCount(tx *firestore.Transaction, uid string, delta int64) error {
	return s.repo.IncrementCounter(tx, uid, "followersCount", delta)
}

// IncrementFollowingCount bumps a profile's followingCount within tx.
func (s *Service) IncrementFollowingCount(tx *firestore.Transaction, uid string, delta int64) error {
	return s.repo.IncrementCounter(tx, uid, "followingCount", delta)
}

// Search finds profiles whose username starts with prefix.
func (s *Service) Search(ctx context.Context, prefix string, limit int) ([]*User, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.repo.Search(ctx, prefix, limit)
}
