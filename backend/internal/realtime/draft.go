package realtime

import (
	"context"
	"encoding/json"
	"time"
)

// DraftEventCallback bridges studio.Service into realtime.Hub without circular imports.
type DraftSnapshotFunc func(ctx context.Context, roomID, userID string) (payload any, playerA, playerB, state string, err error)
type DraftPickFunc func(ctx context.Context, roomID, userID string, turnIndex int, talentID string) (errCode, errMsg string, err error)
type DraftAdvanceFunc func(ctx context.Context, roomID string) (changed bool, state string, err error)
type DraftListActiveFunc func(ctx context.Context) ([]string, error)

type DraftBridge struct {
	Snapshot   DraftSnapshotFunc
	Pick       DraftPickFunc
	Advance    DraftAdvanceFunc
	ListActive DraftListActiveFunc
}

func (h *Hub) SetDraftBridge(b *DraftBridge) {
	h.mu.Lock()
	h.drafts = b
	h.mu.Unlock()
}

func (h *Hub) TrackDraft(roomID string) {
	if roomID == "" {
		return
	}
	h.mu.Lock()
	if h.activeDrafts == nil {
		h.activeDrafts = map[string]bool{}
	}
	h.activeDrafts[roomID] = true
	h.mu.Unlock()
	h.BroadcastDraftSnapshot(context.Background(), roomID)
}

func (h *Hub) BroadcastDraftSnapshot(ctx context.Context, roomID string) {
	h.mu.Lock()
	b := h.drafts
	h.mu.Unlock()
	if b == nil || b.Snapshot == nil {
		return
	}
	// Resolve participants using empty user first? Better: ask with "" or store participant IDs.
	_, pA, pB, state, err := b.Snapshot(ctx, roomID, "")
	if err != nil {
		return
	}
	if state == "picking" {
		h.mu.Lock()
		h.activeDrafts[roomID] = true
		h.mu.Unlock()
	} else if state == "ready" || state == "closed" || state == "cancelled" {
		h.mu.Lock()
		delete(h.activeDrafts, roomID)
		h.mu.Unlock()
	}
	for _, uid := range []string{pA, pB} {
		if uid == "" {
			continue
		}
		if snap, _, _, _, sErr := b.Snapshot(ctx, roomID, uid); sErr == nil {
			h.sendEvent(uid, "draft.snapshot", "", roomID, snap)
			if state == "ready" {
				h.sendEvent(uid, "draft.ready", "", roomID, snap)
			}
		}
	}
}

func (h *Hub) handleDraftJoin(ctx context.Context, c *clientConn, env Envelope) {
	if env.RoomID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "roomId is required.")
		return
	}
	h.mu.Lock()
	b := h.drafts
	h.mu.Unlock()
	if b == nil || b.Snapshot == nil {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrInternal, "Draft service unavailable.")
		return
	}
	snap, _, _, state, err := b.Snapshot(ctx, env.RoomID, c.user.ID)
	if err != nil {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrForbidden, err.Error())
		return
	}
	if state == "picking" {
		h.mu.Lock()
		if h.activeDrafts == nil {
			h.activeDrafts = map[string]bool{}
		}
		h.activeDrafts[env.RoomID] = true
		h.mu.Unlock()
	}
	h.sendToClient(c, "ack", env.EventID, env.RoomID, map[string]any{"joined": true})
	h.sendToClient(c, "draft.snapshot", "", env.RoomID, snap)
}

func (h *Hub) handleDraftPick(ctx context.Context, c *clientConn, env Envelope) {
	if env.RoomID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "roomId is required.")
		return
	}
	if !h.allow(ctx, "rl:dpick:"+c.user.ID, 12, 5*time.Second) {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrRateLimited, "Slow down.")
		return
	}
	h.mu.Lock()
	b := h.drafts
	h.mu.Unlock()
	if b == nil || b.Pick == nil {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrInternal, "Draft service unavailable.")
		return
	}
	var p struct {
		TurnIndex int    `json:"turnIndex"`
		TalentID  string `json:"talentId"`
	}
	if err := json.Unmarshal(env.Payload, &p); err != nil {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrInvalidPayload, "Invalid draft pick payload.")
		return
	}
	code, msg, err := b.Pick(ctx, env.RoomID, c.user.ID, p.TurnIndex, p.TalentID)
	if err != nil {
		if code == "" {
			code = ErrInvalidPayload
		}
		h.sendErrorToClient(c, env.EventID, env.RoomID, code, msg)
		return
	}
	h.sendToClient(c, "ack", env.EventID, env.RoomID, map[string]any{"picked": true})
	h.BroadcastDraftSnapshot(ctx, env.RoomID)
}

func (h *Hub) tickDrafts(ctx context.Context) {
	h.mu.Lock()
	b := h.drafts
	if b == nil || b.Advance == nil || len(h.activeDrafts) == 0 {
		h.mu.Unlock()
		return
	}
	ids := make([]string, 0, len(h.activeDrafts))
	for id := range h.activeDrafts {
		ids = append(ids, id)
	}
	h.mu.Unlock()

	for _, id := range ids {
		changed, state, err := b.Advance(ctx, id)
		if err != nil {
			continue
		}
		if changed {
			h.BroadcastDraftSnapshot(ctx, id)
		}
		if state != "picking" && state != "waiting" {
			h.mu.Lock()
			delete(h.activeDrafts, id)
			h.mu.Unlock()
		}
	}
}