package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MaxBodyBytes caps request body size before JSON binding ever runs, so an
// oversized payload is rejected while still being read rather than fully
// buffered into memory first. Field-level "max" binding tags (e.g. on
// ContentDelta/ContentHTML) narrow this further per-field; this is the
// blunt, request-wide backstop.
func MaxBodyBytes(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}
