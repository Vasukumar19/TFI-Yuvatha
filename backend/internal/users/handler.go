package users

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/httputil"
	"tfi-yuvatha/backend/internal/moderation"
)

type Handler struct {
	repo   Repository
	filter *moderation.Filter
	now    func() time.Time
}

func NewHandler(repo Repository, filter *moderation.Filter) *Handler {
	return &Handler{
		repo:   repo,
		filter: filter,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

func (h *Handler) Register(rg *gin.RouterGroup, requireAuth gin.HandlerFunc) {
	me := rg.Group("/me", requireAuth)
	me.GET("", h.GetMe)
	me.PATCH("", h.UpdateMe)
	me.PUT("/hero", h.ChangeHero)
	me.DELETE("", h.DeleteMe)
}

func (h *Handler) GetMe(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
		return
	}
	profile, err := h.repo.GetProfile(c.Request.Context(), u.ID, h.now())
	if err != nil {
		writeUsersError(c, err, nil)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
		return
	}
	var req struct {
		Handle    *string `json:"handle"`
		AvatarKey *string `json:"avatarKey"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if req.Handle == nil && req.AvatarKey == nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Nothing to update.", nil)
		return
	}

	var cleanHandle *string
	if req.Handle != nil {
		validated, err := auth.ValidateHandle(*req.Handle, h.filter)
		if err != nil {
			if errors.Is(err, auth.ErrHandleBlocked) {
				httputil.WriteError(c, http.StatusUnprocessableEntity, "SAFETY_BLOCKED", err.Error(), nil)
				return
			}
			httputil.WriteError(c, http.StatusBadRequest, "INVALID_HANDLE", err.Error(), nil)
			return
		}
		cleanHandle = &validated
	}
	var cleanAvatar *string
	if req.AvatarKey != nil {
		k := strings.TrimSpace(*req.AvatarKey)
		if !IsValidAvatarKey(k) {
			httputil.WriteError(c, http.StatusBadRequest, "INVALID_AVATAR", ErrInvalidAvatar.Error(), nil)
			return
		}
		cleanAvatar = &k
	}

	if err := h.repo.UpdateProfile(c.Request.Context(), u.ID, cleanHandle, cleanAvatar); err != nil {
		writeUsersError(c, err, nil)
		return
	}
	profile, err := h.repo.GetProfile(c.Request.Context(), u.ID, h.now())
	if err != nil {
		writeUsersError(c, err, nil)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) ChangeHero(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
		return
	}
	var req struct {
		HeroID string `json:"heroId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.HeroID) == "" {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "heroId is required.", nil)
		return
	}
	nextAvail, err := h.repo.ChangeHero(c.Request.Context(), u.ID, strings.TrimSpace(req.HeroID), h.now())
	if err != nil {
		writeUsersError(c, err, nextAvail)
		return
	}
	profile, err := h.repo.GetProfile(c.Request.Context(), u.ID, h.now())
	if err != nil {
		writeUsersError(c, err, nil)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func writeUsersError(c *gin.Context, err error, availableAt *time.Time) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, ErrInvalidHero):
		httputil.WriteError(c, http.StatusBadRequest, "INVALID_HERO", err.Error(), nil)
	case errors.Is(err, ErrHandleTaken):
		httputil.WriteError(c, http.StatusConflict, "HANDLE_TAKEN", err.Error(), nil)
	case errors.Is(err, ErrHeroCooldown):
		details := gin.H{}
		if availableAt != nil {
			details["availableAt"] = availableAt.UTC().Format(time.RFC3339)
		}
		httputil.WriteError(c, http.StatusConflict, "HERO_CHANGE_COOLDOWN", err.Error(), details)
	default:
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "User service error.", nil)
	}
}
func (h *Handler) DeleteMe(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
		return
	}
	var req struct {
		ConfirmHandle string `json:"confirmHandle"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Provide confirmHandle matching your nickname.", nil)
		return
	}
	if !strings.EqualFold(strings.TrimSpace(req.ConfirmHandle), u.Handle) {
		httputil.WriteError(c, http.StatusBadRequest, "CONFIRM_MISMATCH", "Confirmation handle does not match your nickname.", nil)
		return
	}
	if err := h.repo.DeleteAccount(c.Request.Context(), u.ID); err != nil {
		writeUsersError(c, err, nil)
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(auth.SessionCookieName, "", -1, "/", "", c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https"), true)
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}