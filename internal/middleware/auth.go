// Package middleware holds cross-cutting Gin middleware (auth, CORS) shared
// by every service's routes.
package middleware

import (
	"net/http"
	"strings"

	"firebase.google.com/go/v4/auth"
	"github.com/gin-gonic/gin"

	"snips-backend/internal/httputil"
)

// UIDKey is the gin.Context key the authenticated Firebase UID is stored
// under by RequireAuth.
const UIDKey = "uid"

// TokenKey is the gin.Context key the verified Firebase ID token (with its
// claims) is stored under by RequireAuth.
const TokenKey = "firebaseToken"

// RequireAuth verifies the "Authorization: Bearer <idToken>" header against
// Firebase Auth and stores the resulting UID on the request context. Requests
// without a valid token are rejected with 401.
func RequireAuth(authClient *auth.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			httputil.Error(c, http.StatusUnauthorized, "missing bearer token")
			return
		}

		idToken := strings.TrimPrefix(header, "Bearer ")
		token, err := authClient.VerifyIDToken(c.Request.Context(), idToken)
		if err != nil {
			httputil.Error(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		c.Set(UIDKey, token.UID)
		c.Set(TokenKey, token)
		c.Next()
	}
}

// UID returns the authenticated user's Firebase UID set by RequireAuth.
func UID(c *gin.Context) string {
	uid, _ := c.Get(UIDKey)
	s, _ := uid.(string)
	return s
}

// Token returns the verified Firebase ID token set by RequireAuth, or nil if
// unavailable.
func Token(c *gin.Context) *auth.Token {
	t, _ := c.Get(TokenKey)
	tok, _ := t.(*auth.Token)
	return tok
}

// StringClaim reads a string claim (e.g. "name", "picture") off the token,
// returning "" if absent or of a different type.
func StringClaim(token *auth.Token, key string) string {
	if token == nil {
		return ""
	}
	v, ok := token.Claims[key].(string)
	if !ok {
		return ""
	}
	return v
}
