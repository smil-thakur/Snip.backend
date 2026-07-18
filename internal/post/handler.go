package post

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"snips-backend/internal/httputil"
	"snips-backend/internal/middleware"
	"snips-backend/internal/user"
)

// LikeAnnotator reports which of a set of snip IDs the given uid has liked.
// Satisfied by *like.Service; kept as an interface here so post doesn't
// import the like package (which itself imports post).
type LikeAnnotator interface {
	LikedSet(ctx context.Context, uid string, snipIDs []string) (map[string]bool, error)
}

// Handler exposes the snip service over HTTP.
type Handler struct {
	svc   *Service
	users *user.Service
	likes LikeAnnotator
}

// NewHandler builds a Handler backed by svc. likes may be nil if like
// annotation isn't needed by the caller (tests, etc).
func NewHandler(svc *Service, users *user.Service, likes LikeAnnotator) *Handler {
	return &Handler{svc: svc, users: users, likes: likes}
}

func (h *Handler) annotateOne(c *gin.Context, s *Snip) {
	uid := middleware.UID(c)
	if h.likes == nil || uid == "" || s == nil {
		return
	}
	set, err := h.likes.LikedSet(c.Request.Context(), uid, []string{s.ID})
	if err != nil {
		return
	}
	s.LikedByMe = set[s.ID]
}

func (h *Handler) annotatePage(c *gin.Context, page *Page) {
	uid := middleware.UID(c)
	if h.likes == nil || uid == "" || page == nil || len(page.Snips) == 0 {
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

// Register wires this handler's routes onto the given (authenticated) group.
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.POST("/snips", h.create)
	rg.GET("/snips/:id", h.get)
	rg.PATCH("/snips/:id", h.update)
	rg.DELETE("/snips/:id", h.delete)
	rg.GET("/users/:username/snips", h.listByAuthor)
	rg.GET("/search/snips", h.search)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateSnipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	s, err := h.svc.Create(c.Request.Context(), middleware.UID(c), req)
	if errors.Is(err, ErrInvalidMedia) || errors.Is(err, ErrEmptyContent) {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusCreated, s)
}

func (h *Handler) get(c *gin.Context) {
	s, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if errors.Is(err, ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "snip not found")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotateOne(c, s)
	httputil.OK(c, http.StatusOK, s)
}

func (h *Handler) update(c *gin.Context) {
	var req UpdateSnipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	s, err := h.svc.Update(c.Request.Context(), c.Param("id"), middleware.UID(c), req)
	if errors.Is(err, ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "snip not found")
		return
	}
	if errors.Is(err, ErrForbidden) {
		httputil.Error(c, http.StatusForbidden, "not the author of this snip")
		return
	}
	if errors.Is(err, ErrInvalidMedia) || errors.Is(err, ErrEmptyContent) {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotateOne(c, s)
	httputil.OK(c, http.StatusOK, s)
}

func (h *Handler) delete(c *gin.Context) {
	err := h.svc.Delete(c.Request.Context(), c.Param("id"), middleware.UID(c))
	if errors.Is(err, ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "snip not found")
		return
	}
	if errors.Is(err, ErrForbidden) {
		httputil.Error(c, http.StatusForbidden, "not the author of this snip")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listByAuthor(c *gin.Context) {
	author, err := h.users.ProfileByUsername(c.Request.Context(), c.Param("username"))
	if errors.Is(err, user.ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.svc.ListByAuthor(c.Request.Context(), author.UID, limit, c.Query("cursor"))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotatePage(c, page)
	httputil.OK(c, http.StatusOK, page)
}

func (h *Handler) search(c *gin.Context) {
	var tags []string
	if raw := c.Query("tags"); raw != "" {
		tags = strings.Split(raw, ",")
	}

	limit, _ := strconv.Atoi(c.Query("limit"))
	page, err := h.svc.Search(c.Request.Context(), c.Query("q"), tags, limit, c.Query("cursor"))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	h.annotatePage(c, page)
	httputil.OK(c, http.StatusOK, page)
}
