package heroes

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgRepository struct {
	pool *pgxpool.Pool
}

func NewPgRepository(pool *pgxpool.Pool) *PgRepository {
	return &PgRepository{pool: pool}
}

func (r *PgRepository) List(ctx context.Context) ([]Hero, error) {
	const q = `
		SELECT
			h.id::text,
			h.slug,
			h.name,
			h.monogram,
			h.epithet,
			h.display_order,
			h.accent_color,
			h.cutout_url,
			h.oath_line,
			h.oath_movie,
			h.chant_line,
			h.chant_movie,
			COUNT(u.id) FILTER (WHERE u.status = 'active') AS fan_count
		FROM heroes h
		LEFT JOIN users u ON u.selected_hero_id = h.id
		WHERE h.active = TRUE
		GROUP BY h.id
		ORDER BY h.display_order ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Hero, 0, 10)
	for rows.Next() {
		var h Hero
		if err := rows.Scan(
			&h.ID, &h.Slug, &h.Name, &h.Monogram, &h.Epithet, &h.DisplayOrder, &h.AccentColor,
			&h.CutoutURL, &h.OathLine, &h.OathMovie, &h.ChantLine, &h.ChantMovie, &h.FanCount,
		); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (r *PgRepository) GetByID(ctx context.Context, id string) (*Hero, error) {
	const q = `
		SELECT
			h.id::text,
			h.slug,
			h.name,
			h.monogram,
			h.epithet,
			h.display_order,
			h.accent_color,
			h.cutout_url,
			h.oath_line,
			h.oath_movie,
			h.chant_line,
			h.chant_movie,
			(SELECT COUNT(*) FROM users u WHERE u.selected_hero_id = h.id AND u.status = 'active') AS fan_count
		FROM heroes h
		WHERE h.id::text = $1 AND h.active = TRUE
	`
	var h Hero
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&h.ID, &h.Slug, &h.Name, &h.Monogram, &h.Epithet, &h.DisplayOrder, &h.AccentColor,
		&h.CutoutURL, &h.OathLine, &h.OathMovie, &h.ChantLine, &h.ChantMovie, &h.FanCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &h, nil
}