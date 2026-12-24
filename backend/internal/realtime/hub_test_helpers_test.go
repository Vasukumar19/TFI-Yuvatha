package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/matchmaking"
	"tfi-yuvatha/backend/internal/moderation"
	"tfi-yuvatha/backend/internal/questions"
)

type fakeQRepo struct {
	qs []questions.Question
}

func newFakeQRepo() *fakeQRepo {
	qs := make([]questions.Question, 10)
	for i := 0; i < 10; i++ {
		qs[i] = questions.Question{
			ID:            fmt.Sprintf("q-%d", i+1),
			Prompt:        fmt.Sprintf("TEST Question %d", i+1),
			OptionA:       "A",
			OptionB:       "B",
			OptionC:       "C",
			OptionD:       "D",
			CorrectOption: "A",
			Film:          "TEST_FILM",
			Category:      "DIALOGUES",
			Difficulty:    1,
			SourceLink:    "https://example.invalid",
			IsTest:        true,
		}
	}
	return &fakeQRepo{qs: qs}
}

func (f *fakeQRepo) UpsertQuestions(context.Context, []questions.Question) (int, error) {
	return len(f.qs), nil
}

func (f *fakeQRepo) SelectForBattle(_ context.Context, _, _ string, count int, _ time.Time) ([]questions.Question, error) {
	return f.qs[:count], nil
}

type fakeAuthRepo struct {
	mu       sync.Mutex
	sessions map[string]*auth.User
}

func newFakeAuthRepo() *fakeAuthRepo {
	return &fakeAuthRepo{sessions: map[string]*auth.User{}}
}

func (r *fakeAuthRepo) putToken(rawToken string, u *auth.User) {
	r.mu.Lock()
	r.sessions[string(auth.HashSessionToken(rawToken))] = u
	r.mu.Unlock()
}

func (r *fakeAuthRepo) HeroExists(context.Context, string) (bool, error) { return true, nil }
func (r *fakeAuthRepo) CreateGuestUserAndSession(context.Context, string, string, []byte, string, time.Time, time.Time) (*auth.User, error) {
	return nil, nil
}
func (r *fakeAuthRepo) CreateSavedUserAndSession(context.Context, string, string, auth.GoogleIdentity, []byte, string, time.Time, time.Time) (*auth.User, error) {
	return nil, nil
}
func (r *fakeAuthRepo) GetUserBySessionHash(_ context.Context, tokenHash []byte, _ time.Time) (*auth.User, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.sessions[string(tokenHash)]
	if !ok {
		return nil, "", auth.ErrUnauthorized
	}
	cp := *u
	return &cp, "sess-1", nil
}
func (r *fakeAuthRepo) RevokeSession(context.Context, []byte, time.Time) error { return nil }
func (r *fakeAuthRepo) LinkGoogleAccount(context.Context, string, auth.GoogleIdentity) (*auth.User, error) {
	return nil, nil
}
func (r *fakeAuthRepo) CreateSessionForGoogleSub(context.Context, string, []byte, string, time.Time, time.Time) (*auth.User, error) {
	return nil, nil
}

type testRig struct {
	clock   *battle.FakeClock
	store   *battle.MemStore
	qRepo   *fakeQRepo
	queue   *matchmaking.MemQueue
	invites *matchmaking.MemInviteStore
	meta    *MemMetaStore
	authRepo *fakeAuthRepo
	authSvc *auth.Service
	engine  *battle.Engine
	hub     *Hub
	srv     *httptest.Server
	uA, uB, uC *auth.User
	tokA, tokB, tokC string
}

func newTestRig(t *testing.T, existingStore *battle.MemStore, existingClock *battle.FakeClock) *testRig {
	t.Helper()
	gin.SetMode(gin.TestMode)
	clk := existingClock
	if clk == nil {
		clk = battle.NewFakeClock(time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	}
	st := existingStore
	if st == nil {
		st = battle.NewMemStore()
	}
	qr := newFakeQRepo()
	q := matchmaking.NewMemQueue()
	inv := matchmaking.NewMemInviteStore()
	botCard := PlayerCard{UserID: "bot-1", Handle: BotHandle, HeroID: "hero-b", HeroName: "Hero B", Monogram: "HB", Epithet: "Test", AccountType: "guest", Level: 1, IsBot: true}
	meta := NewMemMetaStore(botCard)

	uA := &auth.User{ID: "user-a", Handle: "FanA", SelectedHeroID: "hero-a", AccountType: "saved", Status: "active", Role: "user"}
	uB := &auth.User{ID: "user-b", Handle: "FanB", SelectedHeroID: "hero-b", AccountType: "saved", Status: "active", Role: "user"}
	uC := &auth.User{ID: "user-c", Handle: "FanC", SelectedHeroID: "hero-a", AccountType: "guest", Status: "active", Role: "user"}
	meta.Put(PlayerCard{UserID: uA.ID, Handle: uA.Handle, HeroID: uA.SelectedHeroID, HeroName: "Hero A", Monogram: "HA", AccountType: "saved", Level: 1})
	meta.Put(PlayerCard{UserID: uB.ID, Handle: uB.Handle, HeroID: uB.SelectedHeroID, HeroName: "Hero B", Monogram: "HB", AccountType: "saved", Level: 1})
	meta.Put(PlayerCard{UserID: uC.ID, Handle: uC.Handle, HeroID: uC.SelectedHeroID, HeroName: "Hero A", Monogram: "HA", AccountType: "guest", Level: 1})

	ar := newFakeAuthRepo()
	tokA, tokB, tokC := "tok-a", "tok-b", "tok-c"
	ar.putToken(tokA, uA)
	ar.putToken(tokB, uB)
	ar.putToken(tokC, uC)

	authSvc := auth.NewService(ar, moderation.DefaultFilter(), NewMemRateLimiter(), nil, 20)
	eng := battle.NewEngine(st, qr, clk, battle.DefaultConfig(), nil)
	hub := NewHub(eng, q, inv, meta, NoopPresence{}, NewMemRateLimiter(), Config{
		AllowedOrigins: []string{"http://localhost:5173"},
		TickInterval:   20 * time.Millisecond,
		BotThinkMin:    2 * time.Second,
		BotThinkMax:    2 * time.Second,
		Clock:          clk,
	}, nil)
	if err := hub.Start(context.Background()); err != nil {
		t.Fatalf("hub start: %v", err)
	}

	router := gin.New()
	api := router.Group("/api/v1")
	authHandler := auth.NewHandler(authSvc, false)
	NewHandler(hub, authSvc).Register(router, api, authHandler.RequireAuth())
	srv := httptest.NewServer(router)

	t.Cleanup(func() {
		hub.Close()
		srv.Close()
	})
	return &testRig{
		clock: clk, store: st, qRepo: qr, queue: q, invites: inv, meta: meta,
		authRepo: ar, authSvc: authSvc, engine: eng, hub: hub, srv: srv,
		uA: uA, uB: uB, uC: uC, tokA: tokA, tokB: tokB, tokC: tokC,
	}
}

func (r *testRig) dialWS(t *testing.T, token, origin string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(r.srv.URL, "http") + "/ws"
	hdr := http.Header{}
	if token != "" {
		hdr.Set("Cookie", auth.SessionCookieName+"="+token)
	}
	if origin != "" {
		hdr.Set("Origin", origin)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return websocket.Dial(ctx, wsURL, &websocket.DialOptions{HTTPHeader: hdr})
}

func mustDial(t *testing.T, r *testRig, token string) *websocket.Conn {
	t.Helper()
	c, _, err := r.dialWS(t, token, "http://localhost:5173")
	if err != nil {
		t.Fatalf("dial ws failed: %v", err)
	}
	t.Cleanup(func() { _ = c.CloseNow() })
	return c
}

func sendFrame(t *testing.T, c *websocket.Conn, msgType, eventID, roomID string, payload any) {
	t.Helper()
	raw, _ := json.Marshal(payload)
	data, _ := json.Marshal(Envelope{Type: msgType, EventID: eventID, RoomID: roomID, Payload: raw})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Write(ctx, websocket.MessageText, data); err != nil {
		t.Fatalf("write %s failed: %v", msgType, err)
	}
}

func readUntil(t *testing.T, c *websocket.Conn, wantType string, timeout time.Duration) Envelope {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	for {
		_, data, err := c.Read(ctx)
		if err != nil {
			t.Fatalf("read waiting for %q failed: %v", wantType, err)
		}
		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			t.Fatalf("bad json frame: %s", string(data))
		}
		if env.Type == wantType {
			return env
		}
	}
}