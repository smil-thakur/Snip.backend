package like

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"snips-backend/internal/httputil"
	"snips-backend/internal/middleware"
)

// Handler exposes the like service over HTTP.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler backed by svc.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register wires this handler's routes onto the given (authenticated) group.
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.POST("/snips/:id/like", h.like)
	rg.DELETE("/snips/:id/like", h.unlike)
}

func (h *Handler) like(c *gin.Context) {
	err := h.svc.Like(c.Request.Context(), middleware.UID(c), c.Param("id"))
	if errors.Is(err, ErrAlreadyLiked) {
		httputil.OK(c, http.StatusOK, gin.H{"liked": true})
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, gin.H{"liked": true})
}

func (h *Handler) unlike(c *gin.Context) {
	err := h.svc.Unlike(c.Request.Context(), middleware.UID(c), c.Param("id"))
	if errors.Is(err, ErrNotLiked) {
		httputil.OK(c, http.StatusOK, gin.H{"liked": false})
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.OK(c, http.StatusOK, gin.H{"liked": false})
}
