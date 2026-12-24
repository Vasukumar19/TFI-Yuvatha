package rankings

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/httputil"
)

type Handler struct {
	svc     *Service
	authSvc *auth.Service
}

func NewHandler(svc *Service, authSvc *auth.Service) *Handler {
	return &Handler{svc: svc, authSvc: authSvc}
}

func (h *Handler) Register(api *gin.RouterGroup, requireAuth gin.HandlerFunc) {
	api.GET("/home", h.Home)
	api.POST("/presence", h.Presence)
	api.GET("/rankings", h.Rankings)
	api.GET("/battles/:id/share.png", h.SharePNG)

	api.GET("/battles/:id/result", requireAuth, h.BattleResult)
	api.GET("/me/battles", requireAuth, h.MyBattles)

	daily := api.Group("/battles/daily", requireAuth)
	daily.GET("/status", h.DailyStatus)
	daily.POST("/start", h.DailyStart)
	daily.POST("/:id/answer", h.DailyAnswer)
}

func (h *Handler) optionalUserID(c *gin.Context) string {
	if h.authSvc == nil {
		return ""
	}
	raw, err := c.Cookie(auth.SessionCookieName)
	if err != nil || raw == "" {
		return ""
	}
	u, err := h.authSvc.Authenticate(c.Request.Context(), raw)
	if err != nil {
		return ""
	}
	return u.ID
}

func (h *Handler) Presence(c *gin.Context) {
	if h.svc == nil {
		c.JSON(http.StatusOK, gin.H{"onlineCount": 0})
		return
	}
	member := PresenceMemberKey(h.optionalUserID(c), c.ClientIP(), c.Request.UserAgent())
	count := h.svc.TouchAndCountOnline(c.Request.Context(), member)
	c.JSON(http.StatusOK, gin.H{"onlineCount": count})
}

func (h *Handler) Home(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database unavailable.", nil)
		return
	}
	res, err := h.svc.GetHome(c.Request.Context(), h.optionalUserID(c))
	if err != nil {
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not load home data.", nil)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) Rankings(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database unavailable.", nil)
		return
	}
	res, err := h.svc.GetRankings(c.Request.Context(), c.Query("tab"))
	if err != nil {
		if errors.Is(err, ErrInvalidTab) {
			httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not load rankings.", nil)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) BattleResult(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Service unavailable.", nil)
		return
	}
	res, err := h.svc.GetBattleResult(c.Request.Context(), c.Param("id"), u.ID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) SharePNG(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Service unavailable.", nil)
		return
	}
	data, err := h.svc.GetShareCardData(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	pngBytes, err := RenderShareCardPNG(*data)
	if err != nil {
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not render share image.", nil)
		return
	}
	// Explicitly ensure public share card never leaks session cookies or private headers.
	c.Header("Cache-Control", "public, max-age=300")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "image/png", pngBytes)
}

func (h *Handler) MyBattles(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Service unavailable.", nil)
		return
	}
	res, err := h.svc.GetMyBattles(c.Request.Context(), u.ID, c.Query("cursor"), ParseLimit(c.Query("limit"), 20))
	if err != nil {
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not load battle history.", nil)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) DailyStatus(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Service unavailable.", nil)
		return
	}
	res, err := h.svc.GetDailyStatus(c.Request.Context(), u.ID)
	if err != nil {
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not load daily status.", nil)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) DailyStart(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Service unavailable.", nil)
		return
	}
	res, err := h.svc.StartDaily(c.Request.Context(), u.ID)
	if err != nil {
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not start daily round.", nil)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) DailyAnswer(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Service unavailable.", nil)
		return
	}
	var req struct {
		Index  int    `json:"index"`
		Option string `json:"option"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.AnswerDaily(c.Request.Context(), c.Param("id"), u.ID, req.Index, req.Option)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func writeErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, ErrForbidden):
		httputil.WriteError(c, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, ErrBattleNotSettled), errors.Is(err, ErrDailyCompleted):
		httputil.WriteError(c, http.StatusConflict, "CONFLICT", err.Error(), nil)
	case errors.Is(err, ErrInvalidOption), errors.Is(err, ErrBadQuestionIndex):
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	default:
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Request failed.", nil)
	}
}