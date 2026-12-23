package moderation

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// LoadFromDB loads active blocklist_terms rows into the filter.
func (f *Filter) LoadFromDB(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	if pool == nil {
		return 0, nil
	}
	rows, err := pool.Query(ctx, `
		SELECT term, category, match_mode
		FROM blocklist_terms
		WHERE active = TRUE
	`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var term, category, mode string
		if err := rows.Scan(&term, &category, &mode); err != nil {
			return count, err
		}
		f.AddTerm(term, category, mode)
		count++
	}
	return count, rows.Err()
}