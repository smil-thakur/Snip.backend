// Package feed composes the post and follow services into the two views
// the frontend needs: the home feed (own + followed accounts) and discover
// (all public snips, recent or top).
package feed

import (
	"context"

	"snips-backend/internal/follow"
	"snips-backend/internal/post"
)

// maxFollowedAuthors caps the accounts folded into the home feed query,
// matching Firestore's 30-value limit on "in" filters.
const maxFollowedAuthors = 29

// Service builds home/discover feeds.
type Service struct {
	posts   *post.Service
	follows *follow.Service
}

// NewService builds a Service backed by the post and follow services.
func NewService(posts *post.Service, follows *follow.Service) *Service {
	return &Service{posts: posts, follows: follows}
}

// Home returns snips authored by uid or any account uid follows.
func (s *Service) Home(ctx context.Context, uid string, limit int, cursor string) (*post.Page, error) {
	followedUIDs, err := s.follows.FollowingUIDs(ctx, uid, maxFollowedAuthors)
	if err != nil {
		return nil, err
	}
	authorUIDs := append(followedUIDs, uid)
	return s.posts.ListByAuthors(ctx, authorUIDs, limit, cursor)
}

// Following returns snips authored only by accounts uid follows (unlike
// Home, uid's own snips are not included) — used by Discover's "Following"
// sub-tab.
func (s *Service) Following(ctx context.Context, uid string, limit int, cursor string) (*post.Page, error) {
	followedUIDs, err := s.follows.FollowingUIDs(ctx, uid, maxFollowedAuthors)
	if err != nil {
		return nil, err
	}
	return s.posts.ListByAuthors(ctx, followedUIDs, limit, cursor)
}

// Discover returns all public snips, sorted by recency or like count.
func (s *Service) Discover(ctx context.Context, sort string, limit int, cursor string) (*post.Page, error) {
	if sort == "top" {
		return s.posts.ListTop(ctx, limit, cursor)
	}
	return s.posts.ListRecent(ctx, limit, cursor)
}
