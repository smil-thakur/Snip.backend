package post

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

// cursor is the opaque pagination position encoded into Page.NextCursor.
type cursor struct {
	CreatedAt time.Time `json:"c"`
	LikeCount int64     `json:"l"`
}

func encodeCursor(cur cursor) string {
	b, _ := json.Marshal(cur)
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeCursor parses an opaque cursor string. An empty string decodes to a
// zero-value cursor (i.e. "start from the beginning").
func decodeCursor(s string) (cursor, error) {
	var cur cursor
	if s == "" {
		return cur, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cur, err
	}
	if err := json.Unmarshal(b, &cur); err != nil {
		return cur, err
	}
	return cur, nil
}
