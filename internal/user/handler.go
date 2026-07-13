package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"snips-backend/internal/httputil"
	"snips-backend/internal/middleware"
)

// FollowAnnotator reports which of a set of target UIDs the given follower
// UID already follows. Satisfied by *follow.Service; kept as an interface
// here so user doesn't import follow (which itself imports user).
type FollowAnnotator interface {
	FollowingSet(ctx context.Context, followerUID string, targetUIDs []string) (map[string]bool, error)
}

// Handler exposes the user service over HTTP.
type Handler struct {
	svc     *Service
	follows FollowAnnotator
}

// NewHandler builds a Handler backed by svc.
func NewHandler(svc *Service, follows FollowAnnotator) *Handler {
	return &Handler{svc: svc, follows: follows}
}

// Register wires the handler's routes onto the given group.
// GET/PATCH /users/me and GET /users/:username are registered here.
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("/users/me", h.getMe)
	rg.PATCH("/users/me", h.updateMe)
	rg.GET("/users/:username", h.getByUsername)
	rg.GET("/search/users", h.search)
}

func (h *Handler) getMe(c *gin.Context) {
	uid := middleware.UID(c)
	u, err := h.svc.Profile(c.Request.Context(), uid)
	if errors.Is(err, ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "profile not found")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, u)
}

func (h *Handler) updateMe(c *gin.Context) {
	uid := middleware.UID(c)
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	u, err := h.svc.UpdateProfile(c.Request.Context(), uid, req)
	if errors.Is(err, ErrUsernameTaken) {
		httputil.Error(c, http.StatusConflict, "username already taken")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, u)
}

func (h *Handler) getByUsername(c *gin.Context) {
	u, err := h.svc.ProfileByUsername(c.Request.Context(), c.Param("username"))
	if errors.Is(err, ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	viewerUID := middleware.UID(c)
	if viewerUID != "" && viewerUID != u.UID {
		if set, err := h.follows.FollowingSet(c.Request.Context(), viewerUID, []string{u.UID}); err == nil {
			u.IsFollowedByMe = set[u.UID]
		}
	}

	httputil.OK(c, http.StatusOK, u)
}

func (h *Handler) search(c *gin.Context) {
	prefix := c.Query("q")
	users, err := h.svc.Search(c.Request.Context(), prefix, 20)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, users)
}
