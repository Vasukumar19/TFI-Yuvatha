package realtime

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/matchmaking"
)

func TestWSAuthAndOriginValidation(t *testing.T) {
	r := newTestRig(t, nil, nil)

	if _, resp, err := r.dialWS(t, "", "http://localhost:5173"); err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without cookie, got err=%v resp=%v", err, resp)
	}
	if _, resp, err := r.dialWS(t, r.tokA, "https://evil.example"); err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for bad Origin, got err=%v resp=%v", err, resp)
	}

	c := mustDial(t, r, r.tokA)
	sendFrame(t, c, "ping", "e1", "", map[string]any{})
	pong := readUntil(t, c, "pong", 2*time.Second)
	if pong.EventID != "e1" {
		t.Fatalf("expected pong echoing e1, got %+v", pong)
	}
}

func TestTwoPlayersFullBattleAndRematch(t *testing.T) {
	r := newTestRig(t, nil, nil)
	cA := mustDial(t, r, r.tokA)
	cB := mustDial(t, r, r.tokB)

	// Player A joins queue, double join rejected.
	sendFrame(t, cA, "queue.join", "j1", "", map[string]string{"mode": "quiz_1v1"})
	_ = readUntil(t, cA, "queue.status", 2*time.Second)
	sendFrame(t, cA, "queue.join", "j2", "", map[string]string{"mode": "quiz_1v1"})
	errEnv := readUntil(t, cA, "error", 2*time.Second)
	var ep ErrorPayload
	_ = json.Unmarshal(errEnv.Payload, &ep)
	if ep.Code != ErrAlreadyQueued {
		t.Fatalf("expected ALREADY_QUEUED on double join, got %+v", ep)
	}

	// Player B joins queue -> both receive match.found.
	sendFrame(t, cB, "queue.join", "jb", "", map[string]string{"mode": "quiz_1v1"})
	mA := readUntil(t, cA, "match.found", 2*time.Second)
	mB := readUntil(t, cB, "match.found", 2*time.Second)
	if mA.RoomID == "" || mA.RoomID != mB.RoomID {
		t.Fatalf("mismatched roomIds: %q vs %q", mA.RoomID, mB.RoomID)
	}
	roomID := mA.RoomID

	sendFrame(t, cA, "battle.join", "ba", roomID, map[string]any{})
	sendFrame(t, cB, "battle.join", "bb", roomID, map[string]any{})
	_ = readUntil(t, cA, "battle.countdown", 2*time.Second)
	_ = readUntil(t, cB, "battle.countdown", 2*time.Second)

	// Play rounds 1..5 explicitly verifying Interval -> Round 4 -> Climax -> Round 5 (2x).
	for round := 1; round <= 5; round++ {
		if round == 1 {
			r.clock.Advance(battle.DefaultCountdown)
		}
		rsA := readUntil(t, cA, "battle.round_start", 2*time.Second)
		if strings.Contains(string(rsA.Payload), "correctOption") {
			t.Fatalf("round_start leaked correctOption: %s", string(rsA.Payload))
		}
		var startInfo struct {
			Round      int `json:"round"`
			Multiplier int `json:"multiplier"`
		}
		_ = json.Unmarshal(rsA.Payload, &startInfo)
		if startInfo.Round != round {
			t.Fatalf("expected round %d, got %d", round, startInfo.Round)
		}
		if round == 5 && startInfo.Multiplier != 2 {
			t.Fatalf("expected round 5 multiplier 2, got %d", startInfo.Multiplier)
		}

		// Player A answers first -> rival gets rival_answered with NO choice or correctness.
		r.clock.Advance(2 * time.Second)
		sendFrame(t, cA, "battle.answer", "aA", roomID, map[string]any{"round": round, "option": "A"})
		ra := readUntil(t, cB, "battle.rival_answered", 2*time.Second)
		if strings.Contains(string(ra.Payload), "option") || strings.Contains(string(ra.Payload), "correct") {
			t.Fatalf("rival_answered leaked choice/correctness: %s", string(ra.Payload))
		}

		// Player B answers wrong option B -> round reveals immediately.
		r.clock.Advance(1 * time.Second)
		sendFrame(t, cB, "battle.answer", "aB", roomID, map[string]any{"round": round, "option": "B"})
		revA := readUntil(t, cA, "battle.round_reveal", 2*time.Second)
		_ = readUntil(t, cB, "battle.round_reveal", 2*time.Second)
		var rp RoundRevealPayload
		_ = json.Unmarshal(revA.Payload, &rp)
		if rp.Round != round || rp.CorrectOption != "A" || !rp.RoundAward.Me.IsCorrect {
			t.Fatalf("unexpected reveal round %d: %+v", round, rp)
		}
		if round == 3 && !rp.Streak3 {
			t.Fatalf("expected streak3=true on R3 for Player A")
		}

		r.clock.Advance(battle.DefaultReveal)
		if round == 3 {
			_ = readUntil(t, cA, "battle.interval", 2*time.Second)
			sendFrame(t, cA, "battle.sticker", "st1", roomID, map[string]any{"stickerId": "WHISTLE"})
			stk := readUntil(t, cB, "battle.sticker", 2*time.Second)
			if !strings.Contains(string(stk.Payload), "WHISTLE") {
				t.Fatalf("expected WHISTLE sticker, got %s", string(stk.Payload))
			}
			r.clock.Advance(battle.DefaultInterval)
		}
		if round == 4 {
			_ = readUntil(t, cA, "battle.climax_intro", 2*time.Second)
			r.clock.Advance(battle.DefaultClimaxIntro)
		}
	}

	finA := readUntil(t, cA, "battle.finished", 2*time.Second)
	var fp FinishedPayload
	_ = json.Unmarshal(finA.Payload, &fp)
	if !fp.IsWinner || fp.Reason != battle.ReasonCompleted || fp.Scores.Me <= fp.Scores.Rival {
		t.Fatalf("unexpected finish payload: %+v", fp)
	}

	// Rematch requires BOTH to accept.
	sendFrame(t, cA, "battle.rematch", "rm1", roomID, map[string]string{"action": "request"})
	_ = readUntil(t, cA, "battle.rematch_state", 2*time.Second)
	rm1 := readUntil(t, cB, "battle.rematch_state", 2*time.Second)
	var rv1 RematchView
	_ = json.Unmarshal(rm1.Payload, &rv1)
	if rv1.NewBattleID != nil || !rv1.RivalAccepted || rv1.MeAccepted {
		t.Fatalf("rematch should wait for second player: %+v", rv1)
	}
	sendFrame(t, cB, "battle.rematch", "rm2", roomID, map[string]string{"action": "accept"})
	rm2 := readUntil(t, cA, "battle.rematch_state", 2*time.Second)
	var rv2 RematchView
	_ = json.Unmarshal(rm2.Payload, &rv2)
	if rv2.NewBattleID == nil || *rv2.NewBattleID == roomID {
		t.Fatalf("expected new rematch battle ID, got %+v", rv2)
	}
}

func TestRefreshMidRoundSnapshot(t *testing.T) {
	r := newTestRig(t, nil, nil)
	b, err := r.engine.CreateBattle(context.Background(), battle.CreateBattleInput{
		Mode: "quiz_1v1", PlayerA: battle.PlayerSpec{UserID: r.uA.ID, HeroID: r.uA.SelectedHeroID, AccountType: "saved"},
		PlayerB: battle.PlayerSpec{UserID: r.uB.ID, HeroID: r.uB.SelectedHeroID, AccountType: "saved"},
	})
	if err != nil {
		t.Fatal(err)
	}
	r.hub.trackBattle(b.ID, b.State, b.CurrentRound)

	cA := mustDial(t, r, r.tokA)
	cB := mustDial(t, r, r.tokB)
	sendFrame(t, cA, "battle.join", "j1", b.ID, map[string]any{})
	sendFrame(t, cB, "battle.join", "j2", b.ID, map[string]any{})
	_ = readUntil(t, cA, "battle.countdown", 2*time.Second)
	r.clock.Advance(battle.DefaultCountdown)
	_ = readUntil(t, cA, "battle.round_start", 2*time.Second)

	sendFrame(t, cA, "battle.answer", "ans", b.ID, map[string]any{"round": 1, "option": "A"})
	_ = readUntil(t, cA, "ack", 2*time.Second)

	// Simulate page refresh: close socket and reopen.
	_ = cA.CloseNow()
	_ = readUntil(t, cB, "battle.opponent_disconnected", 2*time.Second)

	cA2 := mustDial(t, r, r.tokA)
	sendFrame(t, cA2, "battle.join", "j3", b.ID, map[string]any{})
	snapEnv := readUntil(t, cA2, "battle.snapshot", 2*time.Second)
	if strings.Contains(string(snapEnv.Payload), "correctOption") {
		t.Fatalf("snapshot leaked correctOption: %s", string(snapEnv.Payload))
	}
	var snap SnapshotPayload
	_ = json.Unmarshal(snapEnv.Payload, &snap)
	if snap.State != battle.StateRoundActive || snap.Round != 1 || !snap.MyChoiceSubmitted || snap.MyChoice != "A" {
		t.Fatalf("unexpected snapshot after refresh: %+v", snap)
	}
	_ = readUntil(t, cB, "battle.opponent_reconnected", 2*time.Second)
}

func TestNetworkDropAndClaimWin(t *testing.T) {
	r := newTestRig(t, nil, nil)
	b, _ := r.engine.CreateBattle(context.Background(), battle.CreateBattleInput{
		Mode: "quiz_1v1", PlayerA: battle.PlayerSpec{UserID: r.uA.ID, HeroID: r.uA.SelectedHeroID, AccountType: "saved"},
		PlayerB: battle.PlayerSpec{UserID: r.uB.ID, HeroID: r.uB.SelectedHeroID, AccountType: "saved"},
	})
	r.hub.trackBattle(b.ID, b.State, b.CurrentRound)

	cA := mustDial(t, r, r.tokA)
	cB := mustDial(t, r, r.tokB)
	sendFrame(t, cA, "battle.join", "1", b.ID, map[string]any{})
	sendFrame(t, cB, "battle.join", "2", b.ID, map[string]any{})
	_ = readUntil(t, cA, "battle.countdown", 2*time.Second)

	_ = cB.CloseNow()
	_ = readUntil(t, cA, "battle.opponent_disconnected", 2*time.Second)

	// Too early claim win fails.
	r.clock.Advance(10 * time.Second)
	sendFrame(t, cA, "battle.claim_win", "cw1", b.ID, map[string]any{})
	errEnv := readUntil(t, cA, "error", 2*time.Second)
	var ep ErrorPayload
	_ = json.Unmarshal(errEnv.Payload, &ep)
	if ep.Code != ErrGraceNotExpired {
		t.Fatalf("expected GRACE_NOT_EXPIRED, got %+v", ep)
	}

	// After 15s grace expires, server grants forfeit win.
	r.clock.Advance(6 * time.Second)
	sendFrame(t, cA, "battle.claim_win", "cw2", b.ID, map[string]any{})
	fin := readUntil(t, cA, "battle.finished", 2*time.Second)
	var fp FinishedPayload
	_ = json.Unmarshal(fin.Payload, &fp)
	if fp.Reason != battle.ReasonForfeit || !fp.IsWinner {
		t.Fatalf("expected forfeit win, got %+v", fp)
	}
}

func TestBothDisconnectSimultaneously(t *testing.T) {
	r := newTestRig(t, nil, nil)
	b, _ := r.engine.CreateBattle(context.Background(), battle.CreateBattleInput{
		Mode: "quiz_1v1", PlayerA: battle.PlayerSpec{UserID: r.uA.ID, HeroID: r.uA.SelectedHeroID, AccountType: "saved"},
		PlayerB: battle.PlayerSpec{UserID: r.uB.ID, HeroID: r.uB.SelectedHeroID, AccountType: "saved"},
	})
	r.hub.trackBattle(b.ID, b.State, b.CurrentRound)

	cA := mustDial(t, r, r.tokA)
	cB := mustDial(t, r, r.tokB)
	sendFrame(t, cA, "battle.join", "1", b.ID, map[string]any{})
	sendFrame(t, cB, "battle.join", "2", b.ID, map[string]any{})
	_ = readUntil(t, cA, "battle.countdown", 2*time.Second)

	_ = cA.CloseNow()
	_ = cB.CloseNow()
	time.Sleep(80 * time.Millisecond)

	// Drive timers past entire match with zero connected players.
	for i := 0; i < 12; i++ {
		r.clock.Advance(battle.RoundDuration + battle.DefaultInterval + battle.DefaultReveal)
		r.hub.TickOnce(context.Background())
		r.clock.Advance(battle.DefaultReveal + battle.DefaultClimaxIntro)
		r.hub.TickOnce(context.Background())
	}
	st, err := r.engine.LoadStateForServer(context.Background(), b.ID)
	if err != nil || st.Battle.State != battle.StateCompleted {
		t.Fatalf("expected battle to complete cleanly with both disconnected, got state=%v err=%v", st, err)
	}
}

func TestTwoTabsSameUser(t *testing.T) {
	r := newTestRig(t, nil, nil)
	b, _ := r.engine.CreateBattle(context.Background(), battle.CreateBattleInput{
		Mode: "quiz_1v1", PlayerA: battle.PlayerSpec{UserID: r.uA.ID, HeroID: r.uA.SelectedHeroID, AccountType: "saved"},
		PlayerB: battle.PlayerSpec{UserID: r.uB.ID, HeroID: r.uB.SelectedHeroID, AccountType: "saved"},
	})
	r.hub.trackBattle(b.ID, b.State, b.CurrentRound)

	tab1 := mustDial(t, r, r.tokA)
	cB := mustDial(t, r, r.tokB)
	sendFrame(t, tab1, "battle.join", "1", b.ID, map[string]any{})
	sendFrame(t, cB, "battle.join", "2", b.ID, map[string]any{})
	_ = readUntil(t, cB, "battle.countdown", 2*time.Second)

	// User A opens second tab -> Tab 1 gets SESSION_REPLACED; Player B stays connected cleanly.
	tab2 := mustDial(t, r, r.tokA)
	env := readUntil(t, tab1, "error", 2*time.Second)
	var ep ErrorPayload
	_ = json.Unmarshal(env.Payload, &ep)
	if ep.Code != ErrSessionReplaced {
		t.Fatalf("expected SESSION_REPLACED on tab1, got %+v", ep)
	}
	sendFrame(t, tab2, "battle.join", "3", b.ID, map[string]any{})
	_ = readUntil(t, tab2, "battle.snapshot", 2*time.Second)

	st, _ := r.engine.LoadStateForServer(context.Background(), b.ID)
	if st.Players[0].DisconnectedAt != nil || st.Players[1].DisconnectedAt != nil {
		t.Fatalf("second tab should NOT have marked either player disconnected: %+v", st.Players)
	}
}

func TestServerRestartMidBattle(t *testing.T) {
	clk := battle.NewFakeClock(time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	sharedStore := battle.NewMemStore()
	r1 := newTestRig(t, sharedStore, clk)

	b, _ := r1.engine.CreateBattle(context.Background(), battle.CreateBattleInput{
		Mode: "quiz_1v1", PlayerA: battle.PlayerSpec{UserID: r1.uA.ID, HeroID: r1.uA.SelectedHeroID, AccountType: "saved"},
		PlayerB: battle.PlayerSpec{UserID: r1.uB.ID, HeroID: r1.uB.SelectedHeroID, AccountType: "saved"},
	})
	r1.hub.trackBattle(b.ID, b.State, b.CurrentRound)
	_, _ = r1.engine.StartCountdown(context.Background(), b.ID)
	clk.Advance(battle.DefaultCountdown)
	r1.hub.TickOnce(context.Background())

	// Simulate server shutdown.
	r1.hub.Close()
	r1.srv.Close()

	// Boot a brand-new hub over the exact same Store.
	r2 := newTestRig(t, sharedStore, clk)
	cA := mustDial(t, r2, r2.tokA)
	sendFrame(t, cA, "battle.join", "re1", b.ID, map[string]any{})
	snapEnv := readUntil(t, cA, "battle.snapshot", 2*time.Second)
	var snap SnapshotPayload
	_ = json.Unmarshal(snapEnv.Payload, &snap)
	if snap.State != battle.StateRoundActive || snap.Round != 1 {
		t.Fatalf("expected recovered round 1 active, got state=%s round=%d", snap.State, snap.Round)
	}
	// Advance timer on restarted hub -> round closes cleanly.
	clk.Advance(battle.RoundDuration)
	_ = readUntil(t, cA, "battle.round_reveal", 2*time.Second)
}

func TestInviteExpiredAndUsedOverHTTPAndOptInBot(t *testing.T) {
	r := newTestRig(t, nil, nil)
	client := r.srv.Client()
	postJSON := func(path, tok, body string) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, r.srv.URL+path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if tok != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tok})
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// Host A creates invite.
	resp := postJSON("/api/v1/invites", r.tokA, `{"mode":"quiz_1v1"}`)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create invite status=%d", resp.StatusCode)
	}
	var created struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&created)
	if len(created.Code) != matchmaking.InviteCodeLen {
		t.Fatalf("bad invite code %q", created.Code)
	}

	// Player B accepts once -> 201.
	acc1 := postJSON("/api/v1/invites/"+created.Code+"/accept", r.tokB, `{}`)
	_ = acc1.Body.Close()
	if acc1.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 accepting invite, got %d", acc1.StatusCode)
	}
	// Player C tries replay -> 409.
	acc2 := postJSON("/api/v1/invites/"+created.Code+"/accept", r.tokC, `{}`)
	_ = acc2.Body.Close()
	if acc2.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 on used invite, got %d", acc2.StatusCode)
	}

	// Second invite expires after 10m -> 410.
	resp2 := postJSON("/api/v1/invites", r.tokA, `{"mode":"quiz_1v1"}`)
	var created2 struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(resp2.Body).Decode(&created2)
	_ = resp2.Body.Close()
	r.clock.Advance(matchmaking.InviteTTL)
	accExp := postJSON("/api/v1/invites/"+created2.Code+"/accept", r.tokB, `{}`)
	_ = accExp.Body.Close()
	if accExp.StatusCode != http.StatusGone {
		t.Fatalf("expected 410 on expired invite, got %d", accExp.StatusCode)
	}

	// Opt-in bot battle is clearly labeled and unranked.
	botResp := postJSON("/api/v1/battles/bot", r.tokA, `{}`)
	var botOut struct {
		BattleID string     `json:"battleId"`
		IsBot    bool       `json:"isBot"`
		IsRanked bool       `json:"isRanked"`
		Opponent PlayerCard `json:"opponent"`
	}
	_ = json.NewDecoder(botResp.Body).Decode(&botOut)
	_ = botResp.Body.Close()
	if botResp.StatusCode != http.StatusCreated || !botOut.IsBot || botOut.IsRanked || !botOut.Opponent.IsBot {
		t.Fatalf("unexpected bot response: status=%d body=%+v", botResp.StatusCode, botOut)
	}
	cA := mustDial(t, r, r.tokA)
	sendFrame(t, cA, "battle.join", "bj", botOut.BattleID, map[string]any{})
	_ = readUntil(t, cA, "battle.countdown", 2*time.Second)
	r.clock.Advance(battle.DefaultCountdown)
	_ = readUntil(t, cA, "battle.round_start", 2*time.Second)
	r.clock.Advance(2 * time.Second)
	_ = readUntil(t, cA, "battle.rival_answered", 2*time.Second)
}