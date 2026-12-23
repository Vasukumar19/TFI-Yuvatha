package battle

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"tfi-yuvatha/backend/internal/questions"
)

// Engine owns the authoritative 1v1 quiz battle state machine.
// All state lives in Store (PostgreSQL in prod), so restarting the server
// mid-battle loses nothing.
type Engine struct {
	store    Store
	qRepo    questions.Repository
	clock    Clock
	cfg      Config
	onFinish SettlementHook
}

func NewEngine(store Store, qRepo questions.Repository, clock Clock, cfg Config, onFinish SettlementHook) *Engine {
	if clock == nil {
		clock = RealClock{}
	}
	return &Engine{
		store:    store,
		qRepo:    qRepo,
		clock:    clock,
		cfg:      cfg,
		onFinish: onFinish,
	}
}

func (e *Engine) CreateBattle(ctx context.Context, in CreateBattleInput) (*Battle, error) {
	if in.PlayerA.UserID == "" || in.PlayerB.UserID == "" {
		return nil, ErrNotPlayer
	}
	if in.PlayerA.UserID == in.PlayerB.UserID {
		return nil, ErrSamePlayer
	}
	if in.Mode == "" {
		in.Mode = "quiz_1v1"
	}

	now := e.clock.Now().UTC().Truncate(time.Millisecond)
	qs, err := e.qRepo.SelectForBattle(ctx, in.PlayerA.UserID, in.PlayerB.UserID, TotalRounds, now)
	if err != nil {
		return nil, err
	}

	battleID := newUUID()
	b := Battle{
		ID:           battleID,
		Mode:         in.Mode,
		IsRanked:     in.IsRanked && !in.IsBot,
		IsBot:        in.IsBot,
		State:        StateWaiting,
		CurrentRound: 0,
		TotalRounds:  TotalRounds,
		CreatedAt:    now,
	}
	players := [2]Player{
		{BattleID: battleID, UserID: in.PlayerA.UserID, Side: "A", HeroID: in.PlayerA.HeroID, AccountTypeSnapshot: in.PlayerA.AccountType},
		{BattleID: battleID, UserID: in.PlayerB.UserID, Side: "B", HeroID: in.PlayerB.HeroID, AccountTypeSnapshot: in.PlayerB.AccountType},
	}
	rounds := make([]Round, TotalRounds)
	for i := 0; i < TotalRounds; i++ {
		mult := 1
		if i == TotalRounds-1 {
			mult = 2 // Round 5 doubles Round 5 ONLY (max 250; match max 750)
		}
		rounds[i] = Round{
			BattleID:   battleID,
			RoundNo:    i + 1,
			Question:   qs[i],
			Multiplier: mult,
		}
	}

	st := BattleState{
		Battle:  b,
		Players: players,
		Rounds:  rounds,
		Answers: map[int]map[string]Answer{},
	}
	if err := e.store.CreateBattle(ctx, st, now); err != nil {
		return nil, err
	}
	return &b, nil
}

// StartCountdown transitions waiting -> countdown.
func (e *Engine) StartCountdown(ctx context.Context, battleID string) (*Battle, error) {
	now := e.clock.Now().UTC().Truncate(time.Millisecond)
	var out Battle
	err := e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		if IsTerminalState(st.Battle.State) {
			return ErrAlreadyFinished
		}
		if st.Battle.State != StateWaiting {
			return ErrWrongState
		}
		end := now.Add(e.cfg.CountdownDuration)
		st.Battle.State = StateCountdown
		st.Battle.PhaseEndsAt = &end
		if err := tx.SaveBattle(ctx, st.Battle); err != nil {
			return err
		}
		out = st.Battle
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// SubmitAnswer validates and records one immutable answer for the active round.
// Returns AnswerAck (never exposing correctness). If both players have now answered,
// it closes the round immediately and returns RoundReveal.
func (e *Engine) SubmitAnswer(ctx context.Context, battleID, userID string, roundNo int, option string) (*AnswerAck, *RoundReveal, error) {
	now := e.clock.Now().UTC().Truncate(time.Millisecond)
	var ack *AnswerAck
	var reveal *RoundReveal

	err := e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		pIdx := st.PlayerIndex(userID)
		if pIdx < 0 {
			return ErrNotPlayer
		}
		if IsTerminalState(st.Battle.State) {
			return ErrAlreadyFinished
		}
		if st.Battle.State != StateRoundActive {
			return ErrRoundClosed
		}
		if roundNo != st.Battle.CurrentRound {
			return ErrWrongRound
		}
		if st.Answers[roundNo] == nil {
			st.Answers[roundNo] = map[string]Answer{}
		}
		if _, exists := st.Answers[roundNo][userID]; exists {
			return ErrAlreadyAnswered
		}

		r := st.RoundByNo(roundNo)
		if r == nil || r.StartedAt == nil || r.ExpiresAt == nil {
			return ErrRoundClosed
		}

		grade, err := GradeAnswer(option, r.Question.CorrectOption, *r.StartedAt, *r.ExpiresAt, now, r.Multiplier)
		if err != nil {
			return err
		}

		ans := Answer{
			BattleID:      battleID,
			RoundNo:       roundNo,
			UserID:        userID,
			ChosenOption:  option,
			IsCorrect:     grade.IsCorrect,
			ResponseMs:    grade.ResponseMs,
			TimeLeftMs:    grade.TimeLeftMs,
			BasePoints:    grade.BasePoints,
			SpeedBonus:    grade.SpeedBonus,
			PointsAwarded: grade.PointsAwarded,
			ReceivedAt:    now,
		}
		if err := tx.InsertAnswer(ctx, ans); err != nil {
			return err
		}
		st.Answers[roundNo][userID] = ans

		ack = &AnswerAck{
			BattleID:   battleID,
			Round:      roundNo,
			Accepted:   true,
			ReceivedAt: now,
		}

		// Close round immediately once both players have answered.
		if len(st.Answers[roundNo]) == 2 {
			rev, err := e.revealActiveRoundLocked(ctx, st, tx, now)
			if err != nil {
				return err
			}
			reveal = rev
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return ack, reveal, nil
}

// Advance drives time-based state transitions purely from persisted DB state and clock.Now().
// Safe across server restarts and repeated calls.
func (e *Engine) Advance(ctx context.Context, battleID string) (state string, reveal *RoundReveal, result *Result, err error) {
	now := e.clock.Now().UTC().Truncate(time.Millisecond)
	var hookResult *Result
	var hookState BattleState

	err = e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		switch st.Battle.State {
		case StateWaiting:
			// Must be explicitly started via StartCountdown.
		case StateCountdown:
			if st.Battle.PhaseEndsAt != nil && !now.Before(*st.Battle.PhaseEndsAt) {
				if err := e.startRoundLocked(ctx, st, tx, 1, now); err != nil {
					return err
				}
			}
		case StateRoundActive:
			roundAnswers := st.Answers[st.Battle.CurrentRound]
			bothAnswered := len(roundAnswers) == 2
			expired := st.Battle.RoundExpiresAt != nil && !now.Before(*st.Battle.RoundExpiresAt)
			if bothAnswered || expired {
				rev, err := e.revealActiveRoundLocked(ctx, st, tx, now)
				if err != nil {
					return err
				}
				reveal = rev
			}
		case StateRoundReveal:
			if st.Battle.PhaseEndsAt != nil && !now.Before(*st.Battle.PhaseEndsAt) {
				switch st.Battle.CurrentRound {
				case 1:
					if err := e.startRoundLocked(ctx, st, tx, 2, now); err != nil {
						return err
					}
				case 2:
					if err := e.startRoundLocked(ctx, st, tx, 3, now); err != nil {
						return err
					}
				case 3:
					end := now.Add(e.cfg.IntervalDuration)
					st.Battle.State = StateInterval
					st.Battle.PhaseEndsAt = &end
					st.Battle.RoundStartedAt = nil
					st.Battle.RoundExpiresAt = nil
					if err := tx.SaveBattle(ctx, st.Battle); err != nil {
						return err
					}
				case 4:
					end := now.Add(e.cfg.ClimaxIntroDuration)
					st.Battle.State = StateClimaxIntro
					st.Battle.PhaseEndsAt = &end
					st.Battle.RoundStartedAt = nil
					st.Battle.RoundExpiresAt = nil
					if err := tx.SaveBattle(ctx, st.Battle); err != nil {
						return err
					}
				case 5:
					res, newlySettled, err := e.completeLocked(ctx, st, tx, now)
					if err != nil {
						return err
					}
					result = &res
					if newlySettled {
						cp := res
						hookResult = &cp
						hookState = *st
					}
				}
			}
		case StateInterval:
			// Fixes prototype bug: Interval ALWAYS advances to Round 4, NEVER skips to Round 5!
			if st.Battle.PhaseEndsAt != nil && !now.Before(*st.Battle.PhaseEndsAt) {
				if err := e.startRoundLocked(ctx, st, tx, 4, now); err != nil {
					return err
				}
			}
		case StateClimaxIntro:
			if st.Battle.PhaseEndsAt != nil && !now.Before(*st.Battle.PhaseEndsAt) {
				if err := e.startRoundLocked(ctx, st, tx, 5, now); err != nil {
					return err
				}
			}
		case StateCompleted, "finished", StateForfeited, StateCancelled:
			res := buildResult(st)
			result = &res
		}
		state = st.Battle.State
		return nil
	})
	if err != nil {
		return "", nil, nil, err
	}
	if hookResult != nil && e.onFinish != nil {
		if err := e.onFinish(ctx, *hookResult, hookState); err != nil {
			return state, reveal, result, err
		}
	}
	return state, reveal, result, nil
}

// FinishBattle idempotently settles a completed battle (or finalizes once Round 5 is revealed).
// Calling FinishBattle a second time returns the existing Result and does NOT invoke onFinish again.
func (e *Engine) FinishBattle(ctx context.Context, battleID string) (*Result, bool, error) {
	now := e.clock.Now().UTC().Truncate(time.Millisecond)
	var result Result
	var newlySettled bool
	var hookState BattleState

	err := e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		if IsTerminalState(st.Battle.State) && st.Battle.SettledAt != nil {
			result = buildResult(st)
			return nil
		}
		if st.Battle.CurrentRound < TotalRounds || st.Battle.State != StateRoundReveal {
			return ErrWrongState
		}
		res, fresh, err := e.completeLocked(ctx, st, tx, now)
		if err != nil {
			return err
		}
		result = res
		newlySettled = fresh
		if fresh {
			hookState = *st
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	if newlySettled && e.onFinish != nil {
		if err := e.onFinish(ctx, result, hookState); err != nil {
			return &result, true, err
		}
	}
	return &result, newlySettled, nil
}

func (e *Engine) Disconnect(ctx context.Context, battleID, userID string) (*time.Time, error) {
	now := e.clock.Now().UTC().Truncate(time.Millisecond)
	var grace *time.Time
	err := e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		pIdx := st.PlayerIndex(userID)
		if pIdx < 0 {
			return ErrNotPlayer
		}
		if IsTerminalState(st.Battle.State) {
			return ErrAlreadyFinished
		}
		// Keep original grace deadline if already disconnected (no deadline reset abuse).
		if st.Players[pIdx].DisconnectedAt == nil {
			t := now
			g := now.Add(e.cfg.ReconnectWindow)
			st.Players[pIdx].DisconnectedAt = &t
			st.Players[pIdx].GraceExpiresAt = &g
			if err := tx.SavePlayers(ctx, st.Players); err != nil {
				return err
			}
		}
		grace = st.Players[pIdx].GraceExpiresAt
		return nil
	})
	if err != nil {
		return nil, err
	}
	return grace, nil
}

func (e *Engine) Reconnect(ctx context.Context, battleID, userID string) error {
	return e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		pIdx := st.PlayerIndex(userID)
		if pIdx < 0 {
			return ErrNotPlayer
		}
		if IsTerminalState(st.Battle.State) {
			return ErrAlreadyFinished
		}
		if st.Players[pIdx].DisconnectedAt != nil {
			st.Players[pIdx].DisconnectedAt = nil
			st.Players[pIdx].GraceExpiresAt = nil
			return tx.SavePlayers(ctx, st.Players)
		}
		return nil
	})
}

func (e *Engine) ClaimWin(ctx context.Context, battleID, claimantID string) (*Result, error) {
	now := e.clock.Now().UTC().Truncate(time.Millisecond)
	var result Result
	var hookState BattleState
	var newlySettled bool

	err := e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		cIdx := st.PlayerIndex(claimantID)
		if cIdx < 0 {
			return ErrNotPlayer
		}
		if IsTerminalState(st.Battle.State) {
			return ErrAlreadyFinished
		}
		oppIdx := 1 - cIdx
		opp := st.Players[oppIdx]
		if opp.DisconnectedAt == nil || opp.GraceExpiresAt == nil {
			return ErrOpponentConnected
		}
		if now.Before(*opp.GraceExpiresAt) {
			return ErrGraceNotExpired
		}

		reason := ReasonForfeit
		winner := claimantID
		forfeiter := opp.UserID
		st.Battle.State = StateForfeited
		st.Battle.WinnerUserID = &winner
		st.Battle.ForfeitedByUserID = &forfeiter
		st.Battle.FinishReason = &reason
		st.Battle.FinishedAt = &now
		st.Battle.SettledAt = &now
		st.Battle.PhaseEndsAt = nil
		st.Battle.RoundStartedAt = nil
		st.Battle.RoundExpiresAt = nil

		if err := tx.SaveBattle(ctx, st.Battle); err != nil {
			return err
		}
		result = buildResult(st)
		if err := tx.SettleBattle(ctx, result, *st); err != nil {
			return err
		}
		newlySettled = true
		hookState = *st
		return nil
	})
	if err != nil {
		return nil, err
	}
	if newlySettled && e.onFinish != nil {
		if err := e.onFinish(ctx, result, hookState); err != nil {
			return &result, err
		}
	}
	return &result, nil
}

// GetSnapshot returns a player-safe snapshot that NEVER exposes CorrectOption before reveal.
func (e *Engine) GetSnapshot(ctx context.Context, battleID, viewerUserID string) (*Snapshot, error) {
	st, err := e.store.LoadBattle(ctx, battleID)
	if err != nil {
		return nil, err
	}
	pIdx := st.PlayerIndex(viewerUserID)
	if pIdx < 0 {
		return nil, ErrNotPlayer
	}
	oppIdx := 1 - pIdx
	now := e.clock.Now().UTC().Truncate(time.Millisecond)

	snap := &Snapshot{
		BattleID:    st.Battle.ID,
		State:       st.Battle.State,
		Round:       st.Battle.CurrentRound,
		TotalRounds: st.Battle.TotalRounds,
		Multiplier:  1,
		RoundStartedAt: st.Battle.RoundStartedAt,
		RoundExpiresAt: st.Battle.RoundExpiresAt,
		PhaseEndsAt:    st.Battle.PhaseEndsAt,
		OpponentDisconnectExpires: st.Players[oppIdx].GraceExpiresAt,
		Players: []PlayerResult{
			toPlayerResult(st.Players[0]),
			toPlayerResult(st.Players[1]),
		},
		ServerNow: now,
	}

	if r := st.RoundByNo(st.Battle.CurrentRound); r != nil {
		snap.Multiplier = r.Multiplier
		if st.Battle.State == StateRoundActive {
			pub := r.Question.Public()
			snap.ActiveQuestion = &pub
		}
		if r.RevealedAt != nil {
			rev := buildRoundReveal(st, r)
			snap.LastReveal = &rev
		}
	}
	if roundAnswers := st.Answers[st.Battle.CurrentRound]; roundAnswers != nil {
		_, snap.MyChoiceSubmitted = roundAnswers[viewerUserID]
		_, snap.RivalAnswered = roundAnswers[st.Players[oppIdx].UserID]
	}
	if IsTerminalState(st.Battle.State) {
		res := buildResult(st)
		snap.Result = &res
	}
	return snap, nil
}

func (e *Engine) startRoundLocked(ctx context.Context, st *BattleState, tx TxHandle, roundNo int, now time.Time) error {
	r := st.RoundByNo(roundNo)
	if r == nil {
		return ErrWrongRound
	}
	end := now.Add(e.cfg.RoundDuration)
	r.StartedAt = &now
	r.ExpiresAt = &end
	st.Battle.State = StateRoundActive
	st.Battle.CurrentRound = roundNo
	st.Battle.RoundStartedAt = &now
	st.Battle.RoundExpiresAt = &end
	st.Battle.PhaseEndsAt = nil
	if err := tx.SaveRound(ctx, *r); err != nil {
		return err
	}
	return tx.SaveBattle(ctx, st.Battle)
}

func (e *Engine) revealActiveRoundLocked(ctx context.Context, st *BattleState, tx TxHandle, now time.Time) (*RoundReveal, error) {
	r := st.RoundByNo(st.Battle.CurrentRound)
	if r == nil {
		return nil, ErrWrongRound
	}
	if r.RevealedAt != nil {
		rev := buildRoundReveal(st, r)
		return &rev, nil
	}

	roundAnswers := st.Answers[r.RoundNo]
	for i := range st.Players {
		ans, answered := roundAnswers[st.Players[i].UserID]
		if answered && ans.IsCorrect {
			st.Players[i].Score += ans.PointsAwarded
			st.Players[i].CorrectCount++
			st.Players[i].CorrectResponseMs += ans.ResponseMs
			st.Players[i].CurrentStreak++
		} else {
			st.Players[i].CurrentStreak = 0
		}
	}

	r.RevealedAt = &now
	phaseEnd := now.Add(e.cfg.RevealDuration)
	st.Battle.State = StateRoundReveal
	st.Battle.PhaseEndsAt = &phaseEnd

	if err := tx.SavePlayers(ctx, st.Players); err != nil {
		return nil, err
	}
	if err := tx.SaveRound(ctx, *r); err != nil {
		return nil, err
	}
	if err := tx.SaveBattle(ctx, st.Battle); err != nil {
		return nil, err
	}

	rev := buildRoundReveal(st, r)
	return &rev, nil
}

func (e *Engine) completeLocked(ctx context.Context, st *BattleState, tx TxHandle, now time.Time) (Result, bool, error) {
	if IsTerminalState(st.Battle.State) && st.Battle.SettledAt != nil {
		return buildResult(st), false, nil
	}
	winnerID, reason := DetermineWinner(st.Players[0], st.Players[1])
	st.Battle.State = StateCompleted
	st.Battle.WinnerUserID = winnerID
	st.Battle.FinishReason = &reason
	st.Battle.FinishedAt = &now
	st.Battle.SettledAt = &now
	st.Battle.PhaseEndsAt = nil
	st.Battle.RoundStartedAt = nil
	st.Battle.RoundExpiresAt = nil
	if err := tx.SaveBattle(ctx, st.Battle); err != nil {
		return Result{}, false, err
	}
	res := buildResult(st)
	if err := tx.SettleBattle(ctx, res, *st); err != nil {
		return Result{}, false, err
	}
	return res, true, nil
}

func buildRoundReveal(st *BattleState, r *Round) RoundReveal {
	ansMap := st.Answers[r.RoundNo]
	choices := [2]string{}
	players := make([]PlayerRoundReveal, 2)
	for i := 0; i < 2; i++ {
		p := st.Players[i]
		ans, ok := ansMap[p.UserID]
		pr := PlayerRoundReveal{
			UserID:        p.UserID,
			Multiplier:    r.Multiplier,
			NewTotalScore: p.Score,
			Streak:        p.CurrentStreak,
			Streak3:       p.CurrentStreak == 3,
		}
		if ok {
			pr.ChosenOption = ans.ChosenOption
			pr.IsCorrect = ans.IsCorrect
			pr.ResponseMs = ans.ResponseMs
			pr.TimeLeftMs = ans.TimeLeftMs
			pr.BasePoints = ans.BasePoints
			pr.SpeedBonus = ans.SpeedBonus
			pr.PointsAwarded = ans.PointsAwarded
			choices[i] = ans.ChosenOption
		}
		players[i] = pr
	}
	revAt := time.Time{}
	if r.RevealedAt != nil {
		revAt = *r.RevealedAt
	}
	return RoundReveal{
		BattleID:      st.Battle.ID,
		Round:         r.RoundNo,
		CorrectOption: r.Question.CorrectOption,
		SameChoice:    choices[0] != "" && choices[0] == choices[1],
		Players:       players,
		RevealedAt:    revAt,
	}
}

func buildResult(st *BattleState) Result {
	reason := ""
	if st.Battle.FinishReason != nil {
		reason = *st.Battle.FinishReason
	}
	finAt := time.Time{}
	if st.Battle.FinishedAt != nil {
		finAt = *st.Battle.FinishedAt
	}
	setAt := time.Time{}
	if st.Battle.SettledAt != nil {
		setAt = *st.Battle.SettledAt
	}
	return Result{
		BattleID:          st.Battle.ID,
		State:             st.Battle.State,
		WinnerUserID:      st.Battle.WinnerUserID,
		ForfeitedByUserID: st.Battle.ForfeitedByUserID,
		FinishReason:      reason,
		Players: []PlayerResult{
			toPlayerResult(st.Players[0]),
			toPlayerResult(st.Players[1]),
		},
		FinishedAt: finAt,
		SettledAt:  setAt,
	}
}

func toPlayerResult(p Player) PlayerResult {
	return PlayerResult{
		UserID:            p.UserID,
		Side:              p.Side,
		HeroID:            p.HeroID,
		Score:             p.Score,
		CorrectCount:      p.CorrectCount,
		CorrectResponseMs: p.CorrectResponseMs,
	}
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}