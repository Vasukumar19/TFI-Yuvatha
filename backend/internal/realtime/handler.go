package realtime

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/httputil"
	"tfi-yuvatha/backend/internal/matchmaking"
)

type Handler struct {
	hub     *Hub
	authSvc *auth.Service
}

func NewHandler(hub *Hub, authSvc *auth.Service) *Handler {
	return &Handler{hub: hub, authSvc: authSvc}
}

func (h *Handler) Register(router *gin.Engine, api *gin.RouterGroup, requireAuth gin.HandlerFunc) {
	router.GET("/ws", h.WebSocket)

	mm := api.Group("/matchmaking", requireAuth)
	mm.POST("/queue", h.JoinQueue)
	mm.DELETE("/queue", h.CancelQueue)

	api.GET("/invites/:code", h.GetInvite)
	inv := api.Group("/invites", requireAuth)
	inv.POST("", h.CreateInvite)
	inv.POST("/:code/accept", h.AcceptInvite)
	inv.DELETE("/:code", h.CancelInvite)

	battles := api.Group("/battles", requireAuth)
	battles.POST("/bot", h.StartBotBattle)
	battles.POST("/practice", h.StartBotBattle)
	battles.GET("/:id", h.GetBattleSnapshot)
	battles.POST("/:id/claim-win", h.ClaimWin)
	battles.POST("/:id/rematch", h.Rematch)
}

func (h *Handler) WebSocket(c *gin.Context) {
	if h.hub != nil && !h.hub.allow(c.Request.Context(), "rl:wsconn:"+c.ClientIP(), h.hub.cfg.WSConnLimit, time.Minute) {
		httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many WebSocket connections.", nil)
		return
	}
	if h.hub == nil || h.authSvc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "REALTIME_UNAVAILABLE", "Real-time server unavailable.", nil)
		return
	}
	raw, err := c.Cookie(auth.SessionCookieName)
	if err != nil || raw == "" {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
		return
	}
	u, err := h.authSvc.Authenticate(c.Request.Context(), raw)
	if err != nil {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Invalid session.", nil)
		return
	}
	h.hub.ServeWS(c.Writer, c.Request, u)
}

func (h *Handler) JoinQueue(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil || h.hub.queue == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Matchmaking unavailable.", nil)
		return
	}
	if !h.hub.allow(c.Request.Context(), "rl:qjoin:"+u.ID, limitQueueJoinMax, limitQueueJoinWindow) {
		httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many queue requests.", nil)
		return
	}
	var req struct {
		Mode string `json:"mode"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.Mode == "" {
		req.Mode = matchmaking.ModeQuiz1v1
	}
	if u.SelectedHeroID == "" {
		httputil.WriteError(c, http.StatusBadRequest, "HERO_REQUIRED", "Select a hero first.", nil)
		return
	}
	t, err := h.hub.queue.Join(c.Request.Context(), req.Mode, u.ID, u.SelectedHeroID, h.hub.cfg.Clock.Now().UTC().Truncate(time.Millisecond))
	if err != nil {
		if errors.Is(err, matchmaking.ErrAlreadyQueued) {
			httputil.WriteError(c, http.StatusConflict, "ALREADY_QUEUED", err.Error(), nil)
			return
		}
		if errors.Is(err, matchmaking.ErrInvalidMode) {
			httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not join queue.", nil)
		return
	}
	h.hub.markQueueActive()
	c.JSON(http.StatusCreated, t)
}

func (h *Handler) CancelQueue(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil || h.hub.queue == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Matchmaking unavailable.", nil)
		return
	}
	_ = h.hub.queue.Cancel(c.Request.Context(), u.ID)
	c.JSON(http.StatusOK, gin.H{"cancelled": true})
}

func (h *Handler) CreateInvite(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil || h.hub.invites == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Invites unavailable.", nil)
		return
	}
	if !h.hub.allow(c.Request.Context(), "rl:inv:"+u.ID, limitInviteCreateMax, limitInviteWindow) {
		httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many invites created. Wait a bit.", nil)
		return
	}
	if u.SelectedHeroID == "" {
		httputil.WriteError(c, http.StatusBadRequest, "HERO_REQUIRED", "Select a hero first.", nil)
		return
	}
	var req struct {
		Mode string `json:"mode"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.Mode == "" {
		req.Mode = matchmaking.ModeQuiz1v1
	}
	if h.hub.queue != nil {
		_ = h.hub.queue.Cancel(c.Request.Context(), u.ID)
	}
	inv, err := h.hub.invites.Create(c.Request.Context(), u.ID, u.SelectedHeroID, req.Mode, h.hub.cfg.Clock.Now().UTC().Truncate(time.Millisecond))
	if err != nil {
		if errors.Is(err, matchmaking.ErrInvalidMode) {
			httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not create invite.", nil)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"code":      inv.Code,
		"path":      "/show/" + inv.Code,
		"mode":      inv.Mode,
		"status":    inv.Status,
		"expiresAt": inv.ExpiresAt,
	})
}

func (h *Handler) GetInvite(c *gin.Context) {
	if h.hub == nil || h.hub.invites == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Invites unavailable.", nil)
		return
	}
	inv, err := h.hub.invites.GetByCode(c.Request.Context(), c.Param("code"), h.hub.cfg.Clock.Now().UTC().Truncate(time.Millisecond))
	if err != nil {
		writeInviteError(c, err)
		return
	}
	hostCard, err := h.hub.meta.GetPlayerCard(c.Request.Context(), inv.HostUserID, inv.HostHeroID)
	if err != nil {
		httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Invite host not found.", nil)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":      inv.Code,
		"mode":      inv.Mode,
		"status":    inv.Status,
		"expiresAt": inv.ExpiresAt,
		"battleId":  inv.BattleID,
		"host":      publicCard(*hostCard),
	})
}

func (h *Handler) AcceptInvite(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil || h.hub.invites == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Invites unavailable.", nil)
		return
	}
	if u.SelectedHeroID == "" {
		httputil.WriteError(c, http.StatusBadRequest, "HERO_REQUIRED", "Select a hero before joining.", nil)
		return
	}
	now := h.hub.cfg.Clock.Now().UTC().Truncate(time.Millisecond)
	inv, err := h.hub.invites.Accept(c.Request.Context(), c.Param("code"), u.ID, now)
	if err != nil {
		writeInviteError(c, err)
		return
	}
	if h.hub.queue != nil {
		_ = h.hub.queue.Cancel(c.Request.Context(), u.ID)
		_ = h.hub.queue.Cancel(c.Request.Context(), inv.HostUserID)
	}

	b, hostCard, joinerCard, err := h.hub.createMatchBattle(c.Request.Context(), "private_1v1", inv.HostUserID, inv.HostHeroID, u.ID, u.SelectedHeroID)
	if err != nil {
		_ = h.hub.invites.RevertAccept(c.Request.Context(), inv.Code)
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not start battle from invite.", nil)
		return
	}
	_ = h.hub.invites.AttachBattle(c.Request.Context(), inv.Code, b.ID)
	h.hub.notifyMatchFound(b.ID, "private_1v1", false, b.IsRanked, hostCard, joinerCard, now)

	c.JSON(http.StatusCreated, gin.H{
		"battleId": b.ID,
		"isRanked": b.IsRanked,
		"opponent": publicCard(*hostCard),
	})
}

func (h *Handler) CancelInvite(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil || h.hub.invites == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Invites unavailable.", nil)
		return
	}
	if err := h.hub.invites.Cancel(c.Request.Context(), c.Param("code"), u.ID); err != nil {
		writeInviteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"cancelled": true})
}

func (h *Handler) StartBotBattle(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Battles unavailable.", nil)
		return
	}
	if !h.hub.allow(c.Request.Context(), "rl:bot:"+u.ID, h.hub.cfg.BotStartLimit, time.Minute) {
		httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many practice battle starts.", nil)
		return
	}
	if u.SelectedHeroID == "" {
		httputil.WriteError(c, http.StatusBadRequest, "HERO_REQUIRED", "Select a hero first.", nil)
		return
	}
	b, botCard, err := h.hub.CreateBotBattle(c.Request.Context(), u.ID)
	if err != nil {
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not start bot practice battle.", nil)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"battleId": b.ID,
		"isBot":    true,
		"isRanked": false,
		"opponent": publicCard(*botCard),
	})
}

func (h *Handler) GetBattleSnapshot(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Battles unavailable.", nil)
		return
	}
	snap, err := h.hub.buildSnapshot(c.Request.Context(), c.Param("id"), u.ID)
	if err != nil {
		writeBattleHTTPError(c, err)
		return
	}
	c.JSON(http.StatusOK, snap)
}

func (h *Handler) ClaimWin(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Battles unavailable.", nil)
		return
	}
	id := c.Param("id")
	res, err := h.hub.engine.ClaimWin(c.Request.Context(), id, u.ID)
	if err != nil {
		writeBattleHTTPError(c, err)
		return
	}
	if st, lErr := h.hub.engine.LoadStateForServer(c.Request.Context(), id); lErr == nil {
		h.hub.broadcastFinished(c.Request.Context(), st, res, h.hub.cfg.Clock.Now().UTC().Truncate(time.Millisecond))
	}
	h.hub.dropBattleTrack(id)
	c.JSON(http.StatusOK, gin.H{"claimed": true, "reason": res.FinishReason})
}

func (h *Handler) Rematch(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok || h.hub == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Battles unavailable.", nil)
		return
	}
	var req struct {
		Action string `json:"action"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.Action == "" {
		req.Action = "request"
	}
	rs, err := h.hub.engine.Rematch(c.Request.Context(), c.Param("id"), u.ID, req.Action)
	if err != nil {
		writeBattleHTTPError(c, err)
		return
	}
	h.hub.broadcastRematchState(rs)
	c.JSON(http.StatusOK, rs)
}

func writeInviteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, matchmaking.ErrInvalidCode):
		httputil.WriteError(c, http.StatusBadRequest, "INVALID_CODE", err.Error(), nil)
	case errors.Is(err, matchmaking.ErrInviteNotFound):
		httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, matchmaking.ErrInviteExpired):
		httputil.WriteError(c, http.StatusGone, "EXPIRED", err.Error(), nil)
	case errors.Is(err, matchmaking.ErrInviteUsed), errors.Is(err, matchmaking.ErrInviteCancelled), errors.Is(err, matchmaking.ErrSelfInvite):
		httputil.WriteError(c, http.StatusConflict, "CONFLICT", err.Error(), nil)
	case errors.Is(err, matchmaking.ErrNotInviteHost):
		httputil.WriteError(c, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	default:
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Invite error.", nil)
	}
}

func writeBattleHTTPError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, battle.ErrBattleNotFound):
		httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, battle.ErrNotPlayer):
		httputil.WriteError(c, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, battle.ErrGraceNotExpired), errors.Is(err, battle.ErrOpponentConnected), errors.Is(err, battle.ErrRematchDeclined), errors.Is(err, battle.ErrRematchNotAllowed), errors.Is(err, battle.ErrAlreadyFinished):
		httputil.WriteError(c, http.StatusConflict, "CONFLICT", err.Error(), nil)
	case errors.Is(err, battle.ErrWrongState):
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	default:
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Battle error.", nil)
	}
}