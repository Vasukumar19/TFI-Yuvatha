package studio

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const inviteAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func randCode8() (string, error) {
	b := make([]byte, 8)
	max := big.NewInt(int64(len(inviteAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = inviteAlphabet[n.Int64()]
	}
	return string(b), nil
}

func orderPair(a, b string) (string, string) {
	if a < b {
		return a, b
	}
	return b, a
}

// AreFriends returns true iff an accepted friendship exists between u1 and u2.
func AreFriends(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, u1, u2 string) (bool, error) {
	if u1 == "" || u2 == "" || u1 == u2 {
		return false, nil
	}
	lo, hi := orderPair(u1, u2)
	var ok bool
	err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM friendships
			WHERE user_low_id = $1::uuid AND user_high_id = $2::uuid AND status = 'accepted'
		)
	`, lo, hi).Scan(&ok)
	return ok, err
}

func (s *Service) ListFriends(ctx context.Context, userID string) ([]FriendEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			CASE WHEN f.user_low_id = $1::uuid THEN f.user_high_id::text ELSE f.user_low_id::text END AS other_id,
			u.handle, u.avatar_key, COALESCE(h.name, '-'), COALESCE(h.monogram, '-'), u.account_type,
			f.status,
			CASE
				WHEN f.status = 'accepted' THEN 'accepted'
				WHEN f.requester_id = $1::uuid THEN 'outgoing'
				ELSE 'incoming'
			END AS dir
		FROM friendships f
		JOIN users u ON u.id = CASE WHEN f.user_low_id = $1::uuid THEN f.user_high_id ELSE f.user_low_id END
		LEFT JOIN heroes h ON h.id = u.selected_hero_id
		WHERE (f.user_low_id = $1::uuid OR f.user_high_id = $1::uuid)
		  AND f.status IN ('accepted', 'pending')
		ORDER BY f.status ASC, u.handle ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]FriendEntry, 0)
	for rows.Next() {
		var e FriendEntry
		if err := rows.Scan(&e.UserID, &e.Handle, &e.AvatarKey, &e.HeroName, &e.HeroMonogram, &e.AccountType, &e.Status, &e.Direction); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Service) SendFriendRequest(ctx context.Context, requesterID, targetHandle string) error {
	targetHandle = strings.TrimSpace(targetHandle)
	if targetHandle == "" {
		return &ValidationError{Field: "handle", Message: "Enter a friend's nickname."}
	}
	var targetID string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text FROM users WHERE handle_lower = LOWER($1) AND status = 'active'
	`, targetHandle).Scan(&targetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if targetID == requesterID {
		return ErrSelfAction
	}
	lo, hi := orderPair(requesterID, targetID)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO friendships (user_low_id, user_high_id, requester_id, status)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'pending')
		ON CONFLICT (user_low_id, user_high_id) DO NOTHING
	`, lo, hi, requesterID)
	return err
}

func (s *Service) RespondFriendRequest(ctx context.Context, userID, otherID, action string) error {
	action = strings.ToLower(strings.TrimSpace(action))
	if userID == otherID {
		return ErrSelfAction
	}
	lo, hi := orderPair(userID, otherID)
	switch action {
	case "accept":
		tag, err := s.pool.Exec(ctx, `
			UPDATE friendships
			SET status = 'accepted', updated_at = NOW()
			WHERE user_low_id = $1::uuid AND user_high_id = $2::uuid
			  AND status = 'pending' AND requester_id <> $3::uuid
		`, lo, hi, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	case "decline":
		_, err := s.pool.Exec(ctx, `
			DELETE FROM friendships
			WHERE user_low_id = $1::uuid AND user_high_id = $2::uuid AND status = 'pending'
		`, lo, hi)
		return err
	case "block":
		_, err := s.pool.Exec(ctx, `
			INSERT INTO friendships (user_low_id, user_high_id, requester_id, status)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'blocked')
			ON CONFLICT (user_low_id, user_high_id)
			DO UPDATE SET status = 'blocked', requester_id = $3::uuid, updated_at = NOW()
		`, lo, hi, userID)
		return err
	default:
		return &ValidationError{Field: "action", Message: "Action must be accept, decline, or block."}
	}
}

func (s *Service) CreateFriendInvite(ctx context.Context, hostUserID string) (*FriendInviteView, error) {
	now := s.clock.Now().UTC()
	expiresAt := now.Add(FriendInviteDuration)
	for range 5 {
		code, err := randCode8()
		if err != nil {
			return nil, err
		}
		_, err = s.pool.Exec(ctx, `
			INSERT INTO friend_invites (code, host_user_id, status, expires_at, created_at)
			VALUES ($1, $2::uuid, 'pending', $3, $4)
		`, code, hostUserID, expiresAt, now)
		if err != nil {
			continue
		}
		return s.GetFriendInvite(ctx, code)
	}
	return nil, errors.New("could not generate unique invite code")
}

func (s *Service) GetFriendInvite(ctx context.Context, code string) (*FriendInviteView, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 8 {
		return nil, ErrNotFound
	}
	var v FriendInviteView
	err := s.pool.QueryRow(ctx, `
		SELECT TRIM(fi.code), fi.status, fi.expires_at, u.handle, COALESCE(h.name, '-')
		FROM friend_invites fi
		JOIN users u ON u.id = fi.host_user_id
		LEFT JOIN heroes h ON h.id = u.selected_hero_id
		WHERE fi.code = $1
	`, code).Scan(&v.Code, &v.Status, &v.ExpiresAt, &v.HostHandle, &v.HostHero)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	v.Path = "/friends/join/" + v.Code
	if v.Status == "pending" && !s.clock.Now().UTC().Before(v.ExpiresAt) {
		v.Status = "expired"
	}
	return &v, nil
}

func (s *Service) AcceptFriendInvite(ctx context.Context, code, acceptorID string) (*FriendInviteView, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var invID, hostID, status string
	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id::text, host_user_id::text, status, expires_at
		FROM friend_invites
		WHERE code = $1
		FOR UPDATE
	`, code).Scan(&invID, &hostID, &status, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if hostID == acceptorID {
		return nil, ErrSelfAction
	}
	if status != "pending" {
		if status == "expired" {
			return nil, ErrInviteExpired
		}
		return nil, ErrInviteUsed
	}
	if !now.Before(expiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE friend_invites SET status = 'expired' WHERE id = $1::uuid`, invID)
		_ = tx.Commit(ctx)
		return nil, ErrInviteExpired
	}

	if _, err := tx.Exec(ctx, `
		UPDATE friend_invites
		SET status = 'accepted', accepted_by_user_id = $2::uuid
		WHERE id = $1::uuid
	`, invID, acceptorID); err != nil {
		return nil, err
	}

	lo, hi := orderPair(hostID, acceptorID)
	if _, err := tx.Exec(ctx, `
		INSERT INTO friendships (user_low_id, user_high_id, requester_id, status, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'accepted', $4)
		ON CONFLICT (user_low_id, user_high_id)
		DO UPDATE SET status = 'accepted', updated_at = $4
	`, lo, hi, hostID, now); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetFriendInvite(ctx, code)
}

func countFriends(ctx context.Context, pool *pgxpool.Pool, userID string) int {
	var n int
	_ = pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM friendships
		WHERE (user_low_id = $1::uuid OR user_high_id = $1::uuid) AND status = 'accepted'
	`, userID).Scan(&n)
	return n
}