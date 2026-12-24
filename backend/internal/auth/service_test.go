package auth

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/moderation"
)

type fakeRepo struct {
	heroes       map[string]bool
	usersByID    map[string]*User
	usersByLower map[string]string
	sessions     map[string]string // hex(hash) -> userID
	revoked      map[string]bool
	googleSubs   map[string]string // sub -> userID
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		heroes:       map[string]bool{"hero-prabhas": true, "hero-ntr": true},
		usersByID:    map[string]*User{},
		usersByLower: map[string]string{},
		sessions:     map[string]string{},
		revoked:      map[string]bool{},
		googleSubs:   map[string]string{},
	}
}

func (f *fakeRepo) HeroExists(_ context.Context, heroID string) (bool, error) {
	return f.heroes[heroID], nil
}

func (f *fakeRepo) CreateGuestUserAndSession(_ context.Context, handle, heroID string, tokenHash []byte, _ string, _, now time.Time) (*User, error) {
	lower := strings.ToLower(handle)
	if _, exists := f.usersByLower[lower]; exists {
		return nil, ErrHandleTaken
	}
	id := "u-" + lower
	t := now
	u := &User{
		ID: id, Handle: handle, AvatarKey: "popcorn_watcher", SelectedHeroID: heroID,
		HeroChangedAt: &t, AccountType: AccountTypeGuest, Role: RoleUser, Status: StatusActive, CreatedAt: now,
	}
	f.usersByID[id] = u
	f.usersByLower[lower] = id
	f.sessions[hex.EncodeToString(tokenHash)] = id
	cp := *u
	return &cp, nil
}

func (f *fakeRepo) CreateSavedUserAndSession(_ context.Context, handle, heroID string, ident GoogleIdentity, tokenHash []byte, _ string, _, now time.Time) (*User, error) {
	lower := strings.ToLower(handle)
	if _, exists := f.usersByLower[lower]; exists {
		return nil, ErrHandleTaken
	}
	if _, exists := f.googleSubs[ident.Subject]; exists {
		return nil, ErrGoogleAlreadyLinked
	}
	id := "u-" + lower
	t := now
	u := &User{
		ID: id, Handle: handle, AvatarKey: "popcorn_watcher", SelectedHeroID: heroID,
		HeroChangedAt: &t, AccountType: AccountTypeSaved, Role: RoleUser, Status: StatusActive, CreatedAt: now,
	}
	f.usersByID[id] = u
	f.usersByLower[lower] = id
	f.googleSubs[ident.Subject] = id
	f.sessions[hex.EncodeToString(tokenHash)] = id
	cp := *u
	return &cp, nil
}

func (f *fakeRepo) GetUserBySessionHash(_ context.Context, tokenHash []byte, _ time.Time) (*User, string, error) {
	k := hex.EncodeToString(tokenHash)
	if f.revoked[k] {
		return nil, "", ErrUnauthorized
	}
	uid, ok := f.sessions[k]
	if !ok {
		return nil, "", ErrUnauthorized
	}
	cp := *f.usersByID[uid]
	return &cp, "sess-1", nil
}

func (f *fakeRepo) RevokeSession(_ context.Context, tokenHash []byte, _ time.Time) error {
	f.revoked[hex.EncodeToString(tokenHash)] = true
	return nil
}

func (f *fakeRepo) LinkGoogleAccount(_ context.Context, userID string, ident GoogleIdentity) (*User, error) {
	u, ok := f.usersByID[userID]
	if !ok {
		return nil, ErrUnauthorized
	}
	if u.AccountType == AccountTypeSaved {
		return nil, ErrAlreadySaved
	}
	if _, exists := f.googleSubs[ident.Subject]; exists {
		return nil, ErrGoogleAlreadyLinked
	}
	f.googleSubs[ident.Subject] = userID
	u.AccountType = AccountTypeSaved
	cp := *u
	return &cp, nil
}

func (f *fakeRepo) CreateSessionForGoogleSub(_ context.Context, subject string, tokenHash []byte, _ string, _, _ time.Time) (*User, error) {
	uid, ok := f.googleSubs[subject]
	if !ok {
		return nil, ErrAccountNotFound
	}
	f.sessions[hex.EncodeToString(tokenHash)] = uid
	cp := *f.usersByID[uid]
	return &cp, nil
}

type fakeLimiter struct {
	remaining int
}

func (l *fakeLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	if l.remaining <= 0 {
		return false, nil
	}
	l.remaining--
	return true, nil
}

type fakeGoogle struct {
	tokens map[string]*GoogleIdentity
	err    error
}

func (g *fakeGoogle) VerifyIDToken(_ context.Context, token string) (*GoogleIdentity, error) {
	if g.err != nil {
		return nil, g.err
	}
	ident, ok := g.tokens[token]
	if !ok {
		return nil, ErrGoogleTokenInvalid
	}
	return ident, nil
}

func TestAuthFlowHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newFakeRepo()
	google := &fakeGoogle{tokens: map[string]*GoogleIdentity{
		"good-token": {Subject: "g-sub-1", Email: "fan@example.com"},
	}}
	svc := NewService(repo, moderation.DefaultFilter(), &fakeLimiter{remaining: 10}, google, 10)
	h := NewHandler(svc, false)

	r := gin.New()
	api := r.Group("/api/v1")
	h.Register(api)
	api.POST("/saved-only", h.RequireAuth(), RequireSavedAccount(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	doJSON := func(method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// 1. Blocked nickname rejected with 422
	if w := doJSON(http.MethodPost, "/api/v1/auth/guest", gin.H{"handle": "caste_king", "heroId": "hero-prabhas"}, nil); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for blocked handle, got %d: %s", w.Code, w.Body.String())
	}

	// 2. Bad regex handle rejected with 400
	if w := doJSON(http.MethodPost, "/api/v1/auth/guest", gin.H{"handle": "ab", "heroId": "hero-prabhas"}, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short handle, got %d", w.Code)
	}

	// 3. Unknown hero rejected with 400
	if w := doJSON(http.MethodPost, "/api/v1/auth/guest", gin.H{"handle": "ValidFan", "heroId": "unknown"}, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown hero, got %d", w.Code)
	}

	// 4. Create guest succeeds & sets HttpOnly cookie; raw token NOT stored in sessions map
	w := doJSON(http.MethodPost, "/api/v1/auth/guest", gin.H{"handle": "KukatpallyKing", "heroId": "hero-prabhas"}, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != SessionCookieName || !cookies[0].HttpOnly {
		t.Fatalf("expected HttpOnly %s cookie, got %+v", SessionCookieName, cookies)
	}
	sessCookie := cookies[0]
	if _, rawStored := repo.sessions[sessCookie.Value]; rawStored {
		t.Fatalf("raw session token must never be stored in DB")
	}

	// 5. Case-insensitive duplicate handle returns 409
	if w := doJSON(http.MethodPost, "/api/v1/auth/guest", gin.H{"handle": "kukatpallyking", "heroId": "hero-ntr"}, nil); w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate handle, got %d", w.Code)
	}

	// 6. Guest is blocked from saved-only endpoints (403)
	if w := doJSON(http.MethodPost, "/api/v1/saved-only", gin.H{}, sessCookie); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for guest on saved-only endpoint, got %d", w.Code)
	}

	// 7. Invalid Google token returns 401
	if w := doJSON(http.MethodPost, "/api/v1/auth/google/link", gin.H{"idToken": "bad"}, sessCookie); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad google token, got %d", w.Code)
	}

	// 8. Link Google upgrades SAME guest user to saved
	w = doJSON(http.MethodPost, "/api/v1/auth/google/link", gin.H{"idToken": "good-token"}, sessCookie)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on google link, got %d: %s", w.Code, w.Body.String())
	}
	var linked struct {
		User User `json:"user"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &linked)
	if linked.User.ID != "u-kukatpallyking" || linked.User.AccountType != AccountTypeSaved {
		t.Fatalf("expected same guest ID upgraded to saved, got %+v", linked.User)
	}

	// 9. Saved account can access saved-only endpoints
	if w := doJSON(http.MethodPost, "/api/v1/saved-only", gin.H{}, sessCookie); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for saved user, got %d", w.Code)
	}

	// 10. Logout revokes session
	if w := doJSON(http.MethodPost, "/api/v1/auth/logout", gin.H{}, sessCookie); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", w.Code)
	}
	if w := doJSON(http.MethodPost, "/api/v1/saved-only", gin.H{}, sessCookie); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", w.Code)
	}

	// 11. Google login restores the saved account
	w = doJSON(http.MethodPost, "/api/v1/auth/google/login", gin.H{"idToken": "good-token"}, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on google login, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRegisterGoogleHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newFakeRepo()
	google := &fakeGoogle{tokens: map[string]*GoogleIdentity{
		"new-token": {Subject: "g-sub-new", Email: "new@example.com"},
	}}
	svc := NewService(repo, moderation.DefaultFilter(), &fakeLimiter{remaining: 10}, google, 10)
	h := NewHandler(svc, false)

	r := gin.New()
	h.Register(r.Group("/api/v1"))

	doJSON := func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// Login before register returns 404 ACCOUNT_NOT_FOUND
	if w := doJSON("/api/v1/auth/google/login", gin.H{"idToken": "new-token"}); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 before register, got %d: %s", w.Code, w.Body.String())
	}
	// Bad token rejected 401
	if w := doJSON("/api/v1/auth/google/register", gin.H{"idToken": "bad", "handle": "NewFan", "heroId": "hero-prabhas"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", w.Code)
	}
	// Blocked handle rejected 422
	if w := doJSON("/api/v1/auth/google/register", gin.H{"idToken": "new-token", "handle": "caste_king", "heroId": "hero-prabhas"}); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for blocked handle, got %d", w.Code)
	}
	// Valid register creates saved user + sets HttpOnly cookie (never admin)
	w := doJSON("/api/v1/auth/google/register", gin.H{"idToken": "new-token", "handle": "MassFan_99", "heroId": "hero-ntr"})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		User User `json:"user"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.User.AccountType != AccountTypeSaved || resp.User.Role != RoleUser {
		t.Fatalf("expected saved user role, got %+v", resp.User)
	}
	if len(w.Result().Cookies()) != 1 || !w.Result().Cookies()[0].HttpOnly {
		t.Fatalf("expected HttpOnly session cookie")
	}
	// Duplicate google sub rejected 409
	if w := doJSON("/api/v1/auth/google/register", gin.H{"idToken": "new-token", "handle": "AnotherFan", "heroId": "hero-prabhas"}); w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for already linked google account, got %d: %s", w.Code, w.Body.String())
	}
	// Subsequent login succeeds 200
	if w := doJSON("/api/v1/auth/google/login", gin.H{"idToken": "new-token"}); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on login after register, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGuestRateLimit(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, moderation.DefaultFilter(), &fakeLimiter{remaining: 1}, nil, 1)
	if _, _, err := svc.CreateGuest(context.Background(), "FanOne", "hero-prabhas", "1.2.3.4", "ua"); err != nil {
		t.Fatalf("unexpected error on first guest: %v", err)
	}
	if _, _, err := svc.CreateGuest(context.Background(), "FanTwo", "hero-prabhas", "1.2.3.4", "ua"); err != ErrRateLimited {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
}