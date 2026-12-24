package realtime

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/moderation"
)

func createFinishedBattle(t *testing.T, r *testRig, isBot bool) string {
	t.Helper()
	ctx := context.Background()
	playerB := battle.PlayerSpec{UserID: r.uB.ID, HeroID: r.uB.SelectedHeroID, AccountType: "saved"}
	if isBot {
		playerB = battle.PlayerSpec{UserID: "bot-1", HeroID: "hero-b", AccountType: "guest"}
	}
	b, err := r.engine.CreateBattle(ctx, battle.CreateBattleInput{
		Mode:    "quiz_1v1",
		PlayerA: battle.PlayerSpec{UserID: r.uA.ID, HeroID: r.uA.SelectedHeroID, AccountType: "saved"},
		PlayerB: playerB,
		IsBot:   isBot,
	})
	if err != nil {
		t.Fatalf("CreateBattle: %v", err)
	}
	r.hub.trackBattle(b.ID, b.State, b.CurrentRound)
	if err := r.store.WithLockedBattle(ctx, b.ID, func(st *battle.BattleState, _ battle.TxHandle) error {
		st.Battle.State = battle.StateCompleted
		return nil
	}); err != nil {
		t.Fatalf("WithLockedBattle: %v", err)
	}
	return b.ID
}

func readErrorCode(t *testing.T, env Envelope) string {
	t.Helper()
	var ep ErrorPayload
	if err := json.Unmarshal(env.Payload, &ep); err != nil {
		t.Fatalf("bad error payload %s: %v", string(env.Payload), err)
	}
	return ep.Code
}

func TestPostMatchChatValidationAndRelay(t *testing.T) {
	r := newTestRig(t, nil, nil)
	r.hub.SetModerationFilter(moderation.DefaultFilter())

	// Active (not finished) battle must reject chat.
	activeB, err := r.engine.CreateBattle(context.Background(), battle.CreateBattleInput{
		Mode:    "quiz_1v1",
		PlayerA: battle.PlayerSpec{UserID: r.uA.ID, HeroID: r.uA.SelectedHeroID, AccountType: "saved"},
		PlayerB: battle.PlayerSpec{UserID: r.uB.ID, HeroID: r.uB.SelectedHeroID, AccountType: "saved"},
	})
	if err != nil {
		t.Fatalf("CreateBattle active: %v", err)
	}
	botRoomID := createFinishedBattle(t, r, true)
	roomID := createFinishedBattle(t, r, false)

	cA := mustDial(t, r, r.tokA)
	cB := mustDial(t, r, r.tokB)
	cC := mustDial(t, r, r.tokC)

	// Mid-round / waiting battle rejected.
	sendFrame(t, cA, "battle.chat", "m1", activeB.ID, map[string]string{"text": "gg"})
	if got := readErrorCode(t, readUntil(t, cA, "error", 2*time.Second)); got != ErrWrongState {
		t.Fatalf("expected WRONG_STATE mid-match, got %s", got)
	}

	// Bot battle rejected.
	sendFrame(t, cA, "battle.chat", "b1", botRoomID, map[string]string{"text": "gg"})
	if got := readErrorCode(t, readUntil(t, cA, "error", 2*time.Second)); got != ErrWrongState {
		t.Fatalf("expected WRONG_STATE for bot match, got %s", got)
	}

	// Non-player rejected.
	sendFrame(t, cC, "battle.chat", "f1", roomID, map[string]string{"text": "gg"})
	if got := readErrorCode(t, readUntil(t, cC, "error", 2*time.Second)); got != ErrForbidden {
		t.Fatalf("expected FORBIDDEN for non-player, got %s", got)
	}

	// Empty, >80 chars, links, and 10+ digit phone numbers rejected.
	badTexts := []string{
		"   ",
		strings.Repeat("a", 81),
		"visit http://example.com now",
		"check https://example.com",
		"go to www.example.com",
		"call 9876543210",
	}
	for i, txt := range badTexts {
		sendFrame(t, cA, "battle.chat", "bad", roomID, map[string]string{"text": txt})
		if got := readErrorCode(t, readUntil(t, cA, "error", 2*time.Second)); got != ErrInvalidPayload {
			t.Fatalf("case %d (%q): expected INVALID_PAYLOAD, got %s", i, txt, got)
		}
	}

	// Blocked word triggers SAFETY_BLOCKED (use Player B so burst limit isn't touched for A).
	sendFrame(t, cB, "battle.chat", "mod1", roomID, map[string]string{"text": "stop caste drama"})
	if got := readErrorCode(t, readUntil(t, cB, "error", 2*time.Second)); got != ErrSafetyBlocked {
		t.Fatalf("expected SAFETY_BLOCKED, got %s", got)
	}

	// Valid message relays only to rival with ack to sender.
	sendFrame(t, cA, "battle.chat", "ok1", roomID, map[string]string{"text": "GG close match!"})
	ack := readUntil(t, cA, "ack", 2*time.Second)
	if ack.EventID != "ok1" {
		t.Fatalf("expected ack for ok1, got %+v", ack)
	}
	msgB := readUntil(t, cB, "battle.chat", 2*time.Second)
	if msgB.RoomID != roomID {
		t.Fatalf("unexpected roomId on relayed chat: %+v", msgB)
	}
	var relayed struct {
		SenderHandle string `json:"senderHandle"`
		Text         string `json:"text"`
	}
	_ = json.Unmarshal(msgB.Payload, &relayed)
	if relayed.SenderHandle != r.uA.Handle || relayed.Text != "GG close match!" {
		t.Fatalf("unexpected relayed chat payload: %+v", relayed)
	}

	// Non-player must NOT receive the chat frame.
	noCtx, noCancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer noCancel()
	if _, _, err := cC.Read(noCtx); err == nil {
		t.Fatalf("non-player should not receive battle.chat")
	}

	// Immediate second message from A hits 2s burst rate limit.
	sendFrame(t, cA, "battle.chat", "rl1", roomID, map[string]string{"text": "too fast"})
	if got := readErrorCode(t, readUntil(t, cA, "error", 2*time.Second)); got != ErrRateLimited {
		t.Fatalf("expected RATE_LIMITED on burst, got %s", got)
	}

	// Per-match 10-message cap blocks further sends even when burst key is fresh.
	r2 := newTestRig(t, nil, nil)
	roomCap := createFinishedBattle(t, r2, false)
	for i := 0; i < limitChatBattleMax; i++ {
		_, _ = r2.hub.limiter.Allow(context.Background(), "rl:chatb:"+roomCap+":"+r2.uA.ID, limitChatBattleMax, limitChatBattleWindow)
	}
	cA2 := mustDial(t, r2, r2.tokA)
	sendFrame(t, cA2, "battle.chat", "cap1", roomCap, map[string]string{"text": "over limit"})
	capErr := readUntil(t, cA2, "error", 2*time.Second)
	var cep ErrorPayload
	_ = json.Unmarshal(capErr.Payload, &cep)
	if cep.Code != ErrRateLimited || !strings.Contains(cep.Message, "10 messages") {
		t.Fatalf("expected per-match 10 message limit error, got %+v", cep)
	}
}
