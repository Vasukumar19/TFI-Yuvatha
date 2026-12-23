package questions

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PgRepository struct {
	pool *pgxpool.Pool
}

func NewPgRepository(pool *pgxpool.Pool) *PgRepository {
	return &PgRepository{pool: pool}
}

func (r *PgRepository) UpsertQuestions(ctx context.Context, items []Question) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const q = `
		INSERT INTO questions (prompt, option_a, option_b, option_c, option_d, correct_option, film, category, difficulty, source_link, is_test, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'active')
		ON CONFLICT (prompt, film) DO UPDATE SET
			option_a = EXCLUDED.option_a,
			option_b = EXCLUDED.option_b,
			option_c = EXCLUDED.option_c,
			option_d = EXCLUDED.option_d,
			correct_option = EXCLUDED.correct_option,
			category = EXCLUDED.category,
			difficulty = EXCLUDED.difficulty,
			source_link = EXCLUDED.source_link,
			is_test = EXCLUDED.is_test,
			status = 'active'
	`
	n := 0
	for _, it := range items {
		if _, err := tx.Exec(ctx, q,
			it.Prompt, it.OptionA, it.OptionB, it.OptionC, it.OptionD,
			it.CorrectOption, it.Film, it.Category, it.Difficulty, it.SourceLink, it.IsTest,
		); err != nil {
			return 0, err
		}
		n++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// SelectForBattle picks `count` unique active questions preferring rows seen by
// neither player in the last 30 days, falling back to least-recently-seen.
func (r *PgRepository) SelectForBattle(ctx context.Context, playerAID, playerBID string, count int, now time.Time) ([]Question, error) {
	cutoff := now.Add(-NoRepeatWindow)
	const query = `
		WITH history AS (
			SELECT
				q.id,
				MAX(CASE WHEN pqh.user_id::text = $1 AND pqh.seen_at >= $3 THEN 1 ELSE 0 END) AS seen_a,
				MAX(CASE WHEN $2 <> '' AND pqh.user_id::text = $2 AND pqh.seen_at >= $3 THEN 1 ELSE 0 END) AS seen_b,
				MAX(CASE WHEN pqh.user_id::text = $1 OR ($2 <> '' AND pqh.user_id::text = $2) THEN pqh.seen_at ELSE NULL END) AS last_seen
			FROM questions q
			LEFT JOIN player_question_history pqh ON pqh.question_id = q.id
			WHERE q.status = 'active'
			GROUP BY q.id
		)
		SELECT
			q.id::text, q.prompt, q.option_a, q.option_b, q.option_c, q.option_d,
			q.correct_option, q.film, q.category, q.difficulty, q.source_link, q.is_test
		FROM questions q
		JOIN history h ON h.id = q.id
		ORDER BY (h.seen_a + h.seen_b) ASC, h.last_seen ASC NULLS FIRST, RANDOM()
		LIMIT $4
	`
	rows, err := r.pool.Query(ctx, query, playerAID, playerBID, cutoff, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Question, 0, count)
	for rows.Next() {
		var q Question
		if err := rows.Scan(
			&q.ID, &q.Prompt, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD,
			&q.CorrectOption, &q.Film, &q.Category, &q.Difficulty, &q.SourceLink, &q.IsTest,
		); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) < count {
		return nil, ErrNotEnoughQuestions
	}
	return out, nil
}