// Package user owns Firestore-backed profile data and username reservation.
package user

import "time"

// User is a public profile document stored at users/{uid}.
type User struct {
	UID             string    `json:"uid" firestore:"uid"`
	Username        string    `json:"username" firestore:"username"`
	DisplayName     string    `json:"displayName" firestore:"displayName"`
	Bio             string    `json:"bio" firestore:"bio"`
	PhotoURL        string    `json:"photoUrl" firestore:"photoUrl"`
	CreatedAt       time.Time `json:"createdAt" firestore:"createdAt"`
	FollowersCount  int64     `json:"followersCount" firestore:"followersCount"`
	FollowingCount  int64     `json:"followingCount" firestore:"followingCount"`
	SnipsCount      int64     `json:"snipsCount" firestore:"snipsCount"`

	// IsFollowedByMe is populated per-request by the HTTP layer (via the
	// follow service) for the current caller; it is never persisted to
	// Firestore and is left false on the caller's own profile.
	IsFollowedByMe bool `json:"isFollowedByMe" firestore:"-"`
}

// UpdateProfileRequest is the PATCH /users/me payload.
type UpdateProfileRequest struct {
	Username    *string `json:"username,omitempty" binding:"omitempty,min=3,max=20,alphanum"`
	DisplayName *string `json:"displayName,omitempty" binding:"omitempty,max=50"`
	Bio         *string `json:"bio,omitempty" binding:"omitempty,max=160"`
	PhotoURL    *string `json:"photoUrl,omitempty"`
}
