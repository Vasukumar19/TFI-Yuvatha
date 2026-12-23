package battle

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/questions"
)

type PgTxSettler func(ctx context.Context, tx pgx.Tx, result Result, st BattleState) error

type PgStore struct {
	pool      *pgxpool.Pool
	txSettler PgTxSettler
}

func (s *PgStore) SetTxSettler(fn PgTxSettler) { s.txSettler = fn }

func NewPgStore(pool *pgxpool.Pool) *PgStore {
	return &PgStore{pool: pool}
}

func (s *PgStore) CreateBattle(ctx context.Context, st BattleState, seenAt time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO battles (
			id, mode, is_ranked, is_bot, state, current_round, total_rounds, created_at
		) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)
	`, st.Battle.ID, st.Battle.Mode, st.Battle.IsRanked, st.Battle.IsBot, st.Battle.State, st.Battle.CurrentRound, st.Battle.TotalRounds, st.Battle.CreatedAt)
	if err != nil {
		return err
	}

	for _, p := range st.Players {
		_, err = tx.Exec(ctx, `
			INSERT INTO battle_players (
				battle_id, user_id, side, hero_id, account_type_snapshot,
				score, correct_count, correct_response_ms, current_streak
			) VALUES ($1::uuid, $2::uuid, $3, $4::uuid, $5, 0, 0, 0, 0)
		`, p.BattleID, p.UserID, p.Side, p.HeroID, p.AccountTypeSnapshot)
		if err != nil {
			return err
		}
	}

	for _, r := range st.Rounds {
		_, err = tx.Exec(ctx, `
			INSERT INTO battle_rounds (battle_id, round_no, question_id, multiplier)
			VALUES ($1::uuid, $2, $3::uuid, $4)
		`, r.BattleID, r.RoundNo, r.Question.ID, r.Multiplier)
		if err != nil {
			return err
		}
		for _, p := range st.Players {
			// Skip question-history tracking for the shared bot user to prevent hot-row deadlocks under concurrent load.
			if st.Battle.IsBot && p.Side == "B" {
				continue
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO player_question_history (user_id, question_id, seen_at)
				VALUES ($1::uuid, $2::uuid, $3)
				ON CONFLICT (user_id, question_id) DO UPDATE SET seen_at = GREATEST(player_question_history.seen_at, EXCLUDED.seen_at)
			`, p.UserID, r.Question.ID, seenAt)
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit(ctx)
}

func (s *PgStore) LoadBattle(ctx context.Context, battleID string) (*BattleState, error) {
	return loadState(ctx, s.pool, battleID, false)
}

func (s *PgStore) WithLockedBattle(ctx context.Context, battleID string, fn func(st *BattleState, tx TxHandle) error) error {
	pgTx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = pgTx.Rollback(ctx) }()

	st, err := loadState(ctx, pgTx, battleID, true)
	if err != nil {
		return err
	}
	handle := &pgTxHandle{tx: pgTx, txSettler: s.txSettler}
	if err := fn(st, handle); err != nil {
		return err
	}
	return pgTx.Commit(ctx)
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func loadState(ctx context.Context, q querier, battleID string, forUpdate bool) (*BattleState, error) {
	lockClause := ""
	if forUpdate {
		lockClause = " FOR UPDATE"
	}
	var b Battle
	err := q.QueryRow(ctx, `
		SELECT
			id::text, mode, is_ranked, is_bot, state, current_round, total_rounds,
			round_started_at, round_expires_at, phase_ends_at,
			winner_user_id::text, forfeited_by_user_id::text, finish_reason,
			settled_at, created_at, finished_at, rematch_battle_id::text
		FROM battles
		WHERE id::text = $1`+lockClause, battleID).Scan(
		&b.ID, &b.Mode, &b.IsRanked, &b.IsBot, &b.State, &b.CurrentRound, &b.TotalRounds,
		&b.RoundStartedAt, &b.RoundExpiresAt, &b.PhaseEndsAt,
		&b.WinnerUserID, &b.ForfeitedByUserID, &b.FinishReason,
		&b.SettledAt, &b.CreatedAt, &b.FinishedAt, &b.RematchBattleID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBattleNotFound
	}
	if err != nil {
		return nil, err
	}

	pRows, err := q.Query(ctx, `
		SELECT
			battle_id::text, user_id::text, side, hero_id::text, account_type_snapshot,
			score, correct_count, correct_response_ms, current_streak,
			disconnected_at, grace_expires_at, rematch_accepted, rematch_declined
		FROM battle_players
		WHERE battle_id::text = $1
		ORDER BY side ASC`, battleID)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()

	var players [2]Player
	idx := 0
	for pRows.Next() {
		if idx >= 2 {
			break
		}
		var p Player
		if err := pRows.Scan(
			&p.BattleID, &p.UserID, &p.Side, &p.HeroID, &p.AccountTypeSnapshot,
			&p.Score, &p.CorrectCount, &p.CorrectResponseMs, &p.CurrentStreak,
			&p.DisconnectedAt, &p.GraceExpiresAt, &p.RematchAccepted, &p.RematchDeclined,
		); err != nil {
			return nil, err
		}
		players[idx] = p
		idx++
	}
	if err := pRows.Err(); err != nil {
		return nil, err
	}
	if idx != 2 {
		return nil, ErrBattleNotFound
	}

	rRows, err := q.Query(ctx, `
		SELECT
			br.battle_id::text, br.round_no, br.multiplier, br.started_at, br.expires_at, br.revealed_at,
			qq.id::text, qq.prompt, qq.option_a, qq.option_b, qq.option_c, qq.option_d,
			qq.correct_option, qq.film, qq.category, qq.difficulty, qq.source_link, qq.is_test
		FROM battle_rounds br
		JOIN questions qq ON qq.id = br.question_id
		WHERE br.battle_id::text = $1
		ORDER BY br.round_no ASC`, battleID)
	if err != nil {
		return nil, err
	}
	defer rRows.Close()

	rounds := make([]Round, 0, TotalRounds)
	for rRows.Next() {
		var r Round
		var qq questions.Question
		if err := rRows.Scan(
			&r.BattleID, &r.RoundNo, &r.Multiplier, &r.StartedAt, &r.ExpiresAt, &r.RevealedAt,
			&qq.ID, &qq.Prompt, &qq.OptionA, &qq.OptionB, &qq.OptionC, &qq.OptionD,
			&qq.CorrectOption, &qq.Film, &qq.Category, &qq.Difficulty, &qq.SourceLink, &qq.IsTest,
		); err != nil {
			return nil, err
		}
		r.Question = qq
		rounds = append(rounds, r)
	}
	if err := rRows.Err(); err != nil {
		return nil, err
	}

	aRows, err := q.Query(ctx, `
		SELECT
			battle_id::text, round_no, user_id::text, chosen_option, is_correct,
			response_ms, time_left_ms, base_points, speed_bonus, points_awarded, received_at
		FROM battle_answers
		WHERE battle_id::text = $1`, battleID)
	if err != nil {
		return nil, err
	}
	defer aRows.Close()

	answers := map[int]map[string]Answer{}
	for aRows.Next() {
		var a Answer
		if err := aRows.Scan(
			&a.BattleID, &a.RoundNo, &a.UserID, &a.ChosenOption, &a.IsCorrect,
			&a.ResponseMs, &a.TimeLeftMs, &a.BasePoints, &a.SpeedBonus, &a.PointsAwarded, &a.ReceivedAt,
		); err != nil {
			return nil, err
		}
		if answers[a.RoundNo] == nil {
			answers[a.RoundNo] = map[string]Answer{}
		}
		answers[a.RoundNo][a.UserID] = a
	}
	if err := aRows.Err(); err != nil {
		return nil, err
	}

	return &BattleState{Battle: b, Players: players, Rounds: rounds, Answers: answers}, nil
}

type pgTxHandle struct {
	tx        pgx.Tx
	txSettler PgTxSettler
}

func (h *pgTxHandle) SettleBattle(ctx context.Context, result Result, st BattleState) error {
	if h.txSettler == nil {
		return nil
	}
	return h.txSettler(ctx, h.tx, result, st)
}

func (h *pgTxHandle) SaveBattle(ctx context.Context, b Battle) error {
	_, err := h.tx.Exec(ctx, `
		UPDATE battles SET
			state = $2,
			current_round = $3,
			round_started_at = $4,
			round_expires_at = $5,
			phase_ends_at = $6,
			winner_user_id = $7::uuid,
			forfeited_by_user_id = $8::uuid,
			finish_reason = $9,
			settled_at = $10,
			finished_at = $11,
			rematch_battle_id = $12::uuid
		WHERE id::text = $1
	`, b.ID, b.State, b.CurrentRound, b.RoundStartedAt, b.RoundExpiresAt, b.PhaseEndsAt,
		b.WinnerUserID, b.ForfeitedByUserID, b.FinishReason, b.SettledAt, b.FinishedAt, b.RematchBattleID)
	return err
}

func (h *pgTxHandle) SavePlayers(ctx context.Context, players [2]Player) error {
	for _, p := range players {
		_, err := h.tx.Exec(ctx, `
			UPDATE battle_players SET
				score = $3,
				correct_count = $4,
				correct_response_ms = $5,
				current_streak = $6,
				disconnected_at = $7,
				grace_expires_at = $8,
				rematch_accepted = $9,
				rematch_declined = $10
			WHERE battle_id::text = $1 AND user_id::text = $2
		`, p.BattleID, p.UserID, p.Score, p.CorrectCount, p.CorrectResponseMs, p.CurrentStreak,
			p.DisconnectedAt, p.GraceExpiresAt, p.RematchAccepted, p.RematchDeclined)
		if err != nil {
			return err
		}
	}
	return nil
}

func (h *pgTxHandle) SaveRound(ctx context.Context, r Round) error {
	_, err := h.tx.Exec(ctx, `
		UPDATE battle_rounds SET
			started_at = $3,
			expires_at = $4,
			revealed_at = $5
		WHERE battle_id::text = $1 AND round_no = $2
	`, r.BattleID, r.RoundNo, r.StartedAt, r.ExpiresAt, r.RevealedAt)
	return err
}

func (h *pgTxHandle) InsertAnswer(ctx context.Context, a Answer) error {
	_, err := h.tx.Exec(ctx, `
		INSERT INTO battle_answers (
			battle_id, round_no, user_id, chosen_option, is_correct,
			response_ms, time_left_ms, base_points, speed_bonus, points_awarded, received_at
		) VALUES ($1::uuid, $2, $3::uuid, $4, $5, $6, $7, $8, $9, $10, $11)
	`, a.BattleID, a.RoundNo, a.UserID, a.ChosenOption, a.IsCorrect,
		a.ResponseMs, a.TimeLeftMs, a.BasePoints, a.SpeedBonus, a.PointsAwarded, a.ReceivedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrAlreadyAnswered
	}
	return err
}
func (s *PgStore) ListActiveBattleIDs(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text FROM battles
		WHERE state NOT IN ('completed', 'finished', 'forfeited', 'cancelled')
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}