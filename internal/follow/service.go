package follow

import (
	"context"
	"time"

	"cloud.google.com/go/firestore"

	"snips-backend/internal/user"
)

// Service contains follow/unfollow business logic, hydrating raw UIDs from
// the Repository into public profiles via the user service.
type Service struct {
	repo  *Repository
	users *user.Service
}

// NewService builds a Service backed by repo and the user service.
func NewService(repo *Repository, users *user.Service) *Service {
	return &Service{repo: repo, users: users}
}

func (s *Service) bumpCounters(tx *firestore.Transaction, followerUID, followingUID string, delta int64) error {
	if err := s.users.IncrementFollowingCount(tx, followerUID, delta); err != nil {
		return err
	}
	return s.users.IncrementFollowersCount(tx, followingUID, delta)
}

// Follow makes followerUID start following followingUID.
func (s *Service) Follow(ctx context.Context, followerUID, followingUID string) error {
	return s.repo.Follow(ctx, followerUID, followingUID, func(tx *firestore.Transaction, follower, following string) error {
		return s.bumpCounters(tx, follower, following, 1)
	})
}

// Unfollow makes followerUID stop following followingUID.
func (s *Service) Unfollow(ctx context.Context, followerUID, followingUID string) error {
	return s.repo.Unfollow(ctx, followerUID, followingUID, func(tx *firestore.Transaction, follower, following string) error {
		return s.bumpCounters(tx, follower, following, -1)
	})
}

// IsFollowing reports whether followerUID follows followingUID.
func (s *Service) IsFollowing(ctx context.Context, followerUID, followingUID string) (bool, error) {
	return s.repo.IsFollowing(ctx, followerUID, followingUID)
}

// FollowingSet returns the subset of targetUIDs that followerUID follows.
func (s *Service) FollowingSet(ctx context.Context, followerUID string, targetUIDs []string) (map[string]bool, error) {
	return s.repo.FollowingSet(ctx, followerUID, targetUIDs)
}

// FollowingUIDs returns the UIDs uid follows (capped at limit), for feed
// composition.
func (s *Service) FollowingUIDs(ctx context.Context, uid string, limit int) ([]string, error) {
	return s.repo.FollowingUIDs(ctx, uid, limit)
}

// Page is a cursor-paginated list of hydrated profiles.
type Page struct {
	Users      []*user.User `json:"users"`
	NextCursor string       `json:"nextCursor,omitempty"`
}

// Followers returns a page of profiles that follow uid.
func (s *Service) Followers(ctx context.Context, uid string, limit int, cursor string) (*Page, error) {
	after, err := decodeCursor(cursor)
	if err != nil {
		return nil, err
	}
	uids, last, err := s.repo.ListFollowers(ctx, uid, normalizeLimit(limit), after)
	if err != nil {
		return nil, err
	}
	return s.hydratePage(ctx, uids, last)
}

// Following returns a page of profiles that uid follows.
func (s *Service) Following(ctx context.Context, uid string, limit int, cursor string) (*Page, error) {
	after, err := decodeCursor(cursor)
	if err != nil {
		return nil, err
	}
	uids, last, err := s.repo.ListFollowing(ctx, uid, normalizeLimit(limit), after)
	if err != nil {
		return nil, err
	}
	return s.hydratePage(ctx, uids, last)
}

func (s *Service) hydratePage(ctx context.Context, uids []string, last *time.Time) (*Page, error) {
	users := make([]*user.User, 0, len(uids))
	for _, uid := range uids {
		u, err := s.users.Profile(ctx, uid)
		if err != nil {
			continue
		}
		users = append(users, u)
	}
	page := &Page{Users: users}
	if last != nil {
		page.NextCursor = encodeCursor(*last)
	}
	return page, nil
}

func normalizeLimit(limit int) int {
	if limit <= 0 || limit > 50 {
		return 20
	}
	return limit
}
