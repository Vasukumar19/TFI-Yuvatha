package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/matchmaking"
)

func (h *Hub) handleEnvelope(ctx context.Context, c *clientConn, env Envelope) {
	switch env.Type {
	case "ping":
		_ = h.presence.Touch(ctx, c.user.ID, h.cfg.PresenceTTL)
		var pp struct {
			ClientSentAt *float64 `json:"clientSentAt,omitempty"`
		}
		if len(env.Payload) > 0 {
			_ = json.Unmarshal(env.Payload, &pp)
		}
		resp := map[string]any{
			"serverNow": h.cfg.Clock.Now().UTC().Truncate(time.Millisecond),
		}
		if pp.ClientSentAt != nil {
			resp["clientSentAt"] = *pp.ClientSentAt
		}
		h.sendToClient(c, "pong", env.EventID, "", resp)
	case "queue.join":
		h.handleQueueJoin(ctx, c, env)
	case "queue.cancel":
		h.handleQueueCancel(ctx, c, env)
	case "battle.join":
		h.handleBattleJoin(ctx, c, env)
	case "battle.ready":
		h.handleBattleReady(ctx, c, env)
	case "battle.answer":
		h.handleBattleAnswer(ctx, c, env)
	case "battle.sticker":
		h.handleBattleSticker(ctx, c, env)
	case "battle.claim_win":
		h.handleBattleClaimWin(ctx, c, env)
	case "battle.rematch":
		h.handleBattleRematch(ctx, c, env)
	case "draft.join":
		h.handleDraftJoin(ctx, c, env)
	case "draft.pick":
		h.handleDraftPick(ctx, c, env)
	default:
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrInvalidPayload, "Unsupported event type.")
	}
}

func (h *Hub) handleQueueJoin(ctx context.Context, c *clientConn, env Envelope) {
	if h.queue == nil {
		h.sendErrorToClient(c, env.EventID, "", ErrInternal, "Matchmaking unavailable.")
		return
	}
	if !h.allow(ctx, "rl:qjoin:"+c.user.ID, limitQueueJoinMax, limitQueueJoinWindow) {
		h.sendErrorToClient(c, env.EventID, "", ErrRateLimited, "Too many queue joins. Wait a moment.")
		return
	}
	var p QueueJoinPayload
	if len(env.Payload) > 0 {
		_ = json.Unmarshal(env.Payload, &p)
	}
	mode := p.Mode
	if mode == "" {
		mode = matchmaking.ModeQuiz1v1
	}
	if !matchmaking.IsValidMode(mode) {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "Invalid matchmaking mode.")
		return
	}
	card, err := h.meta.GetPlayerCard(ctx, c.user.ID, "")
	if err != nil || card.HeroID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrForbidden, "Pick a hero before entering matchmaking.")
		return
	}
	now := h.cfg.Clock.Now().UTC().Truncate(time.Millisecond)
	ticket, err := h.queue.Join(ctx, mode, c.user.ID, card.HeroID, now)
	if err != nil {
		if errors.Is(err, matchmaking.ErrAlreadyQueued) {
			h.sendErrorToClient(c, env.EventID, "", ErrAlreadyQueued, "Already in matchmaking queue.")
			return
		}
		h.sendErrorToClient(c, env.EventID, "", ErrInternal, "Could not join queue.")
		return
	}

	h.mu.Lock()
	h.tickets[c.user.ID] = &ticketTrack{}
	h.queueActive = true
	h.mu.Unlock()
	h.wake()

	h.sendToClient(c, "ack", env.EventID, "", map[string]any{
		"ticketCode": ticket.TicketCode,
		"timeoutSec": ticket.TimeoutSec,
	})
	h.sendToClient(c, "queue.status", "", "", map[string]any{
		"ticketCode": ticket.TicketCode,
		"elapsedSec": 0,
		"state":      "searching",
	})
}

func (h *Hub) handleQueueCancel(ctx context.Context, c *clientConn, env Envelope) {
	if h.queue != nil {
		_ = h.queue.Cancel(ctx, c.user.ID)
	}
	h.mu.Lock()
	delete(h.tickets, c.user.ID)
	h.mu.Unlock()
	h.sendToClient(c, "ack", env.EventID, "", map[string]any{"cancelled": true})
}

func (h *Hub) handleBattleJoin(ctx context.Context, c *clientConn, env Envelope) {
	if env.RoomID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "roomId is required.")
		return
	}
	st, err := h.engine.LoadStateForServer(ctx, env.RoomID)
	if err != nil {
		code, msg := mapBattleError(err)
		h.sendErrorToClient(c, env.EventID, env.RoomID, code, msg)
		return
	}
	pIdx := st.PlayerIndex(c.user.ID)
	if pIdx < 0 {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrForbidden, "You are not a player in this battle.")
		return
	}

	wasDisconnected := st.Players[pIdx].DisconnectedAt != nil
	if !battle.IsTerminalState(st.Battle.State) {
		_ = h.engine.Reconnect(ctx, env.RoomID, c.user.ID)
		c.setBattle(env.RoomID)
		h.trackBattle(env.RoomID, st.Battle.State, st.Battle.CurrentRound)
	}

	snap, err := h.buildSnapshot(ctx, env.RoomID, c.user.ID)
	if err != nil {
		code, msg := mapBattleError(err)
		h.sendErrorToClient(c, env.EventID, env.RoomID, code, msg)
		return
	}
	h.sendToClient(c, "ack", env.EventID, env.RoomID, map[string]any{"joined": true})
	h.sendToClient(c, "battle.snapshot", "", env.RoomID, snap)

	if wasDisconnected && !battle.IsTerminalState(st.Battle.State) {
		oppID := otherPlayerID(st, c.user.ID)
		if oppID != "" {
			h.sendEvent(oppID, "battle.opponent_reconnected", "", env.RoomID, map[string]any{
				"handle": c.user.Handle,
			})
		}
	}

	h.markJoinedAndMaybeStart(ctx, env.RoomID, c.user.ID, st.Battle.IsBot)
}

func (h *Hub) handleBattleReady(ctx context.Context, c *clientConn, env Envelope) {
	if env.RoomID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "roomId is required.")
		return
	}
	st, err := h.engine.LoadStateForServer(ctx, env.RoomID)
	if err != nil || st.PlayerIndex(c.user.ID) < 0 {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrForbidden, "Not a player in this battle.")
		return
	}
	h.sendToClient(c, "ack", env.EventID, env.RoomID, map[string]any{"ready": true})
	h.markJoinedAndMaybeStart(ctx, env.RoomID, c.user.ID, st.Battle.IsBot)
}

func (h *Hub) markJoinedAndMaybeStart(ctx context.Context, battleID, userID string, isBot bool) {
	h.mu.Lock()
	tr := h.activeBattles[battleID]
	if tr == nil {
		h.mu.Unlock()
		return
	}
	tr.joined[userID] = true
	ready := isBot || len(tr.joined) >= 2
	h.mu.Unlock()

	if !ready {
		return
	}
	b, err := h.engine.StartCountdown(ctx, battleID)
	if err != nil {
		return
	}
	h.scheduleBattle(battleID, b.State, b.CurrentRound, b.PhaseEndsAt)

	if st, err := h.engine.LoadStateForServer(ctx, battleID); err == nil {
		now := h.cfg.Clock.Now().UTC().Truncate(time.Millisecond)
		for _, p := range st.Players {
			h.sendEvent(p.UserID, "battle.countdown", "", battleID, map[string]any{
				"startsAt":  b.PhaseEndsAt,
				"serverNow": now,
			})
		}
	}
}

func (h *Hub) handleBattleAnswer(ctx context.Context, c *clientConn, env Envelope) {
	if env.RoomID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "roomId is required.")
		return
	}
	if !h.allow(ctx, "rl:ans:"+c.user.ID, limitAnswerMax, limitAnswerWindow) {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrRateLimited, "Slow down. Too many answer attempts.")
		return
	}
	var p AnswerPayload
	if err := json.Unmarshal(env.Payload, &p); err != nil {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrInvalidPayload, "Invalid answer payload.")
		return
	}
	p.Option = strings.ToUpper(strings.TrimSpace(p.Option))

	ack, reveal, err := h.engine.SubmitAnswer(ctx, env.RoomID, c.user.ID, p.Round, p.Option)
	if err != nil {
		code, msg := mapBattleError(err)
		h.sendErrorToClient(c, env.EventID, env.RoomID, code, msg)
		return
	}

	h.sendToClient(c, "ack", env.EventID, env.RoomID, ack)

	st, err := h.engine.LoadStateForServer(ctx, env.RoomID)
	if err != nil {
		return
	}
	oppID := otherPlayerID(st, c.user.ID)
	if oppID != "" {
		h.sendEvent(oppID, "battle.rival_answered", "", env.RoomID, map[string]any{
			"round":      ack.Round,
			"answeredAt": ack.ReceivedAt,
		})
	}
	if reveal != nil {
		if h.markRevealAndSchedule(st.Battle.ID, st.Battle.State, st.Battle.CurrentRound, reveal.Round, st.Battle.PhaseEndsAt) {
			h.broadcastReveal(ctx, st, reveal, h.cfg.Clock.Now().UTC().Truncate(time.Millisecond))
		}
	}
}

func (h *Hub) handleBattleSticker(ctx context.Context, c *clientConn, env Envelope) {
	if env.RoomID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "roomId is required.")
		return
	}
	if !h.allow(ctx, "rl:stk:"+c.user.ID, limitStickerMax, limitStickerWindow) {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrRateLimited, "Sticker cooldown active.")
		return
	}
	var p StickerPayload
	if err := json.Unmarshal(env.Payload, &p); err != nil {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrInvalidPayload, "Invalid sticker payload.")
		return
	}
	p.StickerID = strings.ToUpper(strings.TrimSpace(p.StickerID))
	if !IsValidSticker(p.StickerID) {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrInvalidPayload, "Unknown sticker.")
		return
	}
	st, err := h.engine.LoadStateForServer(ctx, env.RoomID)
	if err != nil || st.PlayerIndex(c.user.ID) < 0 {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrForbidden, "Not a player in this battle.")
		return
	}
	oppID := otherPlayerID(st, c.user.ID)
	if oppID != "" {
		h.sendEvent(oppID, "battle.sticker", "", env.RoomID, map[string]any{
			"senderHandle": c.user.Handle,
			"stickerId":    p.StickerID,
		})
	}
	h.sendToClient(c, "ack", env.EventID, env.RoomID, map[string]any{"stickerId": p.StickerID})
}

func (h *Hub) handleBattleClaimWin(ctx context.Context, c *clientConn, env Envelope) {
	if env.RoomID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "roomId is required.")
		return
	}
	res, err := h.engine.ClaimWin(ctx, env.RoomID, c.user.ID)
	if err != nil {
		code, msg := mapBattleError(err)
		h.sendErrorToClient(c, env.EventID, env.RoomID, code, msg)
		return
	}
	h.sendToClient(c, "ack", env.EventID, env.RoomID, map[string]any{"claimed": true})
	if st, lErr := h.engine.LoadStateForServer(ctx, env.RoomID); lErr == nil {
		h.broadcastFinished(ctx, st, res, h.cfg.Clock.Now().UTC().Truncate(time.Millisecond))
	}
	h.dropBattleTrack(env.RoomID)
}

func (h *Hub) handleBattleRematch(ctx context.Context, c *clientConn, env Envelope) {
	if env.RoomID == "" {
		h.sendErrorToClient(c, env.EventID, "", ErrInvalidPayload, "roomId is required.")
		return
	}
	var p RematchActionPayload
	if err := json.Unmarshal(env.Payload, &p); err != nil {
		h.sendErrorToClient(c, env.EventID, env.RoomID, ErrInvalidPayload, "Invalid rematch payload.")
		return
	}
	rs, err := h.engine.Rematch(ctx, env.RoomID, c.user.ID, p.Action)
	if err != nil {
		code, msg := mapBattleError(err)
		h.sendErrorToClient(c, env.EventID, env.RoomID, code, msg)
		return
	}
	h.sendToClient(c, "ack", env.EventID, env.RoomID, map[string]any{"action": p.Action})
	h.broadcastRematchState(rs)
}