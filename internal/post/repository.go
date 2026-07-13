package post

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrNotFound is returned when a snip does not exist.
var ErrNotFound = errors.New("snip not found")

// ErrForbidden is returned when a caller tries to modify a snip they don't own.
var ErrForbidden = errors.New("not the author of this snip")

const snipsCollection = "snips"

// Repository provides Firestore access to snips.
type Repository struct {
	db *firestore.Client
}

// NewRepository builds a Repository backed by the given Firestore client.
func NewRepository(db *firestore.Client) *Repository {
	return &Repository{db: db}
}

func (r *Repository) collection() *firestore.CollectionRef {
	return r.db.Collection(snipsCollection)
}

// Create persists a new snip and assigns it a generated ID.
func (r *Repository) Create(ctx context.Context, s *Snip) (*Snip, error) {
	ref := r.collection().NewDoc()
	s.ID = ref.ID
	s.CreatedAt = time.Now().UTC()
	s.UpdatedAt = s.CreatedAt
	if _, err := ref.Create(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

// Update overwrites an existing snip's content/tags, provided requesterUID
// authored it. Sets Edited and bumps UpdatedAt.
// Note: contentDelta is typed json.RawMessage (not []byte) so the value
// boxed into firestore.Update's Value field matches the static type
// Snip.ContentDelta declares — a plain []byte here encodes differently on
// the wire and DataTo later fails to decode it back ("cannot set type
// json.RawMessage to bytes").
func (r *Repository) Update(ctx context.Context, id, requesterUID string, contentDelta json.RawMessage, contentHTML, contentText string, tags []string) (*Snip, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.AuthorUID != requesterUID {
		return nil, ErrForbidden
	}

	now := time.Now().UTC()
	updates := []firestore.Update{
		{Path: "contentDelta", Value: contentDelta},
		{Path: "contentHtml", Value: contentHTML},
		{Path: "contentText", Value: contentText},
		{Path: "tags", Value: tags},
		{Path: "contentTokens", Value: tokenize(contentText)},
		{Path: "edited", Value: true},
		{Path: "updatedAt", Value: now},
	}
	if _, err := r.collection().Doc(id).Update(ctx, updates); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

// GetByID fetches a single snip.
func (r *Repository) GetByID(ctx context.Context, id string) (*Snip, error) {
	snap, err := r.collection().Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var s Snip
	if err := snap.DataTo(&s); err != nil {
		return nil, err
	}
	s.normalize()
	return &s, nil
}

// Delete removes a snip if requesterUID is its author.
func (r *Repository) Delete(ctx context.Context, id, requesterUID string) error {
	s, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if s.AuthorUID != requesterUID {
		return ErrForbidden
	}
	_, err = r.collection().Doc(id).Delete(ctx)
	return err
}

// IncrementLikeCount bumps a snip's denormalized likeCount within tx.
func (r *Repository) IncrementLikeCount(tx *firestore.Transaction, id string, delta int64) error {
	return tx.Update(r.collection().Doc(id), []firestore.Update{
		{Path: "likeCount", Value: firestore.Increment(delta)},
	})
}

// IncrementCommentCount bumps a snip's denormalized commentCount within tx.
func (r *Repository) IncrementCommentCount(tx *firestore.Transaction, id string, delta int64) error {
	return tx.Update(r.collection().Doc(id), []firestore.Update{
		{Path: "commentCount", Value: firestore.Increment(delta)},
	})
}

func (r *Repository) drain(iter *firestore.DocumentIterator, limit int) ([]*Snip, error) {
	defer iter.Stop()
	results := make([]*Snip, 0, limit)
	for {
		snap, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, err
		}
		var s Snip
		if err := snap.DataTo(&s); err != nil {
			return nil, err
		}
		s.normalize()
		results = append(results, &s)
	}
	return results, nil
}

func nextCursorFor(snips []*Snip, limit int) string {
	if len(snips) < limit {
		return ""
	}
	last := snips[len(snips)-1]
	return encodeCursor(cursor{CreatedAt: last.CreatedAt, LikeCount: last.LikeCount})
}

// ListByAuthor returns snips published by a single author, newest first.
func (r *Repository) ListByAuthor(ctx context.Context, authorUID string, limit int, after string) (*Page, error) {
	cur, err := decodeCursor(after)
	if err != nil {
		return nil, err
	}

	q := r.collection().Where("authorUid", "==", authorUID).OrderBy("createdAt", firestore.Desc).Limit(limit)
	if !cur.CreatedAt.IsZero() {
		q = q.StartAfter(cur.CreatedAt)
	}

	snips, err := r.drain(q.Documents(ctx), limit)
	if err != nil {
		return nil, err
	}
	return &Page{Snips: snips, NextCursor: nextCursorFor(snips, limit)}, nil
}

// ListByAuthors returns snips from any of the given authors, newest first.
// Used for the home feed (own + followed accounts). Firestore's "in" filter
// supports at most 30 values.
func (r *Repository) ListByAuthors(ctx context.Context, authorUIDs []string, limit int, after string) (*Page, error) {
	if len(authorUIDs) == 0 {
		return &Page{Snips: []*Snip{}}, nil
	}
	cur, err := decodeCursor(after)
	if err != nil {
		return nil, err
	}

	q := r.collection().Where("authorUid", "in", authorUIDs).OrderBy("createdAt", firestore.Desc).Limit(limit)
	if !cur.CreatedAt.IsZero() {
		q = q.StartAfter(cur.CreatedAt)
	}

	snips, err := r.drain(q.Documents(ctx), limit)
	if err != nil {
		return nil, err
	}
	return &Page{Snips: snips, NextCursor: nextCursorFor(snips, limit)}, nil
}

// ListRecent returns all public snips, newest first (discover / "recent").
func (r *Repository) ListRecent(ctx context.Context, limit int, after string) (*Page, error) {
	cur, err := decodeCursor(after)
	if err != nil {
		return nil, err
	}

	q := r.collection().OrderBy("createdAt", firestore.Desc).Limit(limit)
	if !cur.CreatedAt.IsZero() {
		q = q.StartAfter(cur.CreatedAt)
	}

	snips, err := r.drain(q.Documents(ctx), limit)
	if err != nil {
		return nil, err
	}
	return &Page{Snips: snips, NextCursor: nextCursorFor(snips, limit)}, nil
}

// ListTop returns all public snips ordered by like count (discover / "top").
func (r *Repository) ListTop(ctx context.Context, limit int, after string) (*Page, error) {
	cur, err := decodeCursor(after)
	if err != nil {
		return nil, err
	}

	q := r.collection().OrderBy("likeCount", firestore.Desc).OrderBy("createdAt", firestore.Desc).Limit(limit)
	if !cur.CreatedAt.IsZero() {
		q = q.StartAfter(cur.LikeCount, cur.CreatedAt)
	}

	snips, err := r.drain(q.Documents(ctx), limit)
	if err != nil {
		return nil, err
	}
	return &Page{Snips: snips, NextCursor: nextCursorFor(snips, limit)}, nil
}

// Search finds snips matching tags (preferred) or, failing that, text
// tokens, newest first. Both tags and tokens are already normalized by the
// caller; an empty result is returned if neither is supplied.
func (r *Repository) Search(ctx context.Context, tags []string, tokens []string, limit int, after string) (*Page, error) {
	cur, err := decodeCursor(after)
	if err != nil {
		return nil, err
	}

	var q firestore.Query
	switch {
	case len(tags) > 0:
		q = r.collection().Where("tags", "array-contains-any", tags).OrderBy("createdAt", firestore.Desc).Limit(limit)
	case len(tokens) > 0:
		q = r.collection().Where("contentTokens", "array-contains-any", tokens).OrderBy("createdAt", firestore.Desc).Limit(limit)
	default:
		return &Page{Snips: []*Snip{}}, nil
	}
	if !cur.CreatedAt.IsZero() {
		q = q.StartAfter(cur.CreatedAt)
	}

	snips, err := r.drain(q.Documents(ctx), limit)
	if err != nil {
		return nil, err
	}
	return &Page{Snips: snips, NextCursor: nextCursorFor(snips, limit)}, nil
}
