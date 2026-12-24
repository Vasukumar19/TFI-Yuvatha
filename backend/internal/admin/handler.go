package admin

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/httputil"
)

type Handler struct {
	svc     *Service
	limiter auth.RateLimiter
	authSvc *auth.Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) SetRateLimiter(l auth.RateLimiter) {
	h.limiter = l
}

func (h *Handler) SetAuthService(a *auth.Service) {
	h.authSvc = a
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

// RequireAdmin enforces role == 'admin' strictly from the DB-authenticated user.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := auth.UserFromContext(c)
		if !ok {
			httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
			c.Abort()
			return
		}
		if u.Role != "admin" {
			httputil.WriteError(c, http.StatusForbidden, "FORBIDDEN", "Admin role required.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (h *Handler) Register(api *gin.RouterGroup, requireAuth gin.HandlerFunc) {
	// Public read endpoints (active talent only; live dialogue text).
	api.GET("/talent", h.PublicListTalent)
	api.GET("/dialogues", h.PublicDialogues)
	api.GET("/question-categories", h.PublicListQuestionCategories)

	adm := api.Group("/admin", requireAuth, RequireAdmin())
	adm.GET("/audit", h.ListAudit)

	adm.GET("/talent", h.AdminListTalent)
	adm.POST("/talent", h.CreateTalent)
	adm.PATCH("/talent/:id", h.UpdateTalent)
	adm.POST("/talent/:id/active", h.SetTalentActive)
	adm.POST("/talent/import", h.ImportTalentCSV)

	adm.GET("/heroes", h.ListHeroes)
	adm.POST("/heroes", h.CreateHero)
	adm.PATCH("/heroes/:id", h.UpdateHero)

	adm.GET("/questions", h.ListQuestions)
	adm.POST("/questions", h.CreateQuestion)
	adm.PATCH("/questions/:id", h.UpdateQuestion)
	adm.POST("/questions/:id/status", h.SetQuestionStatus)
	adm.POST("/questions/import", h.ImportQuestionsCSV)

	adm.GET("/studio/creations", h.ListStudioCreations)
	adm.PATCH("/studio/creations/:id", h.UpdateStudioCreation)
	adm.POST("/studio/creations/:id/status", h.SetStudioCreationStatus)
	adm.POST("/studio/comments/:id/hide", h.SetCommentHidden)

	adm.GET("/users", h.ListUsers)
	adm.POST("/users/:id/status", h.SetUserStatus)
	adm.POST("/users/:id/ledger-adjustment", h.AddLedgerAdjustment)

	adm.GET("/dialogues", h.AdminListDialogues)
	adm.PATCH("/dialogues/:key", h.UpdateDialogue)

	// User feedback (guests + saved accounts, 5/hour per user).
	api.POST("/feedback", requireAuth, h.SubmitFeedback)
	adm.GET("/feedback", h.ListFeedback)
	adm.PATCH("/feedback/:id", h.UpdateFeedback)

	// Movie Buzz: fan-submitted upcoming movies + interested/not-interested ranking.
	api.GET("/buzz", h.PublicListMovieBuzz)
	api.GET("/buzz/:id", h.PublicGetMovieBuzz)
	api.POST("/buzz", requireAuth, auth.RequireSavedAccount(), h.SubmitMovieBuzz)
	api.POST("/buzz/:id/vote", requireAuth, h.VoteMovieBuzz)
	adm.GET("/buzz", h.AdminListMovieBuzz)
	adm.PATCH("/buzz/:id", h.AdminUpdateMovieBuzzStatus)
}

func (h *Handler) PublicListTalent(c *gin.Context) {
	tier, _ := strconv.Atoi(c.Query("tier"))
	budget, _ := strconv.Atoi(c.Query("budget"))
	items, err := h.svc.ListTalent(c.Request.Context(), c.Query("role"), tier, c.Query("search"), c.Query("sort"), budget, true)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

func (h *Handler) PublicListQuestionCategories(c *gin.Context) {
	items, err := h.svc.ListQuestionCategories(c.Request.Context(), true)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) PublicDialogues(c *gin.Context) {
	items, err := h.svc.ListDialogues(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	m := make(map[string]gin.H, len(items))
	for _, it := range items {
		m[it.Key] = gin.H{"text": it.Text, "movie": it.Movie}
	}
	c.JSON(http.StatusOK, gin.H{"dialogues": m})
}

func (h *Handler) ListAudit(c *gin.Context) {
	lim, _ := strconv.Atoi(c.Query("limit"))
	items, err := h.svc.ListAudit(c.Request.Context(), c.Query("entityType"), lim)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) AdminListTalent(c *gin.Context) {
	tier, _ := strconv.Atoi(c.Query("tier"))
	items, err := h.svc.ListTalent(c.Request.Context(), c.Query("role"), tier, c.Query("search"), c.Query("sort"), 0, false)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

func (h *Handler) CreateTalent(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req TalentUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.CreateTalent(c.Request.Context(), adm, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateTalent(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req TalentUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.UpdateTalent(c.Request.Context(), adm, c.Param("id"), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) SetTalentActive(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Active bool   `json:"active"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.SetTalentActive(c.Request.Context(), adm, c.Param("id"), req.Active, req.Reason)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) ImportTalentCSV(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		CSV       string `json:"csv"`
		Overwrite bool   `json:"overwrite"`
		Confirmed bool   `json:"confirmed"`
		Reason    string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	rep, err := h.svc.ImportTalentCSV(c.Request.Context(), adm, req.CSV, req.Overwrite, req.Confirmed, req.Reason)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, rep)
}

func (h *Handler) ListHeroes(c *gin.Context) {
	items, err := h.svc.ListHeroes(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) CreateHero(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req HeroUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.CreateHero(c.Request.Context(), adm, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateHero(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req HeroUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.UpdateHero(c.Request.Context(), adm, c.Param("id"), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) ListQuestions(c *gin.Context) {
	items, err := h.svc.ListQuestions(c.Request.Context(), c.Query("search"), c.Query("category"), c.Query("status"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) CreateQuestion(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req QuestionUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.CreateQuestion(c.Request.Context(), adm, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateQuestion(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req QuestionUpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.UpdateQuestion(c.Request.Context(), adm, c.Param("id"), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) SetQuestionStatus(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.SetQuestionStatus(c.Request.Context(), adm, c.Param("id"), req.Status, req.Reason)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) ImportQuestionsCSV(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		CSV       string `json:"csv"`
		Overwrite bool   `json:"overwrite"`
		Confirmed bool   `json:"confirmed"`
		Reason    string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	rep, err := h.svc.ImportQuestionsCSV(c.Request.Context(), adm, req.CSV, req.Overwrite, req.Confirmed, req.Reason)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, rep)
}

func (h *Handler) ListStudioCreations(c *gin.Context) {
	items, err := h.svc.ListStudioCreations(c.Request.Context(), c.Query("type"), c.Query("status"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) UpdateStudioCreation(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req StudioEditInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if err := h.svc.UpdateStudioCreation(c.Request.Context(), adm, c.Param("id"), req); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) SetStudioCreationStatus(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if err := h.svc.SetStudioCreationStatus(c.Request.Context(), adm, c.Param("id"), req.Status, req.Reason); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) SetCommentHidden(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Hidden bool   `json:"hidden"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if err := h.svc.SetCommentHidden(c.Request.Context(), adm, c.Param("id"), req.Hidden, req.Reason); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) ListUsers(c *gin.Context) {
	items, err := h.svc.ListUsers(c.Request.Context(), c.Query("search"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) SetUserStatus(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if err := h.svc.SetUserStatus(c.Request.Context(), adm, c.Param("id"), req.Status, req.Reason); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AddLedgerAdjustment(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Points int    `json:"points"`
		Target string `json:"target"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if err := h.svc.AddLedgerAdjustment(c.Request.Context(), adm, c.Param("id"), req.Points, req.Target, req.Reason); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

func (h *Handler) AdminListDialogues(c *gin.Context) {
	items, err := h.svc.ListDialogues(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) UpdateDialogue(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Text   string  `json:"text"`
		Movie  *string `json:"movie"`
		Reason string  `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.UpdateDialogue(c.Request.Context(), adm, c.Param("key"), req.Text, req.Movie, req.Reason)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) SubmitFeedback(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
		return
	}
	if h.limiter != nil {
		allowed, err := h.limiter.Allow(c.Request.Context(), "rl:fb:"+u.ID, 5, time.Hour)
		if err != nil {
			httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not check rate limit.", nil)
			return
		}
		if !allowed {
			httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many notes sent. Try again in an hour.", nil)
			return
		}
	}
	var req struct {
		Category string `json:"category"`
		Message  string `json:"message"`
		PagePath string `json:"pagePath"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.SubmitFeedback(c.Request.Context(), u, req.Category, req.Message, req.PagePath)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) ListFeedback(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	items, err := h.svc.ListFeedback(c.Request.Context(), c.Query("status"), limit)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) UpdateFeedback(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Status    string  `json:"status"`
		AdminNote *string `json:"adminNote"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.UpdateFeedback(c.Request.Context(), adm, c.Param("id"), req.Status, req.AdminNote)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) PublicListMovieBuzz(c *gin.Context) {
	items, err := h.svc.ListMovieBuzz(c.Request.Context(), h.optionalUserID(c), c.Query("sort"), false)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) PublicGetMovieBuzz(c *gin.Context) {
	item, err := h.svc.GetMovieBuzz(c.Request.Context(), h.optionalUserID(c), c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) SubmitMovieBuzz(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
		return
	}
	if h.limiter != nil && u.Role != "admin" {
		allowed, err := h.limiter.Allow(c.Request.Context(), "rl:buzz:"+u.ID, 5, time.Hour)
		if err != nil {
			httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Rate limit check failed.", nil)
			return
		}
		if !allowed {
			httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many movie submissions. Try again later.", nil)
			return
		}
	}
	var req struct {
		Title        string `json:"title"`
		ReleaseLabel string `json:"releaseLabel"`
		LeadTag      string `json:"leadTag"`
		Pitch        string `json:"pitch"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.SubmitMovieBuzz(c.Request.Context(), u, SubmitBuzzInput{
		Title: req.Title, ReleaseLabel: req.ReleaseLabel, LeadTag: req.LeadTag, Pitch: req.Pitch,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) VoteMovieBuzz(c *gin.Context) {
	u, ok := auth.UserFromContext(c)
	if !ok {
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Session required.", nil)
		return
	}
	if h.limiter != nil {
		allowed, err := h.limiter.Allow(c.Request.Context(), "rl:bvote:"+u.ID, 30, time.Minute)
		if err != nil {
			httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Rate limit check failed.", nil)
			return
		}
		if !allowed {
			httputil.WriteError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Slow down! Too many votes.", nil)
			return
		}
	}
	var req struct {
		Vote string `json:"vote"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.VoteMovieBuzz(c.Request.Context(), u, c.Param("id"), req.Vote)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) AdminListMovieBuzz(c *gin.Context) {
	items, err := h.svc.ListMovieBuzz(c.Request.Context(), "", "newest", true)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) AdminUpdateMovieBuzzStatus(c *gin.Context) {
	adm, _ := auth.UserFromContext(c)
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	item, err := h.svc.AdminUpdateMovieBuzzStatus(c.Request.Context(), adm, c.Param("id"), req.Status, req.Reason)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func writeErr(c *gin.Context, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", ve.Message, nil)
	case errors.Is(err, ErrSafetyBlocked):
		httputil.WriteError(c, http.StatusUnprocessableEntity, "SAFETY_BLOCKED", err.Error(), nil)
	case errors.Is(err, ErrAdminOnly):
		httputil.WriteError(c, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, ErrConflict), errors.Is(err, ErrConfirmRequired), errors.Is(err, ErrSelfSuspend):
		httputil.WriteError(c, http.StatusConflict, "CONFLICT", err.Error(), nil)
	default:
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Admin request failed.", nil)
	}
}