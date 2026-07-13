package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"snips-backend/internal/httputil"
	"snips-backend/internal/middleware"
)

// Handler exposes the auth service over HTTP.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler backed by svc.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// sessionRequest optionally carries the client's up-to-date profile info.
// The Firebase ID token's "name"/"picture" claims lag behind an
// updateProfile() call made moments earlier (e.g. right after sign-up)
// until the token is next refreshed, so the client sends its live
// currentUser.displayName/photoURL as a more current source of truth.
type sessionRequest struct {
	DisplayName string `json:"displayName"`
	PhotoURL    string `json:"photoUrl"`
}

// Register wires POST /auth/session onto the given (already authenticated)
// group.
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.POST("/auth/session", h.session)
}

func (h *Handler) session(c *gin.Context) {
	uid := middleware.UID(c)
	token := middleware.Token(c)
	displayName := middleware.StringClaim(token, "name")
	photoURL := middleware.StringClaim(token, "picture")

	var req sessionRequest
	if err := c.ShouldBindJSON(&req); err == nil {
		if req.DisplayName != "" {
			displayName = req.DisplayName
		}
		if req.PhotoURL != "" {
			photoURL = req.PhotoURL
		}
	}

	result, err := h.svc.Sync(c.Request.Context(), uid, displayName, photoURL)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, result)
}
