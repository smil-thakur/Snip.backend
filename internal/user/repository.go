package user

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrNotFound is returned when a user profile does not exist.
var ErrNotFound = errors.New("user not found")

// ErrUsernameTaken is returned when a username is already reserved by
// another account.
var ErrUsernameTaken = errors.New("username already taken")

const (
	usersCollection     = "users"
	usernamesCollection = "usernames"
)

// Repository provides Firestore access to user profiles and the username
// reservation index.
type Repository struct {
	db *firestore.Client
}

// NewRepository builds a Repository backed by the given Firestore client.
func NewRepository(db *firestore.Client) *Repository {
	return &Repository{db: db}
}

func (r *Repository) doc(uid string) *firestore.DocumentRef {
	return r.db.Collection(usersCollection).Doc(uid)
}

func normalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// GetByUID fetches a profile by Firebase UID.
func (r *Repository) GetByUID(ctx context.Context, uid string) (*User, error) {
	snap, err := r.doc(uid).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var u User
	if err := snap.DataTo(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

// GetByUsername resolves a username to its profile via the usernames index.
func (r *Repository) GetByUsername(ctx context.Context, username string) (*User, error) {
	snap, err := r.db.Collection(usernamesCollection).Doc(normalizeUsername(username)).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var ref struct {
		UID string `firestore:"uid"`
	}
	if err := snap.DataTo(&ref); err != nil {
		return nil, err
	}
	return r.GetByUID(ctx, ref.UID)
}

// EnsureUser creates a profile document for uid if one doesn't already
// exist. It returns the (possibly pre-existing) profile and whether it was
// newly created.
func (r *Repository) EnsureUser(ctx context.Context, uid, displayName, photoURL string) (*User, bool, error) {
	existing, err := r.GetByUID(ctx, uid)
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return nil, false, err
	}

	u := &User{
		UID:         uid,
		DisplayName: displayName,
		PhotoURL:    photoURL,
		CreatedAt:   time.Now().UTC(),
	}
	if _, err := r.doc(uid).Create(ctx, u); err != nil {
		return nil, false, err
	}
	return u, true, nil
}

// ClaimUsername atomically reserves username for uid, releasing any
// previous reservation the same account held.
func (r *Repository) ClaimUsername(ctx context.Context, uid, username string) (*User, error) {
	normalized := normalizeUsername(username)
	usernameRef := r.db.Collection(usernamesCollection).Doc(normalized)
	userRef := r.doc(uid)

	err := r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		userSnap, err := tx.Get(userRef)
		if err != nil {
			return err
		}
		var current User
		if err := userSnap.DataTo(&current); err != nil {
			return err
		}

		if usernameSnap, err := tx.Get(usernameRef); err == nil {
			var ref struct {
				UID string `firestore:"uid"`
			}
			_ = usernameSnap.DataTo(&ref)
			if ref.UID != uid {
				return ErrUsernameTaken
			}
		} else if status.Code(err) != codes.NotFound {
			return err
		}

		if current.Username != "" && normalizeUsername(current.Username) != normalized {
			tx.Delete(r.db.Collection(usernamesCollection).Doc(normalizeUsername(current.Username)))
		}

		if err := tx.Set(usernameRef, map[string]any{"uid": uid}); err != nil {
			return err
		}
		return tx.Update(userRef, []firestore.Update{{Path: "username", Value: username}})
	})
	if err != nil {
		return nil, err
	}
	return r.GetByUID(ctx, uid)
}

// UpdateProfile applies partial profile field updates.
func (r *Repository) UpdateProfile(ctx context.Context, uid string, req UpdateProfileRequest) (*User, error) {
	updates := make([]firestore.Update, 0, 3)
	if req.DisplayName != nil {
		updates = append(updates, firestore.Update{Path: "displayName", Value: *req.DisplayName})
	}
	if req.Bio != nil {
		updates = append(updates, firestore.Update{Path: "bio", Value: *req.Bio})
	}
	if req.PhotoURL != nil {
		updates = append(updates, firestore.Update{Path: "photoUrl", Value: *req.PhotoURL})
	}
	if len(updates) > 0 {
		if _, err := r.doc(uid).Update(ctx, updates); err != nil {
			return nil, err
		}
	}
	return r.GetByUID(ctx, uid)
}

// BackfillProfile fills in displayName/photoURL fields that are still
// blank, leaving any already-set (including user-edited) values untouched.
func (r *Repository) BackfillProfile(ctx context.Context, uid, displayName, photoURL string) (*User, error) {
	current, err := r.GetByUID(ctx, uid)
	if err != nil {
		return nil, err
	}

	updates := make([]firestore.Update, 0, 2)
	if current.DisplayName == "" && displayName != "" {
		updates = append(updates, firestore.Update{Path: "displayName", Value: displayName})
	}
	if current.PhotoURL == "" && photoURL != "" {
		updates = append(updates, firestore.Update{Path: "photoUrl", Value: photoURL})
	}
	if len(updates) == 0 {
		return current, nil
	}
	if _, err := r.doc(uid).Update(ctx, updates); err != nil {
		return nil, err
	}
	return r.GetByUID(ctx, uid)
}

// IncrementCounter bumps one of the denormalized count fields
// (followersCount/followingCount/snipsCount) by delta within tx.
func (r *Repository) IncrementCounter(tx *firestore.Transaction, uid, field string, delta int64) error {
	return tx.Update(r.doc(uid), []firestore.Update{
		{Path: field, Value: firestore.Increment(delta)},
	})
}

// Search returns up to limit profiles whose username starts with prefix, for
// the discover page's people search.
func (r *Repository) Search(ctx context.Context, prefix string, limit int) ([]*User, error) {
	normalized := normalizeUsername(prefix)
	iter := r.db.Collection(usersCollection).
		OrderBy("username", firestore.Asc).
		StartAt(normalized).
		EndAt(normalized + "").
		Limit(limit).
		Documents(ctx)
	defer iter.Stop()

	var results []*User
	for {
		snap, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, err
		}
		var u User
		if err := snap.DataTo(&u); err != nil {
			return nil, err
		}
		results = append(results, &u)
	}
	return results, nil
}
