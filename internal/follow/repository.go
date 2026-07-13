// Package follow manages the social graph (who follows whom) and keeps
// each profile's denormalized follower/following counts in sync.
package follow

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrAlreadyFollowing is returned when the follow relationship already exists.
var ErrAlreadyFollowing = errors.New("already following")

// ErrNotFollowing is returned when trying to unfollow a non-existent relationship.
var ErrNotFollowing = errors.New("not following")

// ErrSelfFollow is returned when a user tries to follow themselves.
var ErrSelfFollow = errors.New("cannot follow yourself")

const followsCollection = "follows"

// edge is a single follower -> following relationship document.
type edge struct {
	FollowerUID  string    `firestore:"followerUid"`
	FollowingUID string    `firestore:"followingUid"`
	CreatedAt    time.Time `firestore:"createdAt"`
}

// Repository provides Firestore access to the follow graph.
type Repository struct {
	db *firestore.Client
}

// NewRepository builds a Repository backed by the given Firestore client.
func NewRepository(db *firestore.Client) *Repository {
	return &Repository{db: db}
}

func docID(followerUID, followingUID string) string {
	return fmt.Sprintf("%s_%s", followerUID, followingUID)
}

func (r *Repository) collection() *firestore.CollectionRef {
	return r.db.Collection(followsCollection)
}

// Follow creates the followerUID -> followingUID edge, incrementing both
// profiles' counters within the same transaction. counterFn lets the caller
// (the follow.Service) reuse the user package's counter helpers without
// this package importing user directly.
func (r *Repository) Follow(ctx context.Context, followerUID, followingUID string, bumpCounters func(tx *firestore.Transaction, followerUID, followingUID string) error) error {
	if followerUID == followingUID {
		return ErrSelfFollow
	}
	ref := r.collection().Doc(docID(followerUID, followingUID))

	return r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		if _, err := tx.Get(ref); err == nil {
			return ErrAlreadyFollowing
		} else if status.Code(err) != codes.NotFound {
			return err
		}

		if err := tx.Set(ref, edge{FollowerUID: followerUID, FollowingUID: followingUID, CreatedAt: time.Now().UTC()}); err != nil {
			return err
		}
		return bumpCounters(tx, followerUID, followingUID)
	})
}

// Unfollow removes the followerUID -> followingUID edge, decrementing both
// profiles' counters.
func (r *Repository) Unfollow(ctx context.Context, followerUID, followingUID string, bumpCounters func(tx *firestore.Transaction, followerUID, followingUID string) error) error {
	ref := r.collection().Doc(docID(followerUID, followingUID))

	return r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		if _, err := tx.Get(ref); status.Code(err) == codes.NotFound {
			return ErrNotFollowing
		} else if err != nil {
			return err
		}

		tx.Delete(ref)
		return bumpCounters(tx, followerUID, followingUID)
	})
}

// FollowingSet returns the subset of targetUIDs that followerUID follows.
// Used to annotate profile/follower/following lists with "am I already
// following this person" without one request per row.
func (r *Repository) FollowingSet(ctx context.Context, followerUID string, targetUIDs []string) (map[string]bool, error) {
	result := make(map[string]bool, len(targetUIDs))
	if len(targetUIDs) == 0 {
		return result, nil
	}

	refs := make([]*firestore.DocumentRef, len(targetUIDs))
	for i, targetUID := range targetUIDs {
		refs[i] = r.collection().Doc(docID(followerUID, targetUID))
	}

	snaps, err := r.db.GetAll(ctx, refs)
	if err != nil {
		return nil, err
	}
	for i, snap := range snaps {
		if snap.Exists() {
			result[targetUIDs[i]] = true
		}
	}
	return result, nil
}

// IsFollowing reports whether followerUID already follows followingUID.
func (r *Repository) IsFollowing(ctx context.Context, followerUID, followingUID string) (bool, error) {
	_, err := r.collection().Doc(docID(followerUID, followingUID)).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// FollowingUIDs returns up to limit UIDs that uid follows, most recent first.
// Used to build the home feed's author set (Firestore's "in" filter caps at
// 30 values, so this is also the effective feed-source limit for MVP).
func (r *Repository) FollowingUIDs(ctx context.Context, uid string, limit int) ([]string, error) {
	iter := r.collection().Where("followerUid", "==", uid).OrderBy("createdAt", firestore.Desc).Limit(limit).Documents(ctx)
	defer iter.Stop()

	var uids []string
	for {
		snap, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, err
		}
		var e edge
		if err := snap.DataTo(&e); err != nil {
			return nil, err
		}
		uids = append(uids, e.FollowingUID)
	}
	return uids, nil
}

// ListFollowers returns a page of UIDs that follow uid, most recent first.
func (r *Repository) ListFollowers(ctx context.Context, uid string, limit int, afterCreatedAt *time.Time) ([]string, *time.Time, error) {
	q := r.collection().Where("followingUid", "==", uid).OrderBy("createdAt", firestore.Desc).Limit(limit)
	if afterCreatedAt != nil {
		q = q.StartAfter(*afterCreatedAt)
	}
	return r.drainEdges(ctx, q, limit, true)
}

// ListFollowing returns a page of UIDs that uid follows, most recent first.
func (r *Repository) ListFollowing(ctx context.Context, uid string, limit int, afterCreatedAt *time.Time) ([]string, *time.Time, error) {
	q := r.collection().Where("followerUid", "==", uid).OrderBy("createdAt", firestore.Desc).Limit(limit)
	if afterCreatedAt != nil {
		q = q.StartAfter(*afterCreatedAt)
	}
	return r.drainEdges(ctx, q, limit, false)
}

func (r *Repository) drainEdges(ctx context.Context, q firestore.Query, limit int, wantFollower bool) ([]string, *time.Time, error) {
	iter := q.Documents(ctx)
	defer iter.Stop()

	var uids []string
	var lastCreatedAt *time.Time
	for {
		snap, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		var e edge
		if err := snap.DataTo(&e); err != nil {
			return nil, nil, err
		}
		if wantFollower {
			uids = append(uids, e.FollowerUID)
		} else {
			uids = append(uids, e.FollowingUID)
		}
		createdAt := e.CreatedAt
		lastCreatedAt = &createdAt
	}
	if len(uids) < limit {
		lastCreatedAt = nil
	}
	return uids, lastCreatedAt, nil
}
