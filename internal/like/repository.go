// Package like manages who has liked which snip and keeps each snip's
// denormalized like count in sync.
package like

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"snips-backend/internal/post"
)

// ErrAlreadyLiked is returned when the user has already liked this snip.
var ErrAlreadyLiked = errors.New("snip already liked")

// ErrNotLiked is returned when trying to unlike a snip that wasn't liked.
var ErrNotLiked = errors.New("snip not liked")

const likesCollection = "likes"

// Repository provides Firestore access to likes.
type Repository struct {
	db   *firestore.Client
	snips *post.Repository
}

// NewRepository builds a Repository backed by db, coordinating with the
// snips repository to keep like counts consistent.
func NewRepository(db *firestore.Client, snips *post.Repository) *Repository {
	return &Repository{db: db, snips: snips}
}

func docID(uid, snipID string) string {
	return fmt.Sprintf("%s_%s", uid, snipID)
}

// Like records that uid likes snipID and increments the snip's like count,
// atomically. It is a no-op error (ErrAlreadyLiked) if already liked.
func (r *Repository) Like(ctx context.Context, uid, snipID string) error {
	ref := r.db.Collection(likesCollection).Doc(docID(uid, snipID))
	return r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		if _, err := tx.Get(ref); err == nil {
			return ErrAlreadyLiked
		} else if status.Code(err) != codes.NotFound {
			return err
		}

		if err := tx.Set(ref, map[string]any{
			"uid":       uid,
			"snipId":    snipID,
			"createdAt": time.Now().UTC(),
		}); err != nil {
			return err
		}
		return r.snips.IncrementLikeCount(tx, snipID, 1)
	})
}

// Unlike removes uid's like on snipID and decrements the snip's like count.
func (r *Repository) Unlike(ctx context.Context, uid, snipID string) error {
	ref := r.db.Collection(likesCollection).Doc(docID(uid, snipID))
	return r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		if _, err := tx.Get(ref); status.Code(err) == codes.NotFound {
			return ErrNotLiked
		} else if err != nil {
			return err
		}

		tx.Delete(ref)
		return r.snips.IncrementLikeCount(tx, snipID, -1)
	})
}

// LikedSet returns the subset of snipIDs that uid has liked.
func (r *Repository) LikedSet(ctx context.Context, uid string, snipIDs []string) (map[string]bool, error) {
	result := make(map[string]bool, len(snipIDs))
	if len(snipIDs) == 0 {
		return result, nil
	}

	refs := make([]*firestore.DocumentRef, len(snipIDs))
	for i, id := range snipIDs {
		refs[i] = r.db.Collection(likesCollection).Doc(docID(uid, id))
	}

	snaps, err := r.db.GetAll(ctx, refs)
	if err != nil {
		return nil, err
	}
	for i, snap := range snaps {
		if snap.Exists() {
			result[snipIDs[i]] = true
		}
	}
	return result, nil
}
