package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/httputil"
)

const ContextUserKey = "auth_user"

type Handler struct {
	svc          *Service
	cookieSecure bool
	limiter      RateLimiter
}

func NewHandler(svc *Service, cookieSecure bool) *Handler {
	return &Handler{svc: svc, cookieSecure: cookieSecure}
}

func (h *Handler) SetRateLimiter(l RateLimiter) { h.limiter = l }

func (h *Handler) Register(rg *gin.RouterGroup) {
	grp := rg.Group("/auth")
	grp.POST("/guest", h.CreateGuest)
	grp.POST("/google/login", RateLimitByIP(h.limiter, "glogin", 10, time.Minute), h.LoginGoogle)
	grp.POST("/google/register", h.RegisterGoogle)
	grp.POST("/google/link", h.RequireAuth(), RateLimitByIP(h.limiter, "glink", 10, time.Minute), h.LinkGoogle)
	grp.POST("/logout", h.Logout)
}

func (h *Handler) CreateGuest(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database is not available.", nil)
		return
	}
	var req struct {
		Handle string `json:"handle"`
		HeroID string `json:"heroId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	user, rawToken, err := h.svc.CreateGuest(c.Request.Context(), req.Handle, req.HeroID, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		writeAuthError(c, err)
		return
	}
	h.setSessionCookie(c, rawToken, int(SessionTTL.Seconds()))
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) LinkGoogle(c *gin.Context) {
	u, ok := UserFromContext(c)
	if !ok {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in required.", nil)
		return
	}
	var req struct {
		IDToken string `json:"idToken"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	updated, err := h.svc.LinkGoogle(c.Request.Context(), u.ID, req.IDToken)
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": updated})
}

func (h *Handler) RegisterGoogle(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database is not available.", nil)
		return
	}
	var req struct {
		IDToken string `json:"idToken"`
		Handle  string `json:"handle"`
		HeroID  string `json:"heroId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	user, rawToken, err := h.svc.RegisterGoogle(c.Request.Context(), req.IDToken, req.Handle, req.HeroID, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		writeAuthError(c, err)
		return
	}
	h.setSessionCookie(c, rawToken, int(SessionTTL.Seconds()))
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) LoginGoogle(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database is not available.", nil)
		return
	}
	var req struct {
		IDToken string `json:"idToken"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	user, rawToken, err := h.svc.LoginGoogle(c.Request.Context(), req.IDToken, c.Request.UserAgent())
	if err != nil {
		writeAuthError(c, err)
		return
	}
	h.setSessionCookie(c, rawToken, int(SessionTTL.Seconds()))
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) Logout(c *gin.Context) {
	if h.svc != nil {
		if raw, err := c.Cookie(SessionCookieName); err == nil {
			_ = h.svc.Logout(c.Request.Context(), raw)
		}
	}
	h.setSessionCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// RequireAuth verifies the HttpOnly tfi_session cookie and injects the user.
func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if h.svc == nil {
			httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database is not available.", nil)
			c.Abort()
			return
		}
		raw, err := c.Cookie(SessionCookieName)
		if err != nil || raw == "" {
			httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
			c.Abort()
			return
		}
		u, err := h.svc.Authenticate(c.Request.Context(), raw)
		if err != nil {
			writeAuthError(c, err)
			c.Abort()
			return
		}
		c.Set(ContextUserKey, u)
		c.Next()
	}
}

// RequireSavedAccount enforces that guests cannot publish to Everyone or access saved-only endpoints.
func RequireSavedAccount() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UserFromContext(c)
		if !ok {
			httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
			c.Abort()
			return
		}
		if u.AccountType != AccountTypeSaved {
			httputil.WriteError(c, http.StatusForbidden, "SAVED_ACCOUNT_REQUIRED", "Link your Google account to save progress and publish to Everyone.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

func UserFromContext(c *gin.Context) (*User, bool) {
	val, exists := c.Get(ContextUserKey)
	if !exists {
		return nil, false
	}
	u, ok := val.(*User)
	return u, ok
}

func (h *Handler) setSessionCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName, value, maxAge, "/", "", h.cookieSecure, true)
}

func writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidHandle):
		httputil.WriteError(c, http.StatusBadRequest, "INVALID_HANDLE", err.Error(), nil)
	case errors.Is(err, ErrHandleBlocked):
		httputil.WriteError(c, http.StatusUnprocessableEntity, "SAFETY_BLOCKED", err.Error(), nil)
	case errors.Is(err, ErrHandleTaken):
		httputil.WriteError(c, http.StatusConflict, "HANDLE_TAKEN", err.Error(), nil)
	case errors.Is(err, ErrInvalidHero):
		httputil.WriteError(c, http.StatusBadRequest, "INVALID_HERO", err.Error(), nil)
	case errors.Is(err, ErrRateLimited):
		httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", err.Error(), nil)
	case errors.Is(err, ErrUnauthorized), errors.Is(err, ErrGoogleTokenInvalid):
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", err.Error(), nil)
	case errors.Is(err, ErrUserSuspended):
		httputil.WriteError(c, http.StatusForbidden, "USER_SUSPENDED", err.Error(), nil)
	case errors.Is(err, ErrGoogleAlreadyLinked):
		httputil.WriteError(c, http.StatusConflict, "GOOGLE_ALREADY_LINKED", err.Error(), nil)
	case errors.Is(err, ErrAlreadySaved):
		httputil.WriteError(c, http.StatusConflict, "ALREADY_SAVED", err.Error(), nil)
	case errors.Is(err, ErrAccountNotFound):
		httputil.WriteError(c, http.StatusNotFound, "ACCOUNT_NOT_FOUND", err.Error(), nil)
	case errors.Is(err, ErrGoogleNotConfigured):
		httputil.WriteError(c, http.StatusServiceUnavailable, "GOOGLE_AUTH_NOT_CONFIGURED", err.Error(), nil)
	default:
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Authentication error.", nil)
	}
}