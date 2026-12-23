package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Pinger abstracts dependency health checks so handlers stay unit-testable.
type Pinger func(ctx context.Context) error

// Handler serves liveness (/healthz) and readiness (/readyz) probes.
type Handler struct {
	postgres Pinger
	redis    Pinger
}

func NewHandler(postgres, redis Pinger) *Handler {
	return &Handler{postgres: postgres, redis: redis}
}

func (h *Handler) Register(r *gin.Engine) {
	r.GET("/healthz", h.Live)
	r.GET("/readyz", h.Ready)
}

func (h *Handler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "tfi-yuvatha-api",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	pgStatus := check(ctx, h.postgres)
	redisStatus := check(ctx, h.redis)

	code := http.StatusOK
	status := "ready"
	if pgStatus != "ok" || redisStatus != "ok" {
		code = http.StatusServiceUnavailable
		status = "degraded"
	}
	c.JSON(code, gin.H{
		"status":   status,
		"postgres": pgStatus,
		"redis":    redisStatus,
		"time":     time.Now().UTC().Format(time.RFC3339),
	})
}

func check(ctx context.Context, p Pinger) string {
	if p == nil {
		return "unconfigured"
	}
	if err := p(ctx); err != nil {
		return "down"
	}
	return "ok"
}