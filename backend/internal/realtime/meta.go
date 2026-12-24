package realtime

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"tfi-yuvatha/backend/internal/users"
)

const BotHandle = "BOT_Practice"

var ErrMetaNotFound = errors.New("player metadata not found")

type MetaStore interface {
	GetPlayerCard(ctx context.Context, userID, heroIDOverride string) (*PlayerCard, error)
	EnsureBotUser(ctx context.Context, avoidHeroID string) (*PlayerCard, error)
}

type PresenceStore interface {
	Touch(ctx context.Context, userID string, ttl time.Duration) error
	Clear(ctx context.Context, userID string) error
}

type PgMetaStore struct {
	pool *pgxpool.Pool
}

func NewPgMetaStore(pool *pgxpool.Pool) *PgMetaStore {
	return &PgMetaStore{pool: pool}
}

func (s *PgMetaStore) GetPlayerCard(ctx context.Context, userID, heroIDOverride string) (*PlayerCard, error) {
	var card PlayerCard
	var xp int
	var handle string
	var heroID, heroName, mono, epithet *string

	err := s.pool.QueryRow(ctx, `
		SELECT
			u.id::text, u.handle, u.avatar_key, u.account_type, u.xp,
			h.id::text, h.name, h.monogram, h.epithet
		FROM users u
		LEFT JOIN heroes h ON h.id = COALESCE(NULLIF($2, '')::uuid, u.selected_hero_id)
		WHERE u.id::text = $1
	`, userID, heroIDOverride).Scan(
		&card.UserID, &handle, &card.AvatarKey, &card.AccountType, &xp,
		&heroID, &heroName, &mono, &epithet,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrMetaNotFound
	}
	if err != nil {
		return nil, err
	}
	card.Handle = handle
	card.Level = users.ComputeLevel(xp)
	card.IsBot = handle == BotHandle
	if heroID != nil {
		card.HeroID = *heroID
		card.HeroName = *heroName
		card.Monogram = *mono
		card.Epithet = *epithet
	}
	return &card, nil
}

func (s *PgMetaStore) EnsureBotUser(ctx context.Context, avoidHeroID string) (*PlayerCard, error) {
	// Pick a rival hero distinct from the human's hero when possible.
	var heroID, heroName, mono, epithet string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, name, monogram, epithet
		FROM heroes
		WHERE active = TRUE AND id::text <> $1
		ORDER BY display_order ASC
		LIMIT 1
	`, avoidHeroID).Scan(&heroID, &heroName, &mono, &epithet)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.pool.QueryRow(ctx, `
			SELECT id::text, name, monogram, epithet
			FROM heroes
			WHERE active = TRUE
			ORDER BY display_order ASC
			LIMIT 1
		`).Scan(&heroID, &heroName, &mono, &epithet)
	}
	if err != nil {
		return nil, err
	}

	// Lock-free lookup first so concurrent bot battle starts never serialize on the BOT_Practice row.
	var botID string
	err = s.pool.QueryRow(ctx, `SELECT id::text FROM users WHERE handle_lower = LOWER($1) LIMIT 1`, BotHandle).Scan(&botID)
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = s.pool.Exec(ctx, `
			INSERT INTO users (handle, handle_lower, avatar_key, selected_hero_id, account_type)
			VALUES ($1, LOWER($1), 'sleeping_rival', $2::uuid, 'guest')
			ON CONFLICT (handle_lower) DO NOTHING
		`, BotHandle, heroID)
		err = s.pool.QueryRow(ctx, `SELECT id::text FROM users WHERE handle_lower = LOWER($1) LIMIT 1`, BotHandle).Scan(&botID)
	}
	if err != nil {
		return nil, err
	}

	return &PlayerCard{
		UserID:      botID,
		Handle:      BotHandle,
		HeroID:      heroID,
		HeroName:    heroName,
		Monogram:    mono,
		Epithet:     epithet,
		AvatarKey:   "sleeping_rival",
		AccountType: "guest",
		Level:       1,
		IsBot:       true,
	}, nil
}

type RedisPresence struct {
	rdb *redis.Client
}

func NewRedisPresence(rdb *redis.Client) *RedisPresence {
	return &RedisPresence{rdb: rdb}
}

func (p *RedisPresence) Touch(ctx context.Context, userID string, ttl time.Duration) error {
	if p.rdb == nil {
		return nil
	}
	pipe := p.rdb.Pipeline()
	pipe.Set(ctx, "presence:"+userID, "1", ttl)
	pipe.ZAdd(ctx, "site_online_users", redis.Z{Score: float64(time.Now().UTC().Unix()), Member: "u:" + userID})
	pipe.Expire(ctx, "site_online_users", 5*time.Minute)
	_, err := pipe.Exec(ctx)
	return err
}

func (p *RedisPresence) Clear(ctx context.Context, userID string) error {
	if p.rdb == nil {
		return nil
	}
	return p.rdb.Del(ctx, "presence:"+userID).Err()
}

type NoopPresence struct{}

func (NoopPresence) Touch(context.Context, string, time.Duration) error { return nil }
func (NoopPresence) Clear(context.Context, string) error                { return nil }

// MemMetaStore is a thread-safe in-memory MetaStore for unit tests.
type MemMetaStore struct {
	mu    sync.Mutex
	cards map[string]PlayerCard
	bot   PlayerCard
}

func NewMemMetaStore(bot PlayerCard) *MemMetaStore {
	bot.IsBot = true
	if bot.Handle == "" {
		bot.Handle = BotHandle
	}
	m := &MemMetaStore{cards: map[string]PlayerCard{}, bot: bot}
	if bot.UserID != "" {
		m.cards[bot.UserID] = bot
	}
	return m
}

func (m *MemMetaStore) Put(card PlayerCard) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cards[card.UserID] = card
}

func (m *MemMetaStore) GetPlayerCard(_ context.Context, userID, heroIDOverride string) (*PlayerCard, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.cards[userID]
	if !ok {
		return nil, ErrMetaNotFound
	}
	if heroIDOverride != "" {
		c.HeroID = heroIDOverride
	}
	cp := c
	return &cp, nil
}

func (m *MemMetaStore) EnsureBotUser(_ context.Context, _ string) (*PlayerCard, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := m.bot
	return &cp, nil
}

// MemRateLimiter is a thread-safe fixed-window limiter for tests.
type MemRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]memBucket
}

type memBucket struct {
	count int
	reset time.Time
}

func NewMemRateLimiter() *MemRateLimiter {
	return &MemRateLimiter{buckets: map[string]memBucket{}}
}

func (l *MemRateLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	b, ok := l.buckets[key]
	if !ok || !now.Before(b.reset) {
		l.buckets[key] = memBucket{count: 1, reset: now.Add(window)}
		return true, nil
	}
	if b.count >= limit {
		return false, nil
	}
	b.count++
	l.buckets[key] = b
	return true, nil
}