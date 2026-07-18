// Package post owns "snips" — the short rich-text posts users publish.
package post

import (
	"encoding/json"
	"time"
)

// Snip is a single published post, stored at snips/{id}.
type Snip struct {
	ID              string          `json:"id" firestore:"id"`
	AuthorUID       string          `json:"authorUid" firestore:"authorUid"`
	AuthorUsername  string          `json:"authorUsername" firestore:"authorUsername"`
	AuthorName      string          `json:"authorName" firestore:"authorName"`
	AuthorPhotoURL  string          `json:"authorPhotoUrl" firestore:"authorPhotoUrl"`
	ContentDelta    json.RawMessage `json:"contentDelta" firestore:"contentDelta"`
	ContentHTML     string          `json:"contentHtml" firestore:"contentHtml"`
	ContentText     string          `json:"contentText" firestore:"contentText"`
	CreatedAt       time.Time       `json:"createdAt" firestore:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt" firestore:"updatedAt"`
	Edited          bool            `json:"edited" firestore:"edited"`
	LikeCount       int64           `json:"likeCount" firestore:"likeCount"`
	CommentCount    int64           `json:"commentCount" firestore:"commentCount"`
	Tags            []string        `json:"tags" firestore:"tags"`

	// ContentTokens is a lowercased-word index of ContentText used only for
	// the free-text search query; it's never rendered by the client.
	ContentTokens []string `json:"-" firestore:"contentTokens"`

	// LikedByMe is populated per-request by the HTTP layer (via the like
	// service) for the current caller; it is never persisted to Firestore.
	LikedByMe bool `json:"likedByMe" firestore:"-"`
}

// MaxContentLength is the maximum allowed plain-text length of a snip.
const MaxContentLength = 1000

// MaxTags is the maximum number of tags a single snip may carry.
const MaxTags = 3

// MaxContentDeltaBytes/MaxContentHTMLLength bound the Quill Delta JSON and
// rendered HTML a client can submit. contentText already caps plain-text at
// 1000 chars, but delta/HTML aren't derived from it server-side — without
// their own limits a client could submit multi-megabyte payloads (storage
// cost abuse, risk of exceeding Firestore's 1 MiB document limit). 20,000
// is generous headroom over what reasonable formatting of a 1000-char post
// would ever produce.
const MaxContentDeltaBytes = 20000
const MaxContentHTMLLength = 20000

// normalize fills in defaults for fields that may be absent on documents
// written before a given field existed (e.g. Tags on pre-tagging snips),
// so the JSON contract always serializes an array, never null.
func (s *Snip) normalize() {
	if s.Tags == nil {
		s.Tags = []string{}
	}
}

// CreateSnipRequest is the POST /snips payload. ContentDelta is the raw
// Quill Delta JSON kept so the composer can support future editing;
// ContentHTML/ContentText are derived client-side for rendering and search.
type CreateSnipRequest struct {
	ContentDelta json.RawMessage `json:"contentDelta" binding:"required,max=20000"`
	ContentHTML  string          `json:"contentHtml" binding:"required,max=20000"`
	// Not "required": a snip may carry only an image/video attachment with
	// no text, in which case contentText is legitimately empty.
	ContentText  string          `json:"contentText" binding:"max=1000"`
	Tags         []string        `json:"tags" binding:"max=3,dive,max=30"`
}

// UpdateSnipRequest is the PATCH /snips/:id payload — same shape as
// CreateSnipRequest since editing replaces the full content + tags.
type UpdateSnipRequest struct {
	ContentDelta json.RawMessage `json:"contentDelta" binding:"required,max=20000"`
	ContentHTML  string          `json:"contentHtml" binding:"required,max=20000"`
	// Not "required": a snip may carry only an image/video attachment with
	// no text, in which case contentText is legitimately empty.
	ContentText  string          `json:"contentText" binding:"max=1000"`
	Tags         []string        `json:"tags" binding:"max=3,dive,max=30"`
}

// Page is a cursor-paginated list of snips.
type Page struct {
	Snips      []*Snip `json:"snips"`
	NextCursor string  `json:"nextCursor,omitempty"`
}
