package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestDraftWSJoinPickAutoPickAndReady(t *testing.T) {
	r := newTestRig(t, nil, nil)

	type fakeDraft struct {
		mu        sync.Mutex
		id        string
		pA, pB    string
		state     string
		turnIndex int
		picks     []map[string]any
		taken     map[string]bool
		expiresAt time.Time
		creation  string
	}
	df := &fakeDraft{
		id:        "draft-ws-1",
		pA:        r.uA.ID,
		pB:        r.uB.ID,
		state:     "picking",
		taken:     map[string]bool{},
		expiresAt: r.clock.Now().Add(20 * time.Second),
	}
	turnSide := func(idx int) string {
		if idx == 0 || idx == 3 || idx == 4 || idx == 7 {
			return "A"
		}
		return "B"
	}
	snapshotFor := func(uid string) (any, string, string, string, error) {
		df.mu.Lock()
		defer df.mu.Unlock()
		if uid != "" && uid != df.pA && uid != df.pB {
			return nil, "", "", "", errors.New("not a participant")
		}
		side := turnSide(df.turnIndex)
		isMy := (side == "A" && uid == df.pA) || (side == "B" && uid == df.pB)
		return map[string]any{
			"id":            df.id,
			"state":         df.state,
			"turnIndex":     df.turnIndex,
			"activeSide":    side,
			"isMyTurn":      isMy,
			"picks":         df.picks,
			"creationId":    df.creation,
			"turnExpiresAt": df.expiresAt,
			"serverNow":     r.clock.Now(),
		}, df.pA, df.pB, df.state, nil
	}

	r.hub.SetDraftBridge(&DraftBridge{
		Snapshot: func(_ context.Context, roomID, uid string) (any, string, string, string, error) {
			if roomID != df.id {
				return nil, "", "", "", errors.New("not found")
			}
			return snapshotFor(uid)
		},
		Pick: func(_ context.Context, roomID, uid string, turnIndex int, talentID string) (string, string, error) {
			df.mu.Lock()
			defer df.mu.Unlock()
			if roomID != df.id || df.state != "picking" {
				return ErrInvalidPayload, "invalid room", errors.New("invalid")
			}
			if turnIndex != df.turnIndex {
				return "TURN_EXPIRED", "stale turn", errors.New("stale")
			}
			side := turnSide(df.turnIndex)
			active := df.pA
			if side == "B" {
				active = df.pB
			}
			if uid != active {
				return ErrNotYourTurn, "not your turn", errors.New("not your turn")
			}
			if df.taken[talentID] {
				return "CARD_TAKEN", "already picked", errors.New("taken")
			}
			df.taken[talentID] = true
			df.picks = append(df.picks, map[string]any{"pickOrder": df.turnIndex, "side": side, "talentId": talentID, "autoPicked": false})
			df.turnIndex++
			df.expiresAt = r.clock.Now().Add(20 * time.Second)
			if df.turnIndex >= 8 {
				df.state = "ready"
				df.creation = "creation-draft-1"
			}
			return "", "", nil
		},
		Advance: func(_ context.Context, roomID string) (bool, string, error) {
			df.mu.Lock()
			defer df.mu.Unlock()
			if roomID != df.id || df.state != "picking" || r.clock.Now().Before(df.expiresAt) {
				return false, df.state, nil
			}
			changed := false
			for df.state == "picking" && !r.clock.Now().Before(df.expiresAt) {
				side := turnSide(df.turnIndex)
				tid := "auto-" + string(rune('0'+df.turnIndex))
				df.taken[tid] = true
				df.picks = append(df.picks, map[string]any{"pickOrder": df.turnIndex, "side": side, "talentId": tid, "autoPicked": true})
				df.turnIndex++
				df.expiresAt = df.expiresAt.Add(20 * time.Second)
				if df.turnIndex >= 8 {
					df.state = "ready"
					df.creation = "creation-draft-1"
				}
				changed = true
			}
			return changed, df.state, nil
		},
		ListActive: func(context.Context) ([]string, error) { return []string{df.id}, nil },
	})

	cA := mustDial(t, r, r.tokA)
	cB := mustDial(t, r, r.tokB)

	// Both players join -> receive ack + draft.snapshot.
	sendFrame(t, cA, "draft.join", "djA", df.id, map[string]any{})
	snapA := readUntil(t, cA, "draft.snapshot", 2*time.Second)
	if snapA.RoomID != df.id {
		t.Fatalf("expected room %s, got %s", df.id, snapA.RoomID)
	}
	sendFrame(t, cB, "draft.join", "djB", df.id, map[string]any{})
	_ = readUntil(t, cB, "draft.snapshot", 2*time.Second)

	// Wrong turn: B tries turn 0 -> NOT_YOUR_TURN.
	sendFrame(t, cB, "draft.pick", "wp", df.id, map[string]any{"turnIndex": 0, "talentId": "hero-1"})
	errEnv := readUntil(t, cB, "error", 2*time.Second)
	var ep ErrorPayload
	_ = json.Unmarshal(errEnv.Payload, &ep)
	if ep.Code != ErrNotYourTurn {
		t.Fatalf("expected NOT_YOUR_TURN, got %+v", ep)
	}

	// Valid turn 0 by A -> BOTH players receive updated draft.snapshot with turnIndex=1.
	sendFrame(t, cA, "draft.pick", "p0", df.id, map[string]any{"turnIndex": 0, "talentId": "hero-1"})
	_ = readUntil(t, cA, "draft.snapshot", 2*time.Second)
	p0B := readUntil(t, cB, "draft.snapshot", 2*time.Second)
	var p0Data struct {
		TurnIndex int `json:"turnIndex"`
	}
	_ = json.Unmarshal(p0B.Payload, &p0Data)
	if p0Data.TurnIndex != 1 {
		t.Fatalf("expected B snapshot turnIndex=1, got %d", p0Data.TurnIndex)
	}

	// Card already taken on turn 1 by B -> CARD_TAKEN.
	sendFrame(t, cB, "draft.pick", "dup", df.id, map[string]any{"turnIndex": 1, "talentId": "hero-1"})
	dupErr := readUntil(t, cB, "error", 2*time.Second)
	_ = json.Unmarshal(dupErr.Payload, &ep)
	if ep.Code != "CARD_TAKEN" {
		t.Fatalf("expected CARD_TAKEN, got %+v", ep)
	}

	// Advance clock 25s -> hub auto-picks turn 1 and broadcasts snapshot (turnIndex=2).
	r.clock.Advance(25 * time.Second)
	r.hub.TickOnce(context.Background())
	apA := readUntil(t, cA, "draft.snapshot", 2*time.Second)
	var apData struct {
		TurnIndex int `json:"turnIndex"`
	}
	_ = json.Unmarshal(apA.Payload, &apData)
	if apData.TurnIndex != 2 {
		t.Fatalf("expected auto-pick turnIndex=2, got %d", apData.TurnIndex)
	}

	// Advance clock 200s -> finishes all remaining picks -> broadcasts draft.ready with creationId!
	r.clock.Advance(200 * time.Second)
	r.hub.TickOnce(context.Background())
	rdyA := readUntil(t, cA, "draft.ready", 2*time.Second)
	rdyB := readUntil(t, cB, "draft.ready", 2*time.Second)
	var rd struct {
		State      string `json:"state"`
		CreationID string `json:"creationId"`
	}
	_ = json.Unmarshal(rdyA.Payload, &rd)
	if rd.State != "ready" || rd.CreationID != "creation-draft-1" || rdyB.RoomID != df.id {
		t.Fatalf("unexpected draft.ready: A=%s B=%s", string(rdyA.Payload), string(rdyB.Payload))
	}
}