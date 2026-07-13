package follow

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"snips-backend/internal/httputil"
	"snips-backend/internal/middleware"
	"snips-backend/internal/user"
)

// Handler exposes the follow service over HTTP.
type Handler struct {
	svc   *Service
	users *user.Service
}

// NewHandler builds a Handler backed by svc.
func NewHandler(svc *Service, users *user.Service) *Handler {
	return &Handler{svc: svc, users: users}
}

// Register wires this handler's routes onto the given (authenticated) group.
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.POST("/users/:username/follow", h.follow)
	rg.DELETE("/users/:username/follow", h.unfollow)
	rg.GET("/users/:username/followers", h.followers)
	rg.GET("/users/:username/following", h.following)
}

func (h *Handler) resolveUsername(c *gin.Context) (*user.User, bool) {
	u, err := h.users.ProfileByUsername(c.Request.Context(), c.Param("username"))
	if errors.Is(err, user.ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "user not found")
		return nil, false
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return nil, false
	}
	return u, true
}

func (h *Handler) follow(c *gin.Context) {
	target, ok := h.resolveUsername(c)
	if !ok {
		return
	}

	err := h.svc.Follow(c.Request.Context(), middleware.UID(c), target.UID)
	if errors.Is(err, ErrSelfFollow) {
		httputil.Error(c, http.StatusBadRequest, "cannot follow yourself")
		return
	}
	if errors.Is(err, ErrAlreadyFollowing) {
		httputil.OK(c, http.StatusOK, gin.H{"following": true})
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, gin.H{"following": true})
}

func (h *Handler) unfollow(c *gin.Context) {
	target, ok := h.resolveUsername(c)
	if !ok {
		return
	}

	err := h.svc.Unfollow(c.Request.Context(), middleware.UID(c), target.UID)
	if errors.Is(err, ErrNotFollowing) {
		httputil.OK(c, http.StatusOK, gin.H{"following": false})
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, gin.H{"following": false})
}

// annotate marks, on each listed profile, whether the viewer already
// follows them — otherwise every row in a Followers/Following list would
// default to showing an actionable "Follow" button even when already
// following that person.
func (h *Handler) annotate(c *gin.Context, page *Page) {
	viewerUID := middleware.UID(c)
	if viewerUID == "" || page == nil || len(page.Users) == 0 {
		return
	}
	uids := make([]string, len(page.Users))
	for i, u := range page.Users {
		uids[i] = u.UID
	}
	set, err := h.svc.FollowingSet(c.Request.Context(), viewerUID, uids)
	if err != nil {
		return
	}
	for _, u := range page.Users {
		u.IsFollowedByMe = set[u.UID]
	}
}

func (h *Handler) followers(c *gin.Context) {
	target, ok := h.resolveUsername(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.svc.Followers(c.Request.Context(), target.UID, limit, c.Query("cursor"))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotate(c, page)
	httputil.OK(c, http.StatusOK, page)
}

func (h *Handler) following(c *gin.Context) {
	target, ok := h.resolveUsername(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.svc.Following(c.Request.Context(), target.UID, limit, c.Query("cursor"))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotate(c, page)
	httputil.OK(c, http.StatusOK, page)
}
