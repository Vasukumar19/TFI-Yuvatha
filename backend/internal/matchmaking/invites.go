package matchmaking

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InviteStore interface {
	Create(ctx context.Context, hostUserID, hostHeroID, mode string, now time.Time) (*Invite, error)
	GetByCode(ctx context.Context, code string, now time.Time) (*Invite, error)
	Accept(ctx context.Context, code, joinerUserID string, now time.Time) (*Invite, error)
	AttachBattle(ctx context.Context, code, battleID string) error
	RevertAccept(ctx context.Context, code string) error
	Cancel(ctx context.Context, code, hostUserID string) error
}

type PgInviteStore struct {
	pool *pgxpool.Pool
}

func NewPgInviteStore(pool *pgxpool.Pool) *PgInviteStore {
	return &PgInviteStore{pool: pool}
}

func (s *PgInviteStore) Create(ctx context.Context, hostUserID, hostHeroID, mode string, now time.Time) (*Invite, error) {
	if !IsValidMode(mode) {
		return nil, ErrInvalidMode
	}
	created := now.UTC().Truncate(time.Millisecond)
	expires := created.Add(InviteTTL)

	for attempt := 0; attempt < 5; attempt++ {
		code, err := GenerateInviteCode()
		if err != nil {
			return nil, err
		}
		var inv Invite
		err = s.pool.QueryRow(ctx, `
			INSERT INTO match_invites (code, mode, host_user_id, host_hero_id, status, expires_at, created_at)
			VALUES ($1, $2, $3::uuid, $4::uuid, 'pending', $5, $6)
			RETURNING id::text, code, mode, host_user_id::text, host_hero_id::text, target_user_id::text,
			          source_battle_id::text, status, battle_id::text, expires_at, created_at
		`, code, mode, hostUserID, hostHeroID, expires, created).Scan(
			&inv.ID, &inv.Code, &inv.Mode, &inv.HostUserID, &inv.HostHeroID,
			&inv.TargetUserID, &inv.SourceBattleID, &inv.Status, &inv.BattleID, &inv.ExpiresAt, &inv.CreatedAt,
		)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			continue
		}
		if err != nil {
			return nil, err
		}
		inv.Code = strings.TrimSpace(inv.Code)
		return &inv, nil
	}
	return nil, errors.New("could not allocate unique invite code")
}

func (s *PgInviteStore) GetByCode(ctx context.Context, code string, now time.Time) (*Invite, error) {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return nil, err
	}
	inv, err := s.fetchRaw(ctx, norm)
	if err != nil {
		return nil, err
	}
	if inv.Status == "pending" && !now.Before(inv.ExpiresAt) {
		inv.Status = "expired"
	}
	return inv, nil
}

func (s *PgInviteStore) Accept(ctx context.Context, code, joinerUserID string, now time.Time) (*Invite, error) {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return nil, err
	}
	var inv Invite
	err = s.pool.QueryRow(ctx, `
		UPDATE match_invites
		SET status = 'accepted', target_user_id = $2::uuid
		WHERE code = $1
		  AND status = 'pending'
		  AND expires_at > $3
		  AND host_user_id::text <> $2
		RETURNING id::text, code, mode, host_user_id::text, host_hero_id::text, target_user_id::text,
		          source_battle_id::text, status, battle_id::text, expires_at, created_at
	`, norm, joinerUserID, now.UTC()).Scan(
		&inv.ID, &inv.Code, &inv.Mode, &inv.HostUserID, &inv.HostHeroID,
		&inv.TargetUserID, &inv.SourceBattleID, &inv.Status, &inv.BattleID, &inv.ExpiresAt, &inv.CreatedAt,
	)
	if err == nil {
		inv.Code = strings.TrimSpace(inv.Code)
		return &inv, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	existing, fErr := s.fetchRaw(ctx, norm)
	if fErr != nil {
		return nil, fErr
	}
	if existing.HostUserID == joinerUserID {
		return nil, ErrSelfInvite
	}
	if existing.Status == "cancelled" {
		return nil, ErrInviteCancelled
	}
	if existing.Status == "accepted" {
		return nil, ErrInviteUsed
	}
	if existing.Status == "expired" || !now.Before(existing.ExpiresAt) {
		return nil, ErrInviteExpired
	}
	return nil, ErrInviteUsed
}

func (s *PgInviteStore) AttachBattle(ctx context.Context, code, battleID string) error {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE match_invites SET battle_id = $2::uuid WHERE code = $1
	`, norm, battleID)
	return err
}

func (s *PgInviteStore) RevertAccept(ctx context.Context, code string) error {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE match_invites SET status = 'pending', target_user_id = NULL
		WHERE code = $1 AND status = 'accepted' AND battle_id IS NULL
	`, norm)
	return err
}

func (s *PgInviteStore) Cancel(ctx context.Context, code, hostUserID string) error {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE match_invites SET status = 'cancelled'
		WHERE code = $1 AND host_user_id::text = $2 AND status = 'pending'
	`, norm, hostUserID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	existing, fErr := s.fetchRaw(ctx, norm)
	if fErr != nil {
		return fErr
	}
	if existing.HostUserID != hostUserID {
		return ErrNotInviteHost
	}
	if existing.Status == "accepted" {
		return ErrInviteUsed
	}
	return nil
}

func (s *PgInviteStore) fetchRaw(ctx context.Context, norm string) (*Invite, error) {
	var inv Invite
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, code, mode, host_user_id::text, host_hero_id::text, target_user_id::text,
		       source_battle_id::text, status, battle_id::text, expires_at, created_at
		FROM match_invites
		WHERE code = $1
	`, norm).Scan(
		&inv.ID, &inv.Code, &inv.Mode, &inv.HostUserID, &inv.HostHeroID,
		&inv.TargetUserID, &inv.SourceBattleID, &inv.Status, &inv.BattleID, &inv.ExpiresAt, &inv.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInviteNotFound
	}
	if err != nil {
		return nil, err
	}
	inv.Code = strings.TrimSpace(inv.Code)
	return &inv, nil
}

// MemInviteStore mirrors PgInviteStore semantics for unit tests.
type MemInviteStore struct {
	mu      sync.Mutex
	byCode  map[string]Invite
}

func NewMemInviteStore() *MemInviteStore {
	return &MemInviteStore{byCode: map[string]Invite{}}
}

func (m *MemInviteStore) Create(_ context.Context, hostUserID, hostHeroID, mode string, now time.Time) (*Invite, error) {
	if !IsValidMode(mode) {
		return nil, ErrInvalidMode
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for attempt := 0; attempt < 5; attempt++ {
		code, err := GenerateInviteCode()
		if err != nil {
			return nil, err
		}
		if _, exists := m.byCode[code]; exists {
			continue
		}
		created := now.UTC().Truncate(time.Millisecond)
		inv := Invite{
			ID:         randUUID(),
			Code:       code,
			Mode:       mode,
			HostUserID: hostUserID,
			HostHeroID: hostHeroID,
			Status:     "pending",
			ExpiresAt:  created.Add(InviteTTL),
			CreatedAt:  created,
		}
		m.byCode[code] = inv
		cp := inv
		return &cp, nil
	}
	return nil, errors.New("could not allocate unique invite code")
}

func (m *MemInviteStore) GetByCode(_ context.Context, code string, now time.Time) (*Invite, error) {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.byCode[norm]
	if !ok {
		return nil, ErrInviteNotFound
	}
	if inv.Status == "pending" && !now.Before(inv.ExpiresAt) {
		inv.Status = "expired"
	}
	cp := inv
	return &cp, nil
}

func (m *MemInviteStore) Accept(_ context.Context, code, joinerUserID string, now time.Time) (*Invite, error) {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.byCode[norm]
	if !ok {
		return nil, ErrInviteNotFound
	}
	if inv.HostUserID == joinerUserID {
		return nil, ErrSelfInvite
	}
	if inv.Status == "cancelled" {
		return nil, ErrInviteCancelled
	}
	if inv.Status == "accepted" {
		return nil, ErrInviteUsed
	}
	if inv.Status == "expired" || !now.Before(inv.ExpiresAt) {
		inv.Status = "expired"
		m.byCode[norm] = inv
		return nil, ErrInviteExpired
	}
	j := joinerUserID
	inv.Status = "accepted"
	inv.TargetUserID = &j
	m.byCode[norm] = inv
	cp := inv
	return &cp, nil
}

func (m *MemInviteStore) AttachBattle(_ context.Context, code, battleID string) error {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.byCode[norm]
	if !ok {
		return ErrInviteNotFound
	}
	b := battleID
	inv.BattleID = &b
	m.byCode[norm] = inv
	return nil
}

func (m *MemInviteStore) RevertAccept(_ context.Context, code string) error {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.byCode[norm]
	if !ok {
		return ErrInviteNotFound
	}
	if inv.Status == "accepted" && inv.BattleID == nil {
		inv.Status = "pending"
		inv.TargetUserID = nil
		m.byCode[norm] = inv
	}
	return nil
}

func (m *MemInviteStore) Cancel(_ context.Context, code, hostUserID string) error {
	norm, err := NormalizeInviteCode(code)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.byCode[norm]
	if !ok {
		return ErrInviteNotFound
	}
	if inv.HostUserID != hostUserID {
		return ErrNotInviteHost
	}
	if inv.Status == "accepted" {
		return ErrInviteUsed
	}
	inv.Status = "cancelled"
	m.byCode[norm] = inv
	return nil
}

func randUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}