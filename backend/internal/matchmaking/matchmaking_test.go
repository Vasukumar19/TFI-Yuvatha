package matchmaking

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestQueueDoubleJoinAndHeroPreference(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue()
	t0 := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

	if _, err := q.Join(ctx, ModeQuiz1v1, "u1", "heroA", t0); err != nil {
		t.Fatalf("u1 join: %v", err)
	}
	if _, err := q.Join(ctx, ModeQuiz1v1, "u1", "heroA", t0.Add(time.Second)); !errors.Is(err, ErrAlreadyQueued) {
		t.Fatalf("expected ErrAlreadyQueued on double join, got %v", err)
	}
	if _, err := q.Join(ctx, ModeQuiz1v1, "u2", "heroA", t0.Add(time.Second)); err != nil {
		t.Fatalf("u2 join: %v", err)
	}
	if _, err := q.Join(ctx, ModeQuiz1v1, "u3", "heroB", t0.Add(2*time.Second)); err != nil {
		t.Fatalf("u3 join: %v", err)
	}

	// Must prefer rival from a different hero (u1 + u3 over u1 + u2).
	pair, err := q.TryMatch(ctx, ModeQuiz1v1, t0.Add(3*time.Second))
	if err != nil || pair == nil {
		t.Fatalf("expected pair, got pair=%v err=%v", pair, err)
	}
	if pair.SameHero || pair.PlayerA.UserID != "u1" || pair.PlayerB.UserID != "u3" {
		t.Fatalf("expected u1 vs u3 different hero, got %+v", pair)
	}

	// Single waiter cannot match themselves.
	single, err := q.TryMatch(ctx, ModeQuiz1v1, t0.Add(4*time.Second))
	if err != nil || single != nil {
		t.Fatalf("expected nil match for single user, got %+v err=%v", single, err)
	}

	// Fallback same-hero match when only same-hero rivals remain.
	if _, err := q.Join(ctx, ModeQuiz1v1, "u4", "heroA", t0.Add(5*time.Second)); err != nil {
		t.Fatalf("u4 join: %v", err)
	}
	fallback, err := q.TryMatch(ctx, ModeQuiz1v1, t0.Add(6*time.Second))
	if err != nil || fallback == nil || !fallback.SameHero {
		t.Fatalf("expected same-hero fallback match, got %+v err=%v", fallback, err)
	}
	if fallback.PlayerA.UserID == fallback.PlayerB.UserID {
		t.Fatalf("matched user with themselves")
	}
}

func TestInviteLifecycleAndSingleUse(t *testing.T) {
	ctx := context.Background()
	store := NewMemInviteStore()
	t0 := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

	inv, err := store.Create(ctx, "host1", "heroA", ModeQuiz1v1, t0)
	if err != nil {
		t.Fatalf("create invite: %v", err)
	}
	if len(inv.Code) != InviteCodeLen {
		t.Fatalf("expected 8-char code, got %q", inv.Code)
	}
	if _, err := NormalizeInviteCode(inv.Code); err != nil {
		t.Fatalf("invalid generated code %q: %v", inv.Code, err)
	}
	if inv.ExpiresAt.Sub(t0) != InviteTTL {
		t.Fatalf("expected 10m TTL, got %v", inv.ExpiresAt.Sub(t0))
	}

	// Uniqueness sanity check across 50 generated codes.
	seen := map[string]bool{inv.Code: true}
	for i := 0; i < 50; i++ {
		c, err := GenerateInviteCode()
		if err != nil {
			t.Fatalf("gen: %v", err)
		}
		if seen[c] {
			t.Fatalf("unexpected duplicate 8-char code %q", c)
		}
		seen[c] = true
	}

	// Host cannot accept own invite.
	if _, err := store.Accept(ctx, inv.Code, "host1", t0.Add(time.Minute)); !errors.Is(err, ErrSelfInvite) {
		t.Fatalf("expected ErrSelfInvite, got %v", err)
	}

	// Joiner accepts once.
	if _, err := store.Accept(ctx, inv.Code, "guest2", t0.Add(time.Minute)); err != nil {
		t.Fatalf("accept failed: %v", err)
	}
	// Second use fails.
	if _, err := store.Accept(ctx, inv.Code, "guest3", t0.Add(2*time.Minute)); !errors.Is(err, ErrInviteUsed) {
		t.Fatalf("expected ErrInviteUsed on replay, got %v", err)
	}

	// Expired invite fails.
	expInv, _ := store.Create(ctx, "host1", "heroA", ModeQuiz1v1, t0)
	if _, err := store.Accept(ctx, expInv.Code, "guest2", t0.Add(InviteTTL)); !errors.Is(err, ErrInviteExpired) {
		t.Fatalf("expected ErrInviteExpired, got %v", err)
	}
	preview, _ := store.GetByCode(ctx, expInv.Code, t0.Add(InviteTTL))
	if preview.Status != "expired" {
		t.Fatalf("expected preview status expired, got %q", preview.Status)
	}

	// Cancel invite by host fails for non-host, succeeds for host.
	cInv, _ := store.Create(ctx, "host1", "heroA", ModeQuiz1v1, t0)
	if err := store.Cancel(ctx, cInv.Code, "other"); !errors.Is(err, ErrNotInviteHost) {
		t.Fatalf("expected ErrNotInviteHost, got %v", err)
	}
	if err := store.Cancel(ctx, cInv.Code, "host1"); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	if _, err := store.Accept(ctx, cInv.Code, "guest2", t0.Add(time.Second)); !errors.Is(err, ErrInviteCancelled) {
		t.Fatalf("expected ErrInviteCancelled, got %v", err)
	}
}

func TestRedisQueueIntegration(t *testing.T) {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		t.Skip("REDIS_URL not set")
	}
	opt, err := redis.ParseURL(url)
	if err != nil {
		t.Fatalf("parse redis url: %v", err)
	}
	rdb := redis.NewClient(opt)
	defer func() { _ = rdb.Close() }()

	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("redis ping: %v", err)
	}

	q := NewRedisQueue(rdb)
	u1, u2, u3 := "test-mm-u1", "test-mm-u2", "test-mm-u3"
	defer func() {
		_ = q.Cancel(ctx, u1)
		_ = q.Cancel(ctx, u2)
		_ = q.Cancel(ctx, u3)
	}()
	_ = q.Cancel(ctx, u1)
	_ = q.Cancel(ctx, u2)
	_ = q.Cancel(ctx, u3)

	t0 := time.Now().UTC()
	if _, err := q.Join(ctx, ModeQuiz1v1, u1, "h1", t0); err != nil {
		t.Fatalf("u1 redis join: %v", err)
	}
	if _, err := q.Join(ctx, ModeQuiz1v1, u1, "h1", t0); !errors.Is(err, ErrAlreadyQueued) {
		t.Fatalf("expected ErrAlreadyQueued in redis, got %v", err)
	}
	if _, err := q.Join(ctx, ModeQuiz1v1, u2, "h1", t0.Add(10*time.Millisecond)); err != nil {
		t.Fatalf("u2 redis join: %v", err)
	}
	if _, err := q.Join(ctx, ModeQuiz1v1, u3, "h2", t0.Add(20*time.Millisecond)); err != nil {
		t.Fatalf("u3 redis join: %v", err)
	}

	pair, err := q.TryMatch(ctx, ModeQuiz1v1, t0.Add(30*time.Millisecond))
	if err != nil || pair == nil {
		t.Fatalf("redis TryMatch failed: pair=%v err=%v", pair, err)
	}
	if pair.SameHero || pair.PlayerA.UserID == pair.PlayerB.UserID {
		t.Fatalf("expected different-hero match, got %+v", pair)
	}
	waiting, err := q.ListWaiting(ctx, ModeQuiz1v1)
	if err != nil {
		t.Fatalf("ListWaiting: %v", err)
	}
	foundU2 := false
	for _, w := range waiting {
		if w.UserID == u2 {
			foundU2 = true
		}
	}
	if !foundU2 {
		t.Fatalf("expected u2 still waiting in redis, got %+v", waiting)
	}
}