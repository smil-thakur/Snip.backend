package follow

import (
	"encoding/base64"
	"strconv"
	"time"
)

// encodeCursor/decodeCursor turn a createdAt timestamp into the opaque
// cursor string returned to (and accepted back from) the frontend.
func encodeCursor(t time.Time) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(t.UnixNano(), 10)))
}

func decodeCursor(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	nanos, err := strconv.ParseInt(string(b), 10, 64)
	if err != nil {
		return nil, err
	}
	t := time.Unix(0, nanos).UTC()
	return &t, nil
}
