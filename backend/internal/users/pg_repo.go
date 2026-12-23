package users

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/auth"
)

type PgRepository struct {
	pool *pgxpool.Pool
}

func NewPgRepository(pool *pgxpool.Pool) *PgRepository {
	return &PgRepository{pool: pool}
}

func (r *PgRepository) GetProfile(ctx context.Context, userID string, now time.Time) (*Profile, error) {
	var p Profile
	var heroID, heroSlug, heroName, heroMono, heroEpithet *string
	var heroOrder *int
	var heroOath, heroOathMovie *string

	err := r.pool.QueryRow(ctx, `
		SELECT
			u.id::text, u.handle, u.avatar_key, u.account_type, u.role, u.hero_changed_at,
			u.xp, u.daily_streak,
			h.id::text, h.slug, h.name, h.monogram, h.epithet, h.display_order, h.oath_line, h.oath_movie
		FROM users u
		LEFT JOIN heroes h ON h.id = u.selected_hero_id
		WHERE u.id::text = $1
	`, userID).Scan(
		&p.ID, &p.Handle, &p.AvatarKey, &p.AccountType, &p.Role, &p.HeroChangedAt,
		&p.XP, &p.DailyStreak,
		&heroID, &heroSlug, &heroName, &heroMono, &heroEpithet, &heroOrder, &heroOath, &heroOathMovie,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if heroID != nil {
		p.SelectedHero = &HeroSummary{
			ID: *heroID, Slug: *heroSlug, Name: *heroName, Monogram: *heroMono,
			Epithet: *heroEpithet, DisplayOrder: *heroOrder, OathLine: heroOath, OathMovie: heroOathMovie,
		}
	}

	var totalPoints, totalCorrect, totalAnswered int
	_ = r.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(points), 0),
			COALESCE(SUM(correct_count), 0),
			COALESCE(SUM(answered_count), 0)
		FROM score_ledger
		WHERE user_id::text = $1 AND counts_for_player_rank = TRUE
	`, userID).Scan(&totalPoints, &totalCorrect, &totalAnswered)

	var battlesCount, winsCount int
	_ = r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE b.state IN ('completed', 'finished', 'forfeited')),
			COUNT(*) FILTER (WHERE b.winner_user_id::text = $1)
		FROM battle_players bp
		JOIN battles b ON b.id = bp.battle_id
		WHERE bp.user_id::text = $1
	`, userID).Scan(&battlesCount, &winsCount)

	acc := 0
	if totalAnswered > 0 {
		acc = (totalCorrect * 100) / totalAnswered
	}
	p.Stats = Stats{Battles: battlesCount, Wins: winsCount, AccuracyPct: acc, Points: totalPoints}
	p.Level = ComputeLevel(p.XP)
	p.LoyaltyTier = ComputeLoyaltyTier(totalPoints)
	p.CountsForPublicRankings = p.AccountType == auth.AccountTypeSaved
	p.CanPublishPublic = p.AccountType == auth.AccountTypeSaved
	p.CanChangeHero, p.HeroChangeAvailableAt = CanChangeHero(p.HeroChangedAt, now)

	rows, err := r.pool.Query(ctx, `
		SELECT b.code, b.label, b.icon, ub.earned_at
		FROM badges b
		LEFT JOIN user_badges ub ON ub.badge_code = b.code AND ub.user_id::text = $1
		ORDER BY b.code ASC
	`, userID)
	if err == nil {
		defer rows.Close()
		p.Badges = make([]Badge, 0, 3)
		for rows.Next() {
			var badge Badge
			if scanErr := rows.Scan(&badge.Code, &badge.Label, &badge.Icon, &badge.EarnedAt); scanErr == nil {
				badge.Earned = badge.EarnedAt != nil
				p.Badges = append(p.Badges, badge)
			}
		}
	} else {
		p.Badges = []Badge{}
	}
	p.RecentBattles = []HistoryStub{}
	hRows, hErr := r.pool.Query(ctx, `
		SELECT
			b.id::text, uo.handle, hop.name, me.score, op.score,
			COALESCE(b.finish_reason, 'completed'), b.winner_user_id::text
		FROM battle_players me
		JOIN battles b ON b.id = me.battle_id
		JOIN battle_players op ON op.battle_id = b.id AND op.user_id <> me.user_id
		JOIN users uo ON uo.id = op.user_id
		JOIN heroes hop ON hop.id = op.hero_id
		WHERE me.user_id::text = $1
		  AND b.state IN ('completed', 'finished', 'forfeited')
		ORDER BY b.finished_at DESC NULLS LAST, b.id DESC
		LIMIT 5
	`, userID)
	if hErr == nil {
		defer hRows.Close()
		for hRows.Next() {
			var s HistoryStub
			var reason string
			var winnerID *string
			if scanErr := hRows.Scan(&s.BattleID, &s.Opponent, &s.OpponentHero, &s.MyScore, &s.OpponentScore, &reason, &winnerID); scanErr == nil {
				switch {
				case winnerID == nil:
					s.Outcome = "DRAW"
				case *winnerID == userID && reason == "forfeit":
					s.Outcome = "FORFEIT_WIN"
				case *winnerID == userID:
					s.Outcome = "WIN"
				case reason == "forfeit":
					s.Outcome = "FORFEIT_LOSS"
				default:
					s.Outcome = "LOSS"
				}
				p.RecentBattles = append(p.RecentBattles, s)
			}
		}
	}
	return &p, nil
}

func (r *PgRepository) UpdateProfile(ctx context.Context, userID string, handle *string, avatarKey *string) error {
	if handle != nil && avatarKey != nil {
		_, err := r.pool.Exec(ctx, `
			UPDATE users SET handle = $2, handle_lower = $3, avatar_key = $4, updated_at = NOW()
			WHERE id::text = $1
		`, userID, *handle, strings.ToLower(*handle), *avatarKey)
		return mapPgErr(err)
	}
	if handle != nil {
		_, err := r.pool.Exec(ctx, `
			UPDATE users SET handle = $2, handle_lower = $3, updated_at = NOW()
			WHERE id::text = $1
		`, userID, *handle, strings.ToLower(*handle))
		return mapPgErr(err)
	}
	if avatarKey != nil {
		_, err := r.pool.Exec(ctx, `
			UPDATE users SET avatar_key = $2, updated_at = NOW()
			WHERE id::text = $1
		`, userID, *avatarKey)
		return err
	}
	return nil
}

func (r *PgRepository) ChangeHero(ctx context.Context, userID, heroID string, now time.Time) (*time.Time, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var heroExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM heroes WHERE id::text = $1 AND active = TRUE)`, heroID).Scan(&heroExists); err != nil {
		return nil, err
	}
	if !heroExists {
		return nil, ErrInvalidHero
	}

	var currentHeroID *string
	var changedAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT selected_hero_id::text, hero_changed_at FROM users WHERE id::text = $1 FOR UPDATE
	`, userID).Scan(&currentHeroID, &changedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	// Selecting the already-active hero is an idempotent no-op.
	if currentHeroID != nil && *currentHeroID == heroID {
		return nil, tx.Commit(ctx)
	}

	allowed, nextAvail := CanChangeHero(changedAt, now)
	if !allowed {
		return nextAvail, ErrHeroCooldown
	}

	if _, err := tx.Exec(ctx, `
		UPDATE users SET selected_hero_id = $2::uuid, hero_changed_at = $3, updated_at = $3
		WHERE id::text = $1
	`, userID, heroID, now); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}

func mapPgErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrHandleTaken
	}
	return err
}
// DeleteAccount permanently removes personal credentials/links and anonymizes the users row
// while keeping append-only score_ledger and past battle foreign keys intact.
func (r *PgRepository) DeleteAccount(ctx context.Context, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1::uuid AND status <> 'deleted')`, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	_, _ = tx.Exec(ctx, `DELETE FROM oauth_accounts WHERE user_id = $1::uuid`, userID)
	_, _ = tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1::uuid`, userID)
	_, _ = tx.Exec(ctx, `DELETE FROM notifications WHERE user_id = $1::uuid`, userID)
	_, _ = tx.Exec(ctx, `DELETE FROM friend_invites WHERE host_user_id = $1::uuid`, userID)
	_, _ = tx.Exec(ctx, `DELETE FROM match_invites WHERE host_user_id = $1::uuid AND status = 'pending'`, userID)
	_, _ = tx.Exec(ctx, `DELETE FROM friendships WHERE user_low_id = $1::uuid OR user_high_id = $1::uuid`, userID)
	_, _ = tx.Exec(ctx, `DELETE FROM daily_attempts WHERE user_id = $1::uuid`, userID)
	_, err = tx.Exec(ctx, `
		UPDATE users
		SET handle = 'deleted_' || LEFT(id::text, 8),
		    handle_lower = 'deleted_' || LEFT(id::text, 8),
		    avatar_key = 'popcorn_watcher',
		    account_type = 'guest',
		    role = 'user',
		    status = 'deleted',
		    xp = 0,
		    dialogue_correct_streak = 0,
		    daily_streak = 0,
		    loss_streak = 0,
		    updated_at = NOW()
		WHERE id = $1::uuid
	`, userID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}