package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/matchmaking"
	"tfi-yuvatha/backend/internal/moderation"
)

const (
	wsReadLimit     = 32 * 1024
	wsWriteTimeout  = 5 * time.Second
	clientQueueSize = 64
	waitingIdleTTL  = 24 * time.Hour

	limitQueueJoinMax    = 6
	limitQueueJoinWindow = time.Minute
	limitAnswerMax       = 6
	limitAnswerWindow    = 5 * time.Second
	limitStickerMax       = 5
	limitStickerWindow    = 10 * time.Second
	limitChatBurstMax     = 1
	limitChatBurstWindow  = 2 * time.Second
	limitChatBattleMax    = 10
	limitChatBattleWindow = time.Hour
	limitInviteCreateMax = 10
	limitInviteWindow    = 10 * time.Minute
)

type Config struct {
	AllowedOrigins []string
	TickInterval   time.Duration
	TickWorkers    int
	PresenceTTL    time.Duration
	BotThinkMin    time.Duration
	BotThinkMax    time.Duration
	Clock          battle.Clock
	WSConnLimit    int
	BotStartLimit  int
	QueueIdlePoll  time.Duration
}

func (c *Config) applyDefaults() {
	if c.TickInterval <= 0 {
		c.TickInterval = 250 * time.Millisecond
	}
	if c.TickWorkers <= 0 {
		c.TickWorkers = 24
	}
	if c.PresenceTTL <= 0 {
		c.PresenceTTL = 30 * time.Second
	}
	if c.BotThinkMin < 0 {
		c.BotThinkMin = 0
	}
	// Default 3s-5s only when neither bound was configured; allows 0..10ms explicitly.
	if c.BotThinkMin == 0 && c.BotThinkMax == 0 {
		c.BotThinkMin = 3 * time.Second
		c.BotThinkMax = 5 * time.Second
	}
	if c.BotThinkMax < c.BotThinkMin {
		c.BotThinkMax = c.BotThinkMin
	}
	if c.Clock == nil {
		c.Clock = battle.RealClock{}
	}
	if c.WSConnLimit <= 0 {
		c.WSConnLimit = 60
	}
	if c.BotStartLimit <= 0 {
		c.BotStartLimit = 15
	}
}

type clientConn struct {
	connID         uint64
	user           auth.User
	conn           *websocket.Conn
	send           chan []byte
	activeBattleID string
	mu             sync.Mutex
	closed         bool
}

func (c *clientConn) enqueue(data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	select {
	case c.send <- data:
	default:
		// Slow client: drop frame rather than blocking the hub.
	}
}

func (c *clientConn) setBattle(id string) {
	c.mu.Lock()
	c.activeBattleID = id
	c.mu.Unlock()
}

func (c *clientConn) getBattle() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.activeBattleID
}

func (c *clientConn) closeSend() {
	c.mu.Lock()
	if !c.closed {
		c.closed = true
		close(c.send)
	}
	c.mu.Unlock()
}

type battleTrack struct {
	lastState       string
	lastRound       int
	revealSentRound int
	finishedSent    bool
	joined          map[string]bool
	nextDueAt       time.Time // zero means evaluate immediately
	inFlight        bool      // true while exactly one worker owns advancing this battle
	dirty           bool      // true if an external event updated DB state while inFlight
}

type ticketTrack struct {
	longWaitSent bool
	timeoutSent  bool
}

type Hub struct {
	engine   *battle.Engine
	queue    matchmaking.Queue
	invites  matchmaking.InviteStore
	meta     MetaStore
	presence PresenceStore
	limiter  auth.RateLimiter
	filter   *moderation.Filter
	cfg      Config
	logger   *slog.Logger

	mu            sync.Mutex
	clients       map[string]*clientConn
	nextConnID    uint64
	activeBattles map[string]*battleTrack
	activeDrafts  map[string]bool
	drafts        *DraftBridge
	onConnDelta   func(int64)
	tickets        map[string]*ticketTrack
	queueActive    bool
	lastQueueCheck time.Time

	wakeCh    chan struct{}
	workerSem chan struct{}
	stopCh    chan struct{}
	closeOnce sync.Once
	wg        sync.WaitGroup
	workerWG  sync.WaitGroup
}

func NewHub(
	engine *battle.Engine,
	queue matchmaking.Queue,
	invites matchmaking.InviteStore,
	meta MetaStore,
	presence PresenceStore,
	limiter auth.RateLimiter,
	cfg Config,
	logger *slog.Logger,
) *Hub {
	cfg.applyDefaults()
	if presence == nil {
		presence = NoopPresence{}
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Hub{
		engine:        engine,
		queue:         queue,
		invites:       invites,
		meta:          meta,
		presence:      presence,
		limiter:       limiter,
		cfg:           cfg,
		logger:        logger,
		clients:       map[string]*clientConn{},
		activeBattles: map[string]*battleTrack{},
		activeDrafts:  map[string]bool{},
		tickets:       map[string]*ticketTrack{},
		queueActive:   true, // check once at startup, then sleep until queue.join
		wakeCh:        make(chan struct{}, 1),
		workerSem:     make(chan struct{}, cfg.TickWorkers),
		stopCh:        make(chan struct{}),
	}
}

func (h *Hub) SetModerationFilter(f *moderation.Filter) {
	h.mu.Lock()
	h.filter = f
	h.mu.Unlock()
}

func (h *Hub) wake() {
	select {
	case h.wakeCh <- struct{}{}:
	default:
	}
}

func (h *Hub) Start(ctx context.Context) error {
	now := h.cfg.Clock.Now().UTC().Truncate(time.Millisecond)
	ids, err := h.engine.ListActiveBattleIDs(ctx)
	if err != nil {
		h.logger.Warn("could not preload active battles", "error", err.Error())
	} else {
		for _, id := range ids {
			st, loadErr := h.engine.LoadStateForServer(ctx, id)
			if loadErr != nil {
				continue
			}
			due := h.computeNextDueAt(st, now)
			h.mu.Lock()
			h.activeBattles[id] = &battleTrack{
				lastState: st.Battle.State,
				lastRound: st.Battle.CurrentRound,
				joined:    map[string]bool{},
				nextDueAt: due,
			}
			h.mu.Unlock()
		}
	}

	h.mu.Lock()
	db := h.drafts
	h.mu.Unlock()
	if db != nil && db.ListActive != nil {
		if dids, derr := db.ListActive(ctx); derr == nil {
			h.mu.Lock()
			for _, id := range dids {
				h.activeDrafts[id] = true
			}
			h.mu.Unlock()
		}
	}

	h.wg.Add(1)
	go h.loop()
	return nil
}

func (h *Hub) Close() {
	h.closeOnce.Do(func() {
		close(h.stopCh)
	})
	h.wg.Wait()
	h.workerWG.Wait()

	h.mu.Lock()
	conns := make([]*clientConn, 0, len(h.clients))
	for _, c := range h.clients {
		conns = append(conns, c)
	}
	h.clients = map[string]*clientConn{}
	h.mu.Unlock()

	for _, c := range conns {
		c.closeSend()
		_ = c.conn.Close(websocket.StatusGoingAway, "server shutting down")
	}
}

func (h *Hub) loop() {
	defer h.wg.Done()
	matchCadence := h.cfg.TickInterval
	if matchCadence > 250*time.Millisecond {
		matchCadence = 250 * time.Millisecond
	}
	nextMatchTick := time.Time{}

	timer := time.NewTimer(matchCadence)
	defer timer.Stop()

	for {
		now := h.cfg.Clock.Now().UTC().Truncate(time.Millisecond)
		wallNow := time.Now()
		if !wallNow.Before(nextMatchTick) {
			h.tickMatchmaking(context.Background(), now)
			h.tickDrafts(context.Background())
			nextMatchTick = wallNow.Add(matchCadence)
		}
		h.tickBattles(context.Background(), now, false, false)

		wait := h.nextWakeDelay(now, nextMatchTick)
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(wait)

		select {
		case <-h.stopCh:
			return
		case <-timer.C:
		case <-h.wakeCh:
		}
	}
}

func (h *Hub) nextWakeDelay(now, nextMatchTick time.Time) time.Duration {
	delay := time.Until(nextMatchTick)
	if delay <= 0 || delay > h.cfg.TickInterval {
		delay = h.cfg.TickInterval
	}

	h.mu.Lock()
	for _, tr := range h.activeBattles {
		if tr.inFlight {
			continue
		}
		if tr.nextDueAt.IsZero() {
			// Immediately due rooms waiting for a worker slot.
			delay = time.Millisecond
			break
		}
		d := tr.nextDueAt.Sub(now)
		if d <= 0 {
			delay = time.Millisecond
			break
		}
		if d < delay {
			delay = d
		}
	}
	h.mu.Unlock()

	if delay < time.Millisecond {
		delay = time.Millisecond
	}
	return delay
}

// TickOnce runs one deterministic synchronous cycle (exposed for testing).
func (h *Hub) TickOnce(ctx context.Context) {
	now := h.cfg.Clock.Now().UTC().Truncate(time.Millisecond)
	h.tickMatchmaking(ctx, now)
	h.tickBattles(ctx, now, true, true)
	h.tickDrafts(ctx)
}

func (h *Hub) computeNextDueAt(st *battle.BattleState, now time.Time) time.Time {
	if st == nil || battle.IsTerminalState(st.Battle.State) {
		return time.Time{}
	}
	switch st.Battle.State {
	case battle.StateWaiting:
		return now.Add(waitingIdleTTL)
	case battle.StateCountdown, battle.StateRoundReveal, battle.StateInterval, battle.StateClimaxIntro:
		if st.Battle.PhaseEndsAt != nil {
			return *st.Battle.PhaseEndsAt
		}
		return time.Time{}
	case battle.StateRoundActive:
		r := st.RoundByNo(st.Battle.CurrentRound)
		if r == nil {
			if st.Battle.RoundExpiresAt != nil {
				return *st.Battle.RoundExpiresAt
			}
			return time.Time{}
		}
		if len(st.Answers[r.RoundNo]) >= 2 {
			return time.Time{}
		}
		var due time.Time
		if r.ExpiresAt != nil {
			due = *r.ExpiresAt
		} else if st.Battle.RoundExpiresAt != nil {
			due = *st.Battle.RoundExpiresAt
		}
		if st.Battle.IsBot && r.StartedAt != nil {
			var botUserID string
			for _, p := range st.Players {
				if p.Side == "B" {
					botUserID = p.UserID
					break
				}
			}
			botAnswered := false
			if ansMap := st.Answers[r.RoundNo]; ansMap != nil && botUserID != "" {
				_, botAnswered = ansMap[botUserID]
			}
			if !botAnswered {
				botAt := r.StartedAt.Add(botThinkDuration(st.Battle.ID, r.RoundNo, h.cfg.BotThinkMin, h.cfg.BotThinkMax))
				if due.IsZero() || botAt.Before(due) {
					due = botAt
				}
			}
		}
		return due
	default:
		return time.Time{}
	}
}

func (h *Hub) markQueueActive() {
	h.mu.Lock()
	h.queueActive = true
	h.mu.Unlock()
	h.wake()
}

func (h *Hub) tickMatchmaking(ctx context.Context, now time.Time) {
	if h.queue == nil {
		return
	}
	h.mu.Lock()
	active := h.queueActive
	last := h.lastQueueCheck
	h.mu.Unlock()
	if !active && (h.cfg.QueueIdlePoll <= 0 || (!last.IsZero() && time.Since(last) < h.cfg.QueueIdlePoll)) {
		return
	}
	h.mu.Lock()
	h.lastQueueCheck = time.Now()
	h.mu.Unlock()
	for {
		pair, err := h.queue.TryMatch(ctx, matchmaking.ModeQuiz1v1, now)
		if err != nil {
			h.logger.Warn("matchmaking TryMatch failed", "error", err.Error())
			break
		}
		if pair == nil {
			break
		}
		h.mu.Lock()
		delete(h.tickets, pair.PlayerA.UserID)
		delete(h.tickets, pair.PlayerB.UserID)
		h.mu.Unlock()

		b, cardA, cardB, err := h.createMatchBattle(ctx, "quiz_1v1", pair.PlayerA.UserID, pair.PlayerA.HeroID, pair.PlayerB.UserID, pair.PlayerB.HeroID)
		if err != nil {
			h.logger.Error("createMatchBattle failed", "error", err.Error())
			// Re-queue whichever player still exists so a stale ticket never strands a live user.
			for _, cand := range []matchmaking.QueueEntry{pair.PlayerA, pair.PlayerB} {
				if _, mErr := h.meta.GetPlayerCard(ctx, cand.UserID, cand.HeroID); mErr == nil {
					if _, jErr := h.queue.Join(ctx, cand.Mode, cand.UserID, cand.HeroID, cand.JoinedAt); jErr == nil {
						h.mu.Lock()
						h.tickets[cand.UserID] = &ticketTrack{}
						h.queueActive = true
						h.mu.Unlock()
					}
				}
			}
			continue
		}
		h.notifyMatchFound(b.ID, "quiz_1v1", b.IsBot, b.IsRanked, cardA, cardB, now)
	}

	waiting, err := h.queue.ListWaiting(ctx, matchmaking.ModeQuiz1v1)
	if err != nil {
		return
	}
	present := make(map[string]bool, len(waiting))
	for _, entry := range waiting {
		present[entry.UserID] = true
		elapsed := int(now.Sub(entry.JoinedAt).Seconds())
		if elapsed < 0 {
			elapsed = 0
		}

		h.mu.Lock()
		tt := h.tickets[entry.UserID]
		if tt == nil {
			tt = &ticketTrack{}
			h.tickets[entry.UserID] = tt
		}
		sendLong := !tt.longWaitSent && now.Sub(entry.JoinedAt) >= matchmaking.LongWaitAfter
		sendTimeout := !tt.timeoutSent && now.Sub(entry.JoinedAt) >= matchmaking.QueueTimeout
		if sendLong {
			tt.longWaitSent = true
		}
		if sendTimeout {
			tt.timeoutSent = true
		}
		h.mu.Unlock()

		if sendLong {
			h.sendEvent(entry.UserID, "queue.status", "", "", map[string]any{
				"ticketCode": entry.TicketCode,
				"elapsedSec": elapsed,
				"state":      "long_wait",
			})
		}
		if sendTimeout {
			h.sendEvent(entry.UserID, "queue.timeout", "", "", map[string]any{
				"elapsedSec": elapsed,
				"actions":    []string{"invite", "practice", "bot_opt_in"},
			})
		}
	}

	h.mu.Lock()
	for uid := range h.tickets {
		if !present[uid] {
			delete(h.tickets, uid)
		}
	}
	if len(waiting) == 0 {
		h.queueActive = false
	}
	h.mu.Unlock()
}

type dueBattle struct {
	id  string
	due time.Time
}

// tickBattles dispatches only battles whose deadline has arrived to a bounded worker pool.
// Each room has an inFlight flag so two workers can never advance the same battle concurrently,
// and h.mu is never held across database calls.
func (h *Hub) tickBattles(ctx context.Context, now time.Time, wait bool, checkWaiting bool) {
	h.mu.Lock()
	due := make([]dueBattle, 0, len(h.activeBattles))
	for id, tr := range h.activeBattles {
		if tr.inFlight {
			continue
		}
		isDue := tr.nextDueAt.IsZero() || !now.Before(tr.nextDueAt)
		if !isDue && checkWaiting && tr.lastState == battle.StateWaiting {
			isDue = true
		}
		if isDue {
			due = append(due, dueBattle{id: id, due: tr.nextDueAt})
		}
	}
	h.mu.Unlock()

	if len(due) == 0 {
		return
	}
	// Oldest deadline first for FIFO fairness during simultaneous wave transitions.
	sort.Slice(due, func(i, j int) bool {
		return due[i].due.Before(due[j].due)
	})

	var batchWG sync.WaitGroup
	for _, item := range due {
		if wait {
			h.workerSem <- struct{}{}
		} else {
			select {
			case h.workerSem <- struct{}{}:
			default:
				// Pool saturated; leave remaining due rooms un-claimed for immediate retry when a worker frees up.
				return
			}
		}

		// Claim exclusive per-room ownership under a brief lock (no DB calls held).
		h.mu.Lock()
		tr := h.activeBattles[item.id]
		if tr == nil || tr.inFlight {
			h.mu.Unlock()
			<-h.workerSem
			continue
		}
		tr.inFlight = true
		tr.dirty = false
		h.mu.Unlock()

		batchWG.Add(1)
		h.workerWG.Add(1)
		battleID := item.id
		go func() {
			defer batchWG.Done()
			defer h.workerWG.Done()
			nextDue := now.Add(waitingIdleTTL)
			drop := false
			defer func() {
				h.mu.Lock()
				if cur := h.activeBattles[battleID]; cur != nil {
					if drop {
						delete(h.activeBattles, battleID)
					} else {
						cur.inFlight = false
						if cur.dirty {
							cur.dirty = false
							cur.nextDueAt = time.Time{}
						} else {
							cur.nextDueAt = nextDue
						}
					}
				}
				h.mu.Unlock()
				<-h.workerSem
				h.wake()
			}()

			nextDue, drop = h.processBattle(ctx, battleID, now)
		}()
	}
	if wait {
		batchWG.Wait()
	}
}

func (h *Hub) processBattle(ctx context.Context, id string, now time.Time) (time.Time, bool) {
	stBefore, err := h.engine.LoadStateForServer(ctx, id)
	if err != nil {
		return time.Time{}, true
	}

	if battle.IsTerminalState(stBefore.Battle.State) {
		return time.Time{}, true
	}

	// Opt-in bot plays cleanly through the exact same battle.Engine.SubmitAnswer path.
	if stBefore.Battle.IsBot && stBefore.Battle.State == battle.StateRoundActive {
		answered, revealed, stBotAfter := h.maybePlayBotTurn(ctx, stBefore, now)
		if revealed && stBotAfter != nil {
			return h.computeNextDueAt(stBotAfter, now), false
		}
		if answered && stBefore.Battle.RoundExpiresAt != nil && now.Before(*stBefore.Battle.RoundExpiresAt) {
			return *stBefore.Battle.RoundExpiresAt, false
		}
	}

	// Skip acquiring a FOR UPDATE transaction when the current phase is not due yet.
	switch stBefore.Battle.State {
	case battle.StateWaiting:
		return now.Add(waitingIdleTTL), false
	case battle.StateCountdown, battle.StateRoundReveal, battle.StateInterval, battle.StateClimaxIntro:
		if stBefore.Battle.PhaseEndsAt != nil && now.Before(*stBefore.Battle.PhaseEndsAt) {
			return *stBefore.Battle.PhaseEndsAt, false
		}
	case battle.StateRoundActive:
		both := len(stBefore.Answers[stBefore.Battle.CurrentRound]) >= 2
		expired := stBefore.Battle.RoundExpiresAt == nil || !now.Before(*stBefore.Battle.RoundExpiresAt)
		if !both && !expired {
			return h.computeNextDueAt(stBefore, now), false
		}
	}

	state, reveal, result, err := h.engine.Advance(ctx, id)
	if err != nil {
		h.logger.Warn("engine.Advance failed", "battleId", id, "error", err.Error())
		return now.Add(h.cfg.TickInterval), false
	}

	stAfter, err := h.engine.LoadStateForServer(ctx, id)
	if err != nil {
		return time.Time{}, true
	}

	h.mu.Lock()
	tr := h.activeBattles[id]
	if tr == nil {
		h.mu.Unlock()
		return time.Time{}, true
	}
	prevState, prevRound := tr.lastState, tr.lastRound
	shouldReveal := reveal != nil && tr.revealSentRound != reveal.Round
	if shouldReveal {
		tr.revealSentRound = reveal.Round
	}
	shouldFinish := result != nil && !tr.finishedSent
	if shouldFinish {
		tr.finishedSent = true
	}
	tr.lastState = state
	tr.lastRound = stAfter.Battle.CurrentRound
	h.mu.Unlock()

	sendNow := h.cfg.Clock.Now().UTC().Truncate(time.Millisecond)
	if shouldReveal {
		h.broadcastReveal(ctx, stAfter, reveal, sendNow)
	}
	if prevState != state || prevRound != stAfter.Battle.CurrentRound {
		h.broadcastTransition(ctx, stAfter, sendNow)
	}
	if shouldFinish {
		h.broadcastFinished(ctx, stAfter, result, sendNow)
		return time.Time{}, true
	}
	return h.computeNextDueAt(stAfter, sendNow), false
}

func (h *Hub) maybePlayBotTurn(ctx context.Context, st *battle.BattleState, now time.Time) (answered bool, revealed bool, stAfter *battle.BattleState) {
	r := st.RoundByNo(st.Battle.CurrentRound)
	if r == nil || r.StartedAt == nil {
		return false, false, nil
	}
	var botUserID, humanUserID string
	for _, p := range st.Players {
		if p.Side == "B" {
			botUserID = p.UserID
		} else {
			humanUserID = p.UserID
		}
	}
	if ansMap := st.Answers[r.RoundNo]; ansMap != nil {
		if _, done := ansMap[botUserID]; done {
			return false, false, nil
		}
	}

	delay := botThinkDuration(st.Battle.ID, r.RoundNo, h.cfg.BotThinkMin, h.cfg.BotThinkMax)
	if now.Before(r.StartedAt.Add(delay)) {
		return false, false, nil
	}

	choice := botChooseOption(st.Battle.ID, r.RoundNo, r.Question.CorrectOption)
	ack, reveal, err := h.engine.SubmitAnswer(ctx, st.Battle.ID, botUserID, r.RoundNo, choice)
	if err != nil {
		return false, false, nil
	}
	h.sendEvent(humanUserID, "battle.rival_answered", "", st.Battle.ID, map[string]any{
		"round":      ack.Round,
		"answeredAt": ack.ReceivedAt,
	})
	if reveal != nil {
		if after, lErr := h.engine.LoadStateForServer(ctx, st.Battle.ID); lErr == nil {
			if h.markRevealAndSchedule(after.Battle.ID, after.Battle.State, after.Battle.CurrentRound, reveal.Round, after.Battle.PhaseEndsAt) {
				h.broadcastReveal(ctx, after, reveal, now)
			}
			return true, true, after
		}
		return true, true, nil
	}
	return true, false, nil
}

func botThinkDuration(battleID string, roundNo int, minD, maxD time.Duration) time.Duration {
	if maxD <= minD {
		return minD
	}
	f := fnv.New32a()
	_, _ = fmt.Fprintf(f, "%s:%d:delay", battleID, roundNo)
	span := maxD - minD
	return minD + time.Duration(int64(f.Sum32())%int64(span+1))
}

func botChooseOption(battleID string, roundNo int, correct string) string {
	f := fnv.New32a()
	_, _ = fmt.Fprintf(f, "%s:%d:pick", battleID, roundNo)
	roll := f.Sum32() % 100
	if roll < 60 {
		return correct
	}
	options := []string{"A", "B", "C", "D"}
	wrong := make([]string, 0, 3)
	for _, o := range options {
		if o != correct {
			wrong = append(wrong, o)
		}
	}
	return wrong[int(roll)%len(wrong)]
}

func (h *Hub) isOriginAllowed(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	if slices.Contains(h.cfg.AllowedOrigins, origin) {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, r.Host) && (u.Scheme == "http" || u.Scheme == "https")
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request, user *auth.User) {
	if !h.isOriginAllowed(r) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":"FORBIDDEN_ORIGIN","message":"WebSocket origin is not allowed."}}`))
		return
	}

	wsConn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // Origin explicitly verified above.
	})
	if err != nil {
		h.logger.Warn("ws accept failed", "error", err.Error())
		return
	}
	wsConn.SetReadLimit(wsReadLimit)

	h.mu.Lock()
	h.nextConnID++
	client := &clientConn{
		connID: h.nextConnID,
		user:   *user,
		conn:   wsConn,
		send:   make(chan []byte, clientQueueSize),
	}
	prev := h.clients[user.ID]
	h.clients[user.ID] = client
	h.mu.Unlock()

	if prev != nil {
		// Notify old tab and close asynchronously WITHOUT blocking the new tab or triggering battle Disconnect!
		env := h.marshalEnvelope("error", "", "", ErrorPayload{
			Code:    ErrSessionReplaced,
			Message: "Session opened in another tab.",
		})
		prev.closeSend()
		go func(old *clientConn, frame []byte) {
			ctxW, cancelW := context.WithTimeout(context.Background(), time.Second)
			_ = old.conn.Write(ctxW, websocket.MessageText, frame)
			cancelW()
			_ = old.conn.Close(websocket.StatusCode(4001), ErrSessionReplaced)
		}(prev, env)
	}

	_ = h.presence.Touch(r.Context(), user.ID, h.cfg.PresenceTTL)
	if h.onConnDelta != nil {
		h.onConnDelta(1)
	}

	doneWrite := make(chan struct{})
	go func() {
		defer close(doneWrite)
		for data := range client.send {
			ctxW, cancelW := context.WithTimeout(context.Background(), wsWriteTimeout)
			err := client.conn.Write(ctxW, websocket.MessageText, data)
			cancelW()
			if err != nil {
				return
			}
		}
	}()

	defer func() {
		client.closeSend()
		_ = client.conn.Close(websocket.StatusNormalClosure, "")
		<-doneWrite
		h.unregister(client)
		if h.onConnDelta != nil {
			h.onConnDelta(-1)
		}
	}()

	for {
		msgType, data, err := client.conn.Read(r.Context())
		if err != nil {
			return
		}
		if msgType != websocket.MessageText {
			continue
		}
		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			h.sendErrorToClient(client, "", "", ErrInvalidPayload, "Invalid JSON frame.")
			continue
		}
		if !h.allow(r.Context(), "rl:wsmsg:"+client.user.ID, 40, 5*time.Second) {
			h.sendErrorToClient(client, env.EventID, env.RoomID, ErrRateLimited, "Too many WebSocket messages.")
			continue
		}
		h.handleEnvelope(r.Context(), client, env)
	}
}

func (h *Hub) unregister(c *clientConn) {
	h.mu.Lock()
	if h.clients[c.user.ID] != c {
		// Superseded by a newer tab; do NOT mark player disconnected.
		h.mu.Unlock()
		return
	}
	delete(h.clients, c.user.ID)
	h.mu.Unlock()

	ctx := context.Background()
	_ = h.presence.Clear(ctx, c.user.ID)

	battleID := c.getBattle()
	if battleID == "" {
		return
	}
	grace, err := h.engine.Disconnect(ctx, battleID, c.user.ID)
	if err != nil {
		return
	}
	st, err := h.engine.LoadStateForServer(ctx, battleID)
	if err != nil {
		return
	}
	oppID := otherPlayerID(st, c.user.ID)
	if oppID == "" {
		return
	}
	h.sendEvent(oppID, "battle.opponent_disconnected", "", battleID, map[string]any{
		"handle":         c.user.Handle,
		"lastSeenRound":  st.Battle.CurrentRound,
		"graceExpiresAt": grace,
		"serverNow":      h.cfg.Clock.Now().UTC().Truncate(time.Millisecond),
	})
}

func (h *Hub) trackBattle(battleID, state string, round int) {
	now := h.cfg.Clock.Now().UTC().Truncate(time.Millisecond)
	due := time.Time{}
	if state == battle.StateWaiting {
		due = now.Add(waitingIdleTTL)
	}
	h.mu.Lock()
	if _, exists := h.activeBattles[battleID]; !exists {
		h.activeBattles[battleID] = &battleTrack{
			lastState: state,
			lastRound: round,
			joined:    map[string]bool{},
			nextDueAt: due,
		}
	}
	h.mu.Unlock()
	if due.IsZero() {
		h.wake()
	}
}

func (h *Hub) scheduleBattle(battleID, state string, round int, phaseEndsAt *time.Time) {
	var due time.Time
	if phaseEndsAt != nil {
		due = *phaseEndsAt
	}
	h.mu.Lock()
	if tr := h.activeBattles[battleID]; tr != nil {
		tr.lastState = state
		tr.lastRound = round
		if tr.inFlight {
			tr.dirty = true
		} else {
			tr.nextDueAt = due
		}
	}
	h.mu.Unlock()
	h.wake()
}

func (h *Hub) dropBattleTrack(battleID string) {
	h.mu.Lock()
	delete(h.activeBattles, battleID)
	h.mu.Unlock()
}

func (h *Hub) markRevealAndSchedule(battleID, state string, round, revealRound int, phaseEndsAt *time.Time) bool {
	var due time.Time
	if phaseEndsAt != nil {
		due = *phaseEndsAt
	}
	shouldSend := false
	h.mu.Lock()
	if tr := h.activeBattles[battleID]; tr != nil {
		tr.lastState = state
		tr.lastRound = round
		if tr.revealSentRound != revealRound {
			tr.revealSentRound = revealRound
			shouldSend = true
		}
		if tr.inFlight {
			tr.dirty = true
		} else {
			tr.nextDueAt = due
		}
	} else {
		shouldSend = true
	}
	h.mu.Unlock()
	h.wake()
	return shouldSend
}

func (h *Hub) allow(ctx context.Context, key string, limit int, window time.Duration) bool {
	if h.limiter == nil {
		return true
	}
	ok, err := h.limiter.Allow(ctx, key, limit, window)
	if err != nil {
		h.logger.Warn("rate limiter error", "key", key, "error", err.Error())
		return true
	}
	return ok
}

func (h *Hub) marshalEnvelope(msgType, eventID, roomID string, payload any) []byte {
	raw, _ := json.Marshal(payload)
	b, _ := json.Marshal(Envelope{
		Type:    msgType,
		EventID: eventID,
		RoomID:  roomID,
		Payload: raw,
		TS:      h.cfg.Clock.Now().UTC().Format(time.RFC3339Nano),
	})
	return b
}

func (h *Hub) sendToClient(c *clientConn, msgType, eventID, roomID string, payload any) {
	c.enqueue(h.marshalEnvelope(msgType, eventID, roomID, payload))
}

func (h *Hub) sendErrorToClient(c *clientConn, eventID, roomID, code, message string) {
	h.sendToClient(c, "error", eventID, roomID, ErrorPayload{Code: code, Message: message})
}

func (h *Hub) sendEvent(userID, msgType, eventID, roomID string, payload any) {
	h.mu.Lock()
	c := h.clients[userID]
	h.mu.Unlock()
	if c != nil {
		c.enqueue(h.marshalEnvelope(msgType, eventID, roomID, payload))
	}
}

func otherPlayerID(st *battle.BattleState, userID string) string {
	for _, p := range st.Players {
		if p.UserID != userID {
			return p.UserID
		}
	}
	return ""
}

func mapBattleError(err error) (string, string) {
	switch {
	case errors.Is(err, battle.ErrBattleNotFound):
		return ErrBattleNotFound, "Battle not found."
	case errors.Is(err, battle.ErrNotPlayer):
		return ErrForbidden, "You are not a player in this battle."
	case errors.Is(err, battle.ErrRoundClosed), errors.Is(err, battle.ErrWrongRound), errors.Is(err, battle.ErrLateAnswer), errors.Is(err, battle.ErrAlreadyFinished):
		return ErrRoundClosed, err.Error()
	case errors.Is(err, battle.ErrAlreadyAnswered):
		return ErrAlreadyAnswered, "Answer already submitted for this round."
	case errors.Is(err, battle.ErrInvalidOption), errors.Is(err, battle.ErrWrongState):
		return ErrInvalidPayload, err.Error()
	case errors.Is(err, battle.ErrGraceNotExpired):
		return ErrGraceNotExpired, "Opponent still has time to reconnect."
	case errors.Is(err, battle.ErrOpponentConnected):
		return ErrOpponentOnline, "Opponent is still connected."
	case errors.Is(err, battle.ErrRematchDeclined):
		return ErrRematchDeclined, "Rematch was declined."
	case errors.Is(err, battle.ErrRematchNotAllowed):
		return ErrRematchDisallowed, err.Error()
	default:
		return ErrInternal, "Battle operation failed."
	}
}

func (h *Hub) SetConnDeltaHook(fn func(int64)) { h.mu.Lock(); h.onConnDelta = fn; h.mu.Unlock() }