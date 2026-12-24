package realtime

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestPingEchoesClientSentAtAndRoundStartSendsIsTest(t *testing.T) {
	r := newTestRig(t, nil, nil)
	for i := range r.qRepo.qs {
		r.qRepo.qs[i].IsTest = false
	}

	wsA := mustDial(t, r, r.tokA)

	// 1. Verify ping echoes clientSentAt cleanly for RTT/2 NTP-style clock sync.
	const sentAt = 1234.567
	sendFrame(t, wsA, "ping", "p1", "", map[string]any{"clientSentAt": sentAt})
	pong := readUntil(t, wsA, "pong", 2*time.Second)
	var pongPayload struct {
		ServerNow    string   `json:"serverNow"`
		ClientSentAt *float64 `json:"clientSentAt"`
	}
	if err := json.Unmarshal(pong.Payload, &pongPayload); err != nil {
		t.Fatalf("unmarshal pong: %v", err)
	}
	if pongPayload.ServerNow == "" {
		t.Fatalf("expected serverNow in pong")
	}
	if pongPayload.ClientSentAt == nil || *pongPayload.ClientSentAt != sentAt {
		t.Fatalf("expected clientSentAt=%v, got %v", sentAt, pongPayload.ClientSentAt)
	}

	// 2. Verify battle.round_start explicitly sends isTest=false for approved questions.
	b, _, err := r.hub.CreateBotBattle(context.Background(), r.uA.ID)
	if err != nil {
		t.Fatalf("CreateBotBattle: %v", err)
	}
	sendFrame(t, wsA, "battle.join", "j1", b.ID, map[string]any{})
	readUntil(t, wsA, "battle.countdown", 2*time.Second)

	r.clock.Advance(4 * time.Second)
	r.hub.TickOnce(context.Background())

	rs := readUntil(t, wsA, "battle.round_start", 2*time.Second)
	var rsPayload map[string]any
	if err := json.Unmarshal(rs.Payload, &rsPayload); err != nil {
		t.Fatalf("unmarshal round_start: %v", err)
	}
	isTestVal, ok := rsPayload["isTest"]
	if !ok {
		t.Fatalf("expected explicit isTest field in battle.round_start payload, got %v", rsPayload)
	}
	if isTestVal != false {
		t.Fatalf("expected isTest=false for non-test question, got %v", isTestVal)
	}
}
