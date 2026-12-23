package heroes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/httputil"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("/heroes", h.List)
}

func (h *Handler) List(c *gin.Context) {
	if h.repo == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database is not available.", nil)
		return
	}
	list, err := h.repo.List(c.Request.Context())
	if err != nil {
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load heroes.", nil)
		return
	}
	c.JSON(http.StatusOK, gin.H{"heroes": list})
}