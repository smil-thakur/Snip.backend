package comment

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"snips-backend/internal/httputil"
	"snips-backend/internal/middleware"
)

// Handler exposes the comment service over HTTP.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler backed by svc.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register wires this handler's routes onto the given (authenticated) group.
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.POST("/snips/:id/comments", h.create)
	rg.GET("/snips/:id/comments", h.list)
	rg.DELETE("/comments/:id", h.delete)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.svc.Create(c.Request.Context(), middleware.UID(c), c.Param("id"), req.ParentID, req.Text)
	if errors.Is(err, ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "parent comment not found")
		return
	}
	if errors.Is(err, ErrParentMismatch) {
		httputil.Error(c, http.StatusBadRequest, "parent comment does not belong to this snip")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusCreated, created)
}

func (h *Handler) list(c *gin.Context) {
	comments, err := h.svc.ListBySnip(c.Request.Context(), c.Param("id"))
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, gin.H{"comments": comments})
}

func (h *Handler) delete(c *gin.Context) {
	err := h.svc.Delete(c.Request.Context(), c.Param("id"), middleware.UID(c))
	if errors.Is(err, ErrNotFound) {
		httputil.Error(c, http.StatusNotFound, "comment not found")
		return
	}
	if errors.Is(err, ErrForbidden) {
		httputil.Error(c, http.StatusForbidden, "not the author of this comment")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}
