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

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (r *PgRepository) UpsertQuestions(ctx context.Context, items []Question) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const catQ = `
		INSERT INTO question_categories (code, label)
		VALUES ($1, $2)
		ON CONFLICT (code) DO NOTHING
	`
	const q = `
		INSERT INTO questions (
			external_id, prompt, option_a, option_b, option_c, option_d, correct_option,
			film, category, subcategory, quiz_format, difficulty, difficulty_label,
			explanation, source_link, source_type, verification_status, copyright_note,
			is_test, status
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)
		ON CONFLICT (prompt, film) DO UPDATE SET
			external_id = COALESCE(EXCLUDED.external_id, questions.external_id),
			option_a = EXCLUDED.option_a,
			option_b = EXCLUDED.option_b,
			option_c = EXCLUDED.option_c,
			option_d = EXCLUDED.option_d,
			correct_option = EXCLUDED.correct_option,
			category = EXCLUDED.category,
			subcategory = COALESCE(EXCLUDED.subcategory, questions.subcategory),
			quiz_format = COALESCE(EXCLUDED.quiz_format, questions.quiz_format),
			difficulty = EXCLUDED.difficulty,
			difficulty_label = COALESCE(EXCLUDED.difficulty_label, questions.difficulty_label),
			explanation = COALESCE(EXCLUDED.explanation, questions.explanation),
			source_link = EXCLUDED.source_link,
			source_type = COALESCE(EXCLUDED.source_type, questions.source_type),
			verification_status = COALESCE(EXCLUDED.verification_status, questions.verification_status),
			copyright_note = COALESCE(EXCLUDED.copyright_note, questions.copyright_note),
			is_test = EXCLUDED.is_test,
			status = EXCLUDED.status
	`
	seenCats := map[string]bool{}
	n := 0
	for _, it := range items {
		if !seenCats[it.Category] {
			if _, err := tx.Exec(ctx, catQ, it.Category, FormatCategoryLabel(it.Category)); err != nil {
				return 0, err
			}
			seenCats[it.Category] = true
		}
		status := it.Status
		if status == "" {
			status = "active"
		}
		if _, err := tx.Exec(ctx, q,
			nullIfEmpty(it.ExternalID), it.Prompt, it.OptionA, it.OptionB, it.OptionC, it.OptionD,
			it.CorrectOption, it.Film, it.Category, nullIfEmpty(it.Subcategory), nullIfEmpty(it.QuizFormat),
			it.Difficulty, nullIfEmpty(it.DifficultyLabel), nullIfEmpty(it.Explanation),
			it.SourceLink, nullIfEmpty(it.SourceType), nullIfEmpty(it.VerificationStatus),
			nullIfEmpty(it.CopyrightNote), it.IsTest, status,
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
// Enforces at most ONE EXTREME question per battle.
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
		),
		ranked AS (
			SELECT
				q.id::text AS id, q.prompt, q.option_a, q.option_b, q.option_c, q.option_d,
				q.correct_option, q.film, q.category, q.difficulty,
				COALESCE(q.difficulty_label, '') AS diff_label,
				q.source_link, q.is_test,
				(h.seen_a + h.seen_b) AS seen_score, h.last_seen,
				ROW_NUMBER() OVER (
					PARTITION BY CASE WHEN q.difficulty_label = 'EXTREME' THEN 'EXTREME' ELSE 'NORMAL' END
					ORDER BY (h.seen_a + h.seen_b) ASC, h.last_seen ASC NULLS FIRST, RANDOM()
				) AS tier_rn
			FROM questions q
			JOIN history h ON h.id = q.id
		)
		SELECT
			id, prompt, option_a, option_b, option_c, option_d,
			correct_option, film, category, difficulty, diff_label, source_link, is_test
		FROM ranked
		WHERE diff_label <> 'EXTREME' OR tier_rn <= 1
		ORDER BY seen_score ASC, last_seen ASC NULLS FIRST, RANDOM()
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
			&q.CorrectOption, &q.Film, &q.Category, &q.Difficulty, &q.DifficultyLabel, &q.SourceLink, &q.IsTest,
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