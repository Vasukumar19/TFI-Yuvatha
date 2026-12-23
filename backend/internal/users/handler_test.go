package users

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/moderation"
)

type fakeUserRepo struct {
	user      *Profile
	heroID    string
	changedAt *time.Time
	handles   map[string]bool
}

func (f *fakeUserRepo) GetProfile(_ context.Context, _ string, now time.Time) (*Profile, error) {
	cp := *f.user
	cp.Level = ComputeLevel(cp.XP)
	cp.LoyaltyTier = ComputeLoyaltyTier(cp.Stats.Points)
	cp.CountsForPublicRankings = cp.AccountType == auth.AccountTypeSaved
	cp.CanPublishPublic = cp.AccountType == auth.AccountTypeSaved
	cp.HeroChangedAt = f.changedAt
	cp.CanChangeHero, cp.HeroChangeAvailableAt = CanChangeHero(f.changedAt, now)
	cp.SelectedHero = &HeroSummary{ID: f.heroID, Name: f.heroID}
	return &cp, nil
}

func (f *fakeUserRepo) UpdateProfile(_ context.Context, _ string, handle *string, avatarKey *string) error {
	if handle != nil {
		if f.handles[*handle] {
			return ErrHandleTaken
		}
		f.user.Handle = *handle
	}
	if avatarKey != nil {
		f.user.AvatarKey = *avatarKey
	}
	return nil
}

func (f *fakeUserRepo) ChangeHero(_ context.Context, _, heroID string, now time.Time) (*time.Time, error) {
	if heroID != "hero-prabhas" && heroID != "hero-ntr" {
		return nil, ErrInvalidHero
	}
	if f.heroID == heroID {
		return nil, nil
	}
	ok, next := CanChangeHero(f.changedAt, now)
	if !ok {
		return next, ErrHeroCooldown
	}
	f.heroID = heroID
	t := now
	f.changedAt = &t
	return nil, nil
}

func (f *fakeUserRepo) DeleteAccount(_ context.Context, _ string) error {
	f.user.Handle = "deleted_u1"
	f.user.AccountType = auth.AccountTypeGuest
	return nil
}

func TestRulesAndEndpoints(t *testing.T) {
	if ComputeLevel(0) != 1 || ComputeLevel(99) != 1 || ComputeLevel(100) != 2 || ComputeLevel(1399) != 14 {
		t.Fatal("level formula mismatch")
	}
	if ComputeLoyaltyTier(0) != "FAN" || ComputeLoyaltyTier(9999) != "FAN" || ComputeLoyaltyTier(10000) != "DIE-HARD" || ComputeLoyaltyTier(25000) != "KATTAPPA" {
		t.Fatal("loyalty tier mismatch")
	}

	gin.SetMode(gin.TestMode)
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	now := base
	repo := &fakeUserRepo{
		user: &Profile{
			ID: "u1", Handle: "GuestFan", AvatarKey: "popcorn_watcher", AccountType: auth.AccountTypeGuest,
			XP: 250, Stats: Stats{Points: 12000}, Badges: []Badge{}, RecentBattles: []HistoryStub{},
		},
		heroID:    "hero-prabhas",
		changedAt: &base,
		handles:   map[string]bool{"TakenName": true},
	}

	h := NewHandler(repo, moderation.DefaultFilter())
	h.now = func() time.Time { return now }

	r := gin.New()
	injectUser := func(c *gin.Context) {
		c.Set(auth.ContextUserKey, &auth.User{ID: "u1", AccountType: auth.AccountTypeGuest})
		c.Next()
	}
	h.Register(r.Group("/api/v1"), injectUser)

	doJSON := func(method, path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// GET /me verifies guest flags, level=3, loyalty=DIE-HARD, cooldown locked
	w := doJSON(http.MethodGet, "/api/v1/me", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var p Profile
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	if p.Level != 3 || p.LoyaltyTier != "DIE-HARD" || p.CountsForPublicRankings || p.CanPublishPublic || p.CanChangeHero {
		t.Fatalf("unexpected profile state: %+v", p)
	}

	// Same hero PUT is idempotent no-op even during cooldown
	if w := doJSON(http.MethodPut, "/api/v1/me/hero", gin.H{"heroId": "hero-prabhas"}); w.Code != http.StatusOK {
		t.Fatalf("same-hero PUT should return 200, got %d", w.Code)
	}

	// Switching hero at +6 days must fail with 409 HERO_CHANGE_COOLDOWN
	now = base.Add(6 * 24 * time.Hour)
	if w := doJSON(http.MethodPut, "/api/v1/me/hero", gin.H{"heroId": "hero-ntr"}); w.Code != http.StatusConflict {
		t.Fatalf("expected 409 inside 7-day cooldown, got %d: %s", w.Code, w.Body.String())
	}

	// Switching hero at +7 days succeeds
	now = base.Add(7 * 24 * time.Hour)
	if w := doJSON(http.MethodPut, "/api/v1/me/hero", gin.H{"heroId": "hero-ntr"}); w.Code != http.StatusOK {
		t.Fatalf("expected 200 at +7 days, got %d: %s", w.Code, w.Body.String())
	}

	// PATCH /me rejects abusive handle, duplicate handle, invalid avatar
	if w := doJSON(http.MethodPatch, "/api/v1/me", gin.H{"handle": "family_fight"}); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", w.Code)
	}
	if w := doJSON(http.MethodPatch, "/api/v1/me", gin.H{"handle": "TakenName"}); w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w.Code)
	}
	if w := doJSON(http.MethodPatch, "/api/v1/me", gin.H{"avatarKey": "hacker"}); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if w := doJSON(http.MethodPatch, "/api/v1/me", gin.H{"avatarKey": "whistling_fan"}); w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}