package like

import "context"

// Service contains like/unlike business logic on top of the Repository.
type Service struct {
	repo *Repository
}

// NewService builds a Service backed by repo.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Like records uid's like on snipID.
func (s *Service) Like(ctx context.Context, uid, snipID string) error {
	return s.repo.Like(ctx, uid, snipID)
}

// Unlike removes uid's like on snipID.
func (s *Service) Unlike(ctx context.Context, uid, snipID string) error {
	return s.repo.Unlike(ctx, uid, snipID)
}

// LikedSet returns which of snipIDs uid has liked, for annotating feed/
// profile responses with a "likedByMe" flag.
func (s *Service) LikedSet(ctx context.Context, uid string, snipIDs []string) (map[string]bool, error) {
	return s.repo.LikedSet(ctx, uid, snipIDs)
}
