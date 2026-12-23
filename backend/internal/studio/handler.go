package studio

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/httputil"
)

type Handler struct {
	svc     *Service
	authSvc *auth.Service
	limiter auth.RateLimiter
}

func NewHandler(svc *Service, authSvc *auth.Service) *Handler {
	return &Handler{svc: svc, authSvc: authSvc}
}

func (h *Handler) SetRateLimiter(l auth.RateLimiter) { h.limiter = l }

func (h *Handler) Register(api *gin.RouterGroup, requireAuth gin.HandlerFunc) {
	st := api.Group("/studio")
	st.GET("/home", h.Home)
	st.GET("/creations", h.ListCreations)
	st.GET("/creations/:id", h.GetCreation)
	st.GET("/dialogue-factory/:id/pair", h.GetDialoguePair)
	st.GET("/drafts/:id", h.GetDraftRoom)
	st.GET("/drafts/invite/:code", h.GetDraftByCode)

	stAuth := st.Group("", requireAuth)
	stAuth.POST("/fan-court", h.CreateFanCourt)
	stAuth.POST("/fan-court/:id/side-b", h.SubmitFanCourtSideB)
	stAuth.POST("/multiverse", h.CreateMultiverse)
	stAuth.POST("/dialogue-factory/situations", h.CreateDialogueSituation)
	stAuth.POST("/dialogue-factory/:id/entries", h.SubmitDialogueEntry)
	stAuth.POST("/flop-doctor", h.CreateFlopDoctor)
	stAuth.POST("/flop-doctor/:id/fixes", h.SubmitFlopFix)
	stAuth.POST("/dream-cast", h.CreateDreamCast)
	stAuth.GET("/release-clash/candidates", h.ListClashCandidates)
	stAuth.POST("/release-clash", h.CreateReleaseClash)
	stAuth.POST("/release-clash/:id/respond", h.RespondReleaseClash)
	stAuth.GET("/drafts", h.ListMyDrafts)
	stAuth.POST("/drafts", h.CreateDraftRoom)
	stAuth.POST("/drafts/join/:code", h.JoinDraftByCode)
	stAuth.POST("/drafts/:id/join", h.JoinDraftRoom)
	stAuth.POST("/drafts/:id/pick", h.PickDraft)
	stAuth.POST("/creations/:id/votes", auth.RateLimitByUser(h.limiter, "vote", 30, time.Minute), h.CastVote)
	stAuth.POST("/creations/:id/comments", auth.RateLimitByUser(h.limiter, "comment", 20, time.Minute), h.AddComment)

	api.POST("/reports", requireAuth, auth.RateLimitByUser(h.limiter, "report", 10, 10*time.Minute), h.Report)

	fr := api.Group("/friends")
	fr.GET("/invites/:code", h.GetFriendInvite)
	frAuth := fr.Group("", requireAuth)
	frAuth.GET("", h.ListFriends)
	frAuth.POST("/requests", h.SendFriendRequest)
	frAuth.POST("/requests/:userId/respond", h.RespondFriendRequest)
	frAuth.POST("/invites", h.CreateFriendInvite)
	frAuth.POST("/invites/:code/accept", h.AcceptFriendInvite)

	adm := api.Group("/admin/moderation", requireAuth)
	adm.GET("/queue", h.ModerationQueue)
	adm.POST("/:id/decision", h.ModerationDecision)
	adm.POST("/targets/:targetType/:id/decision", h.ModerationDecisionTyped)
}

func (h *Handler) optionalUser(c *gin.Context) *auth.User {
	if h.authSvc == nil {
		return nil
	}
	raw, err := c.Cookie(auth.SessionCookieName)
	if err != nil || raw == "" {
		return nil
	}
	u, err := h.authSvc.Authenticate(c.Request.Context(), raw)
	if err != nil {
		return nil
	}
	return u
}

func (h *Handler) Home(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database unavailable.", nil)
		return
	}
	res, err := h.svc.GetStudioHome(c.Request.Context(), h.optionalUser(c))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) ListCreations(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database unavailable.", nil)
		return
	}
	items, err := h.svc.ListCreations(c.Request.Context(), h.optionalUser(c), c.Query("type"), c.Query("scope"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) GetCreation(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database unavailable.", nil)
		return
	}
	item, err := h.svc.GetCreation(c.Request.Context(), c.Param("id"), h.optionalUser(c), false)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) GetDialoguePair(c *gin.Context) {
	if h.svc == nil {
		httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database unavailable.", nil)
		return
	}
	u := h.optionalUser(c)
	cv, err := h.svc.GetCreation(c.Request.Context(), c.Param("id"), u, false)
	if err != nil {
		writeErr(c, err)
		return
	}
	if cv.Dialogue == nil || cv.Dialogue.Pair == nil {
		httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", "No pair ready yet.", nil)
		return
	}
	c.JSON(http.StatusOK, cv.Dialogue.Pair)
}

func (h *Handler) CreateFanCourt(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req CreateFanCourtInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.CreateFanCourt(c.Request.Context(), u, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) SubmitFanCourtSideB(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		SideBArgument string `json:"sideBArgument"`
		InviteCode    string `json:"inviteCode"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.SubmitFanCourtSideB(c.Request.Context(), u, c.Param("id"), req.SideBArgument, req.InviteCode)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) CreateMultiverse(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req CreateMultiverseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.CreateMultiverse(c.Request.Context(), u, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) CreateDialogueSituation(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		PromptText string `json:"promptText"`
		Visibility string `json:"visibility"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.CreateDialogueSituation(c.Request.Context(), u, req.PromptText, req.Visibility)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) SubmitDialogueEntry(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		PunchText string `json:"punchText"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.SubmitDialogueEntry(c.Request.Context(), u, c.Param("id"), req.PunchText)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) CreateFlopDoctor(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		FilmTitle   string `json:"filmTitle"`
		ProblemText string `json:"problemText"`
		Visibility  string `json:"visibility"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.CreateFlopDoctor(c.Request.Context(), u, req.FilmTitle, req.ProblemText, req.Visibility)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) SubmitFlopFix(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		Part    string `json:"part"`
		FixText string `json:"fixText"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.SubmitFlopFix(c.Request.Context(), u, c.Param("id"), req.Part, req.FixText)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) CastVote(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req VoteInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.CastVote(c.Request.Context(), u, c.Param("id"), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) AddComment(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		ChipKey string `json:"chipKey"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.AddComment(c.Request.Context(), u, c.Param("id"), req.ChipKey)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) Report(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req ReportInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.SubmitReport(c.Request.Context(), u, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) ListFriends(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	items, err := h.svc.ListFriends(c.Request.Context(), u.ID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"friends": items})
}

func (h *Handler) SendFriendRequest(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		Handle string `json:"handle"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if err := h.svc.SendFriendRequest(c.Request.Context(), u.ID, req.Handle); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

func (h *Handler) RespondFriendRequest(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if err := h.svc.RespondFriendRequest(c.Request.Context(), u.ID, c.Param("userId"), req.Action); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) CreateFriendInvite(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	res, err := h.svc.CreateFriendInvite(c.Request.Context(), u.ID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) GetFriendInvite(c *gin.Context) {
	res, err := h.svc.GetFriendInvite(c.Request.Context(), c.Param("code"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) AcceptFriendInvite(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	res, err := h.svc.AcceptFriendInvite(c.Request.Context(), c.Param("code"), u.ID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) ModerationQueue(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	items, err := h.svc.GetModerationQueue(c.Request.Context(), u)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) ModerationDecision(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		TargetType string `json:"targetType"`
		Decision   string `json:"decision"`
		Reason     string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	st, err := h.svc.DecideModeration(c.Request.Context(), u, req.TargetType, c.Param("id"), req.Decision, req.Reason)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": st})
}

func (h *Handler) ModerationDecisionTyped(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	st, err := h.svc.DecideModeration(c.Request.Context(), u, c.Param("targetType"), c.Param("id"), req.Decision, req.Reason)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": st})
}

func writeErr(c *gin.Context, err error) {
	var se *SafetyError
	var ve *ValidationError
	switch {
	case errors.As(err, &se):
		httputil.WriteError(c, http.StatusUnprocessableEntity, "SAFETY_BLOCKED", se.Error(), map[string]any{"field": se.Field, "category": se.Category})
	case errors.As(err, &ve):
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", ve.Message, map[string]any{"field": ve.Field})
	case errors.Is(err, ErrSavedAccountOnly):
		httputil.WriteError(c, http.StatusForbidden, "SAVED_ACCOUNT_REQUIRED", err.Error(), nil)
	case errors.Is(err, ErrAdminRequired), errors.Is(err, ErrFriendsOnly), errors.Is(err, ErrForbidden):
		httputil.WriteError(c, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, ErrInviteExpired), errors.Is(err, ErrVotingClosed):
		httputil.WriteError(c, http.StatusGone, "EXPIRED", err.Error(), nil)
	case errors.Is(err, ErrOverBudget):
		httputil.WriteError(c, http.StatusBadRequest, "OVER_BUDGET", err.Error(), nil)
	case errors.Is(err, ErrDuplicateTalentName):
		httputil.WriteError(c, http.StatusBadRequest, "DUPLICATE_TALENT", err.Error(), nil)
	case errors.Is(err, ErrNotYourTurn):
		httputil.WriteError(c, http.StatusConflict, "NOT_YOUR_TURN", err.Error(), nil)
	case errors.Is(err, ErrCardTaken):
		httputil.WriteError(c, http.StatusConflict, "CARD_TAKEN", err.Error(), nil)
	case errors.Is(err, ErrTurnExpired):
		httputil.WriteError(c, http.StatusConflict, "TURN_EXPIRED", err.Error(), nil)
	case errors.Is(err, ErrConsentRequired):
		httputil.WriteError(c, http.StatusConflict, "CONSENT_REQUIRED", err.Error(), nil)
	case errors.Is(err, ErrWindowNotOpen):
		httputil.WriteError(c, http.StatusConflict, "WINDOW_NOT_OPEN", err.Error(), nil)
	case errors.Is(err, ErrSelfVote), errors.Is(err, ErrAlreadyVoted), errors.Is(err, ErrAlreadyReported),
		errors.Is(err, ErrDuplicateEntry), errors.Is(err, ErrInvalidState), errors.Is(err, ErrInviteUsed),
		errors.Is(err, ErrNotPublished), errors.Is(err, ErrSelfAction):
		httputil.WriteError(c, http.StatusConflict, "CONFLICT", err.Error(), nil)
	default:
		httputil.WriteError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Studio request failed.", nil)
	}
}

func (h *Handler) CreateDreamCast(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req CreateDreamCastInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.CreateDreamCast(c.Request.Context(), u, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) ListClashCandidates(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	items, err := h.svc.ListClashCandidates(c.Request.Context(), u)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) CreateReleaseClash(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req CreateReleaseClashInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.CreateReleaseClash(c.Request.Context(), u, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) RespondReleaseClash(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.RespondReleaseClash(c.Request.Context(), u, c.Param("id"), req.Action)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) ListMyDrafts(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	items, err := h.svc.ListMyDrafts(c.Request.Context(), u)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) CreateDraftRoom(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		FilmATitle string `json:"filmATitle"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.CreateDraftRoom(c.Request.Context(), u, req.FilmATitle)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) GetDraftRoom(c *gin.Context) {
	res, err := h.svc.GetDraftRoom(c.Request.Context(), c.Param("id"), h.optionalUser(c))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) GetDraftByCode(c *gin.Context) {
	res, err := h.svc.GetDraftRoomByCode(c.Request.Context(), c.Param("code"), h.optionalUser(c))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) JoinDraftByCode(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		FilmBTitle string `json:"filmBTitle"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.JoinDraftRoomByCode(c.Request.Context(), u, c.Param("code"), req.FilmBTitle)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) JoinDraftRoom(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		FilmBTitle string `json:"filmBTitle"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	res, err := h.svc.JoinDraftRoom(c.Request.Context(), u, c.Param("id"), req.FilmBTitle)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) PickDraft(c *gin.Context) {
	u, _ := auth.UserFromContext(c)
	var req struct {
		TurnIndex int    `json:"turnIndex"`
		TalentID  string `json:"talentId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON payload.", nil)
		return
	}
	if _, err := h.svc.SubmitDraftPick(c.Request.Context(), c.Param("id"), u.ID, req.TurnIndex, req.TalentID); err != nil {
		writeErr(c, err)
		return
	}
	res, err := h.svc.GetDraftRoom(c.Request.Context(), c.Param("id"), u)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}