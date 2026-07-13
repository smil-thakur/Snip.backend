package comment

import (
	"context"
	"errors"

	"snips-backend/internal/user"
)

// ErrParentMismatch is returned when a reply's parentID belongs to a
// different snip than the one it's being posted to.
var ErrParentMismatch = errors.New("parent comment does not belong to this snip")

// Service contains comment business logic on top of the Repository.
type Service struct {
	repo  *Repository
	users *user.Service
}

// NewService builds a Service backed by repo and the user service (for
// denormalizing author info onto each comment).
func NewService(repo *Repository, users *user.Service) *Service {
	return &Service{repo: repo, users: users}
}

// Create posts a new comment (optionally a reply to parentID) authored by uid.
func (s *Service) Create(ctx context.Context, uid, snipID, parentID, text string) (*Comment, error) {
	if parentID != "" {
		parent, err := s.repo.GetByID(ctx, parentID)
		if err != nil {
			return nil, err
		}
		if parent.SnipID != snipID {
			return nil, ErrParentMismatch
		}
	}

	author, err := s.users.Profile(ctx, uid)
	if err != nil {
		return nil, err
	}

	c := &Comment{
		SnipID:         snipID,
		ParentID:       parentID,
		AuthorUID:      uid,
		AuthorUsername: author.Username,
		AuthorName:     author.DisplayName,
		AuthorPhotoURL: author.PhotoURL,
		Text:           text,
	}
	created, err := s.repo.Create(ctx, c)
	if err != nil {
		return nil, err
	}
	created.Replies = []*Comment{}
	return created, nil
}

// ListBySnip returns the top-level comments for a snip, each with its
// descendants nested under Replies.
func (s *Service) ListBySnip(ctx context.Context, snipID string) ([]*Comment, error) {
	flat, err := s.repo.ListFlatBySnip(ctx, snipID)
	if err != nil {
		return nil, err
	}
	return buildTree(flat), nil
}

// buildTree groups a flat, snip-scoped comment list by ParentID and nests
// each comment's descendants under Replies. Every Replies slice is
// guaranteed non-nil so the JSON response always serializes "[]", never
// "null".
func buildTree(flat []*Comment) []*Comment {
	byParent := make(map[string][]*Comment)
	for _, c := range flat {
		byParent[c.ParentID] = append(byParent[c.ParentID], c)
	}

	var attach func(c *Comment)
	attach = func(c *Comment) {
		children := byParent[c.ID]
		if children == nil {
			children = []*Comment{}
		}
		c.Replies = children
		for _, child := range children {
			attach(child)
		}
	}

	roots := byParent[""]
	for _, root := range roots {
		attach(root)
	}
	if roots == nil {
		roots = []*Comment{}
	}
	return roots
}

// Delete removes a comment and its entire reply subtree, provided
// requesterUID authored the comment being deleted.
func (s *Service) Delete(ctx context.Context, id, requesterUID string) error {
	target, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if target.AuthorUID != requesterUID {
		return ErrForbidden
	}

	flat, err := s.repo.ListFlatBySnip(ctx, target.SnipID)
	if err != nil {
		return err
	}

	toDelete := collectSubtreeIDs(flat, id)
	return s.repo.DeleteMany(ctx, target.SnipID, toDelete)
}

// collectSubtreeIDs returns rootID plus every descendant ID via BFS over
// the flat comment list for the same snip.
func collectSubtreeIDs(flat []*Comment, rootID string) []string {
	byParent := make(map[string][]*Comment)
	for _, c := range flat {
		byParent[c.ParentID] = append(byParent[c.ParentID], c)
	}

	ids := []string{rootID}
	queue := []string{rootID}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, child := range byParent[current] {
			ids = append(ids, child.ID)
			queue = append(queue, child.ID)
		}
	}
	return ids
}
