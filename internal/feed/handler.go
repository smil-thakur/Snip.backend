package feed

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"snips-backend/internal/httputil"
	"snips-backend/internal/middleware"
	"snips-backend/internal/post"
)

// LikeAnnotator mirrors post.LikeAnnotator so feed responses can also carry
// a "likedByMe" flag per snip.
type LikeAnnotator interface {
	LikedSet(ctx context.Context, uid string, snipIDs []string) (map[string]bool, error)
}

// Handler exposes the feed service over HTTP.
type Handler struct {
	svc   *Service
	likes LikeAnnotator
}

// NewHandler builds a Handler backed by svc.
func NewHandler(svc *Service, likes LikeAnnotator) *Handler {
	return &Handler{svc: svc, likes: likes}
}

// Register wires this handler's routes onto the given (authenticated) group.
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("/feed/home", h.home)
	rg.GET("/feed/discover", h.discover)
	rg.GET("/feed/following", h.following)
}

func (h *Handler) annotate(c *gin.Context, page *post.Page) {
	uid := middleware.UID(c)
	if uid == "" || page == nil || len(page.Snips) == 0 {
		return
	}
	ids := make([]string, len(page.Snips))
	for i, s := range page.Snips {
		ids[i] = s.ID
	}
	set, err := h.likes.LikedSet(c.Request.Context(), uid, ids)
	if err != nil {
		return
	}
	for _, s := range page.Snips {
		s.LikedByMe = set[s.ID]
	}
}

func (h *Handler) home(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.svc.Home(c.Request.Context(), middleware.UID(c), limit, c.Query("cursor"))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotate(c, page)
	httputil.OK(c, http.StatusOK, page)
}

func (h *Handler) discover(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.svc.Discover(c.Request.Context(), c.Query("sort"), limit, c.Query("cursor"))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotate(c, page)
	httputil.OK(c, http.StatusOK, page)
}

func (h *Handler) following(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.svc.Following(c.Request.Context(), middleware.UID(c), limit, c.Query("cursor"))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotate(c, page)
	httputil.OK(c, http.StatusOK, page)
}
