package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgRepository struct {
	pool *pgxpool.Pool
}

func NewPgRepository(pool *pgxpool.Pool) *PgRepository {
	return &PgRepository{pool: pool}
}

func (r *PgRepository) HeroExists(ctx context.Context, heroID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM heroes WHERE id::text = $1 AND active = TRUE)`, heroID).Scan(&ok)
	return ok, err
}

func (r *PgRepository) CreateGuestUserAndSession(
	ctx context.Context,
	handle, heroID string,
	tokenHash []byte,
	userAgent string,
	expiresAt, now time.Time,
) (*User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var u User
	err = tx.QueryRow(ctx, `
		INSERT INTO users (handle, handle_lower, selected_hero_id, hero_changed_at, account_type, role, status, created_at, updated_at)
		VALUES ($1, $2, $3::uuid, $4, 'guest', 'user', 'active', $4, $4)
		RETURNING id::text, handle, avatar_key, selected_hero_id::text, hero_changed_at, account_type, role, status, xp, daily_streak, loss_streak, created_at
	`, handle, strings.ToLower(handle), heroID, now).Scan(
		&u.ID, &u.Handle, &u.AvatarKey, &u.SelectedHeroID, &u.HeroChangedAt,
		&u.AccountType, &u.Role, &u.Status, &u.XP, &u.DailyStreak, &u.LossStreak, &u.CreatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrHandleTaken
		}
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, expires_at, created_at)
		VALUES ($1::uuid, $2, $3, $4, $5)
	`, u.ID, tokenHash, userAgent, expiresAt, now)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PgRepository) CreateSavedUserAndSession(
	ctx context.Context,
	handle, heroID string,
	ident GoogleIdentity,
	tokenHash []byte,
	userAgent string,
	expiresAt, now time.Time,
) (*User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var u User
	err = tx.QueryRow(ctx, `
		INSERT INTO users (handle, handle_lower, selected_hero_id, hero_changed_at, account_type, role, status, created_at, updated_at)
		VALUES ($1, $2, $3::uuid, $4, 'saved', 'user', 'active', $4, $4)
		RETURNING id::text, handle, avatar_key, selected_hero_id::text, hero_changed_at, account_type, role, status, xp, daily_streak, loss_streak, created_at
	`, handle, strings.ToLower(handle), heroID, now).Scan(
		&u.ID, &u.Handle, &u.AvatarKey, &u.SelectedHeroID, &u.HeroChangedAt,
		&u.AccountType, &u.Role, &u.Status, &u.XP, &u.DailyStreak, &u.LossStreak, &u.CreatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrHandleTaken
		}
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO oauth_accounts (user_id, provider, provider_subject, email)
		VALUES ($1::uuid, 'google', $2, $3)
	`, u.ID, ident.Subject, ident.Email)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrGoogleAlreadyLinked
		}
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, expires_at, created_at)
		VALUES ($1::uuid, $2, $3, $4, $5)
	`, u.ID, tokenHash, userAgent, expiresAt, now)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PgRepository) GetUserBySessionHash(ctx context.Context, tokenHash []byte, now time.Time) (*User, string, error) {
	var u User
	var sessionID string
	err := r.pool.QueryRow(ctx, `
		SELECT
			s.id::text,
			u.id::text, u.handle, u.avatar_key, COALESCE(u.selected_hero_id::text, ''), u.hero_changed_at,
			u.account_type, u.role, u.status, u.xp, u.daily_streak, u.loss_streak, u.created_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > $2
	`, tokenHash, now).Scan(
		&sessionID,
		&u.ID, &u.Handle, &u.AvatarKey, &u.SelectedHeroID, &u.HeroChangedAt,
		&u.AccountType, &u.Role, &u.Status, &u.XP, &u.DailyStreak, &u.LossStreak, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrUnauthorized
	}
	if err != nil {
		return nil, "", err
	}
	return &u, sessionID, nil
}

func (r *PgRepository) RevokeSession(ctx context.Context, tokenHash []byte, now time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE sessions SET revoked_at = $2 WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash, now)
	return err
}

func (r *PgRepository) LinkGoogleAccount(ctx context.Context, userID string, ident GoogleIdentity) (*User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentType string
	if err := tx.QueryRow(ctx, `SELECT account_type FROM users WHERE id::text = $1 FOR UPDATE`, userID).Scan(&currentType); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	if currentType == AccountTypeSaved {
		return nil, ErrAlreadySaved
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO oauth_accounts (user_id, provider, provider_subject, email)
		VALUES ($1::uuid, 'google', $2, $3)
	`, userID, ident.Subject, ident.Email)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrGoogleAlreadyLinked
		}
		return nil, err
	}

	var u User
	err = tx.QueryRow(ctx, `
		UPDATE users
		SET account_type = 'saved', updated_at = NOW()
		WHERE id::text = $1
		RETURNING id::text, handle, avatar_key, COALESCE(selected_hero_id::text, ''), hero_changed_at,
		          account_type, role, status, xp, daily_streak, loss_streak, created_at
	`, userID).Scan(
		&u.ID, &u.Handle, &u.AvatarKey, &u.SelectedHeroID, &u.HeroChangedAt,
		&u.AccountType, &u.Role, &u.Status, &u.XP, &u.DailyStreak, &u.LossStreak, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PgRepository) CreateSessionForGoogleSub(ctx context.Context, subject string, tokenHash []byte, userAgent string, expiresAt, now time.Time) (*User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var u User
	err = tx.QueryRow(ctx, `
		SELECT
			u.id::text, u.handle, u.avatar_key, COALESCE(u.selected_hero_id::text, ''), u.hero_changed_at,
			u.account_type, u.role, u.status, u.xp, u.daily_streak, u.loss_streak, u.created_at
		FROM oauth_accounts oa
		JOIN users u ON u.id = oa.user_id
		WHERE oa.provider = 'google' AND oa.provider_subject = $1
	`, subject).Scan(
		&u.ID, &u.Handle, &u.AvatarKey, &u.SelectedHeroID, &u.HeroChangedAt,
		&u.AccountType, &u.Role, &u.Status, &u.XP, &u.DailyStreak, &u.LossStreak, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	if u.Status != StatusActive {
		return nil, ErrUserSuspended
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, expires_at, created_at)
		VALUES ($1::uuid, $2, $3, $4, $5)
	`, u.ID, tokenHash, userAgent, expiresAt, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &u, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}