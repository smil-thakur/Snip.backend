package post

import (
	"errors"
	"regexp"
	"strings"
)

// ErrInvalidMedia is returned when contentHtml embeds an img/video/source
// src that doesn't point at our own Storage bucket. This is the
// authoritative check — the frontend's DOMPurify hook does the same thing,
// but a client could always bypass it by calling the API directly.
var ErrInvalidMedia = errors.New("embedded media must be hosted on this app's storage bucket")

// ErrEmptyContent is returned when a snip has neither text nor a media
// attachment. contentText is allowed to be empty (media-only snips are
// valid), but a snip can't be empty on both fronts.
var ErrEmptyContent = errors.New("snip must have text or an attached image/video")

var mediaSrcPattern = regexp.MustCompile(`(?i)<(?:img|video|source)\b[^>]*\bsrc=["']([^"']*)["']`)

// validateMediaSrcs rejects contentHTML containing any img/video/source src
// that isn't a URL under the given Firebase Storage bucket.
func validateMediaSrcs(contentHTML, storageBucket string) error {
	trustedPrefix := "https://firebasestorage.googleapis.com/v0/b/" + storageBucket + "/o/"
	for _, match := range mediaSrcPattern.FindAllStringSubmatch(contentHTML, -1) {
		src := match[1]
		if len(src) < len(trustedPrefix) || src[:len(trustedPrefix)] != trustedPrefix {
			return ErrInvalidMedia
		}
	}
	return nil
}

func hasEmbeddedMedia(contentHTML string) bool {
	return mediaSrcPattern.MatchString(contentHTML)
}

// validateNotEmpty rejects a snip with no text and no media attachment.
func validateNotEmpty(contentText, contentHTML string) error {
	if strings.TrimSpace(contentText) == "" && !hasEmbeddedMedia(contentHTML) {
		return ErrEmptyContent
	}
	return nil
}
