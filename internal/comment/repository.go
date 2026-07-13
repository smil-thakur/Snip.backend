package comment

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"snips-backend/internal/post"
)

// ErrNotFound is returned when a comment does not exist.
var ErrNotFound = errors.New("comment not found")

// ErrForbidden is returned when a caller tries to delete a comment they
// didn't author.
var ErrForbidden = errors.New("not the author of this comment")

const commentsCollection = "comments"

// Repository provides Firestore access to comments, coordinating with the
// snips repository to keep each snip's denormalized commentCount consistent.
type Repository struct {
	db    *firestore.Client
	snips *post.Repository
}

// NewRepository builds a Repository backed by db.
func NewRepository(db *firestore.Client, snips *post.Repository) *Repository {
	return &Repository{db: db, snips: snips}
}

func (r *Repository) collection() *firestore.CollectionRef {
	return r.db.Collection(commentsCollection)
}

// Create persists a new comment and increments the snip's commentCount,
// atomically.
func (r *Repository) Create(ctx context.Context, c *Comment) (*Comment, error) {
	ref := r.collection().NewDoc()
	c.ID = ref.ID
	c.CreatedAt = time.Now().UTC()

	err := r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		if err := tx.Create(ref, c); err != nil {
			return err
		}
		return r.snips.IncrementCommentCount(tx, c.SnipID, 1)
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetByID fetches a single comment.
func (r *Repository) GetByID(ctx context.Context, id string) (*Comment, error) {
	snap, err := r.collection().Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var c Comment
	if err := snap.DataTo(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

// ListFlatBySnip returns every comment on a snip, oldest first; tree
// construction is left to the service layer.
func (r *Repository) ListFlatBySnip(ctx context.Context, snipID string) ([]*Comment, error) {
	iter := r.collection().Where("snipId", "==", snipID).OrderBy("createdAt", firestore.Asc).Limit(MaxListSize).Documents(ctx)
	defer iter.Stop()

	var results []*Comment
	for {
		snap, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, err
		}
		var c Comment
		if err := snap.DataTo(&c); err != nil {
			return nil, err
		}
		results = append(results, &c)
	}
	return results, nil
}

// DeleteMany removes the given comment IDs and decrements the snip's
// commentCount by the number removed, all in one transaction.
func (r *Repository) DeleteMany(ctx context.Context, snipID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		for _, id := range ids {
			tx.Delete(r.collection().Doc(id))
		}
		return r.snips.IncrementCommentCount(tx, snipID, -int64(len(ids)))
	})
}
