// Package comment owns nested comments/replies attached to a snip.
package comment

import "time"

// MaxTextLength is the maximum length of a single comment's text.
const MaxTextLength = 500

// MaxListSize caps how many comments are fetched per snip; there is no
// pagination for v1 since comment volume is expected to stay modest.
const MaxListSize = 500

// Comment is a single comment or reply, stored at comments/{id}.
type Comment struct {
	ID             string    `json:"id" firestore:"id"`
	SnipID         string    `json:"snipId" firestore:"snipId"`
	ParentID       string    `json:"parentId" firestore:"parentId"`
	AuthorUID      string    `json:"authorUid" firestore:"authorUid"`
	AuthorUsername string    `json:"authorUsername" firestore:"authorUsername"`
	AuthorName     string    `json:"authorName" firestore:"authorName"`
	AuthorPhotoURL string    `json:"authorPhotoUrl" firestore:"authorPhotoUrl"`
	Text           string    `json:"text" firestore:"text"`
	CreatedAt      time.Time `json:"createdAt" firestore:"createdAt"`

	// Replies is populated only in the GET /snips/:id/comments response
	// tree (built server-side from the flat collection); never persisted.
	Replies []*Comment `json:"replies" firestore:"-"`
}

// CreateCommentRequest is the POST /snips/:id/comments payload. An empty
// ParentID means a top-level comment; a non-empty one must reference an
// existing comment on the same snip.
type CreateCommentRequest struct {
	ParentID string `json:"parentId"`
	Text     string `json:"text" binding:"required,max=500"`
}
