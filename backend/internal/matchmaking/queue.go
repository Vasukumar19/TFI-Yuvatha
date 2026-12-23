package matchmaking

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	queueKeyPrefix  = "mm:queue:"
	ticketKeyPrefix = "mm:ticket:"
	ticketTTLSec    = 600 // 10m safety expiry
)

type Queue interface {
	Join(ctx context.Context, mode, userID, heroID string, now time.Time) (*Ticket, error)
	Cancel(ctx context.Context, userID string) error
	GetTicket(ctx context.Context, userID string) (*Ticket, error)
	ListWaiting(ctx context.Context, mode string) ([]QueueEntry, error)
	TryMatch(ctx context.Context, mode string, now time.Time) (*MatchPair, error)
}

var (
	joinScript = redis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 then
  return 0
end
redis.call('HSET', KEYS[1], 'userId', ARGV[1], 'mode', ARGV[2], 'heroId', ARGV[3], 'ticketCode', ARGV[4], 'joinedAtMs', ARGV[5])
redis.call('EXPIRE', KEYS[1], tonumber(ARGV[6]))
redis.call('ZADD', KEYS[2], tonumber(ARGV[5]), ARGV[1])
return 1
`)

	cancelScript = redis.NewScript(`
local mode = redis.call('HGET', KEYS[1], 'mode')
local existed = redis.call('DEL', KEYS[1])
if mode then
  redis.call('ZREM', ARGV[2] .. mode, ARGV[1])
else
  redis.call('ZREM', KEYS[2], ARGV[1])
  redis.call('ZREM', KEYS[3], ARGV[1])
end
return existed
`)

	tryMatchScript = redis.NewScript(`
local qkey = KEYS[1]
local prefix = ARGV[1]
local mode = ARGV[2]
local members = redis.call('ZRANGE', qkey, 0, 49)
local valid = {}
for i = 1, #members do
  local uid = members[i]
  local vals = redis.call('HMGET', prefix .. uid, 'heroId', 'ticketCode', 'joinedAtMs', 'mode')
  if (not vals[1]) or (vals[4] ~= mode) then
    redis.call('ZREM', qkey, uid)
  else
    table.insert(valid, { uid = uid, hero = vals[1], ticket = vals[2], joined = vals[3] })
  end
end
if #valid < 2 then
  return {}
end
local pickA, pickB = nil, nil
for i = 1, #valid do
  for j = i + 1, #valid do
    if valid[i].uid ~= valid[j].uid and valid[i].hero ~= valid[j].hero then
      pickA, pickB = valid[i], valid[j]
      break
    end
  end
  if pickA then break end
end
if not pickA then
  for i = 1, #valid do
    for j = i + 1, #valid do
      if valid[i].uid ~= valid[j].uid then
        pickA, pickB = valid[i], valid[j]
        break
      end
    end
    if pickA then break end
  end
end
if not pickA then
  return {}
end
redis.call('ZREM', qkey, pickA.uid, pickB.uid)
redis.call('DEL', prefix .. pickA.uid, prefix .. pickB.uid)
return { pickA.uid, pickA.hero, pickA.ticket, pickA.joined, pickB.uid, pickB.hero, pickB.ticket, pickB.joined }
`)
)

type RedisQueue struct {
	rdb *redis.Client
}

func NewRedisQueue(rdb *redis.Client) *RedisQueue {
	return &RedisQueue{rdb: rdb}
}

func (q *RedisQueue) Join(ctx context.Context, mode, userID, heroID string, now time.Time) (*Ticket, error) {
	if !IsValidMode(mode) {
		return nil, ErrInvalidMode
	}
	code, err := GenerateTicketCode()
	if err != nil {
		return nil, err
	}
	joinedAt := now.UTC().Truncate(time.Millisecond)
	res, err := joinScript.Run(ctx, q.rdb,
		[]string{ticketKeyPrefix + userID, queueKeyPrefix + mode},
		userID, mode, heroID, code, strconv.FormatInt(joinedAt.UnixMilli(), 10), strconv.Itoa(ticketTTLSec),
	).Int64()
	if err != nil {
		return nil, err
	}
	if res == 0 {
		return nil, ErrAlreadyQueued
	}
	return &Ticket{
		TicketCode: code,
		Mode:       mode,
		UserID:     userID,
		HeroID:     heroID,
		JoinedAt:   joinedAt,
		TimeoutSec: int(QueueTimeout.Seconds()),
	}, nil
}

func (q *RedisQueue) Cancel(ctx context.Context, userID string) error {
	_, err := cancelScript.Run(ctx, q.rdb,
		[]string{ticketKeyPrefix + userID, queueKeyPrefix + ModeQuiz1v1, queueKeyPrefix + ModeDraft1v1},
		userID, queueKeyPrefix,
	).Int64()
	return err
}

func (q *RedisQueue) GetTicket(ctx context.Context, userID string) (*Ticket, error) {
	vals, err := q.rdb.HGetAll(ctx, ticketKeyPrefix+userID).Result()
	if err != nil {
		return nil, err
	}
	if len(vals) == 0 {
		return nil, ErrNotQueued
	}
	ms, _ := strconv.ParseInt(vals["joinedAtMs"], 10, 64)
	return &Ticket{
		TicketCode: vals["ticketCode"],
		Mode:       vals["mode"],
		UserID:     vals["userId"],
		HeroID:     vals["heroId"],
		JoinedAt:   time.UnixMilli(ms).UTC(),
		TimeoutSec: int(QueueTimeout.Seconds()),
	}, nil
}

func (q *RedisQueue) ListWaiting(ctx context.Context, mode string) ([]QueueEntry, error) {
	if !IsValidMode(mode) {
		return nil, ErrInvalidMode
	}
	uids, err := q.rdb.ZRange(ctx, queueKeyPrefix+mode, 0, 199).Result()
	if err != nil {
		return nil, err
	}
	out := make([]QueueEntry, 0, len(uids))
	for _, uid := range uids {
		vals, err := q.rdb.HMGet(ctx, ticketKeyPrefix+uid, "heroId", "ticketCode", "joinedAtMs", "mode").Result()
		if err != nil || len(vals) != 4 || vals[0] == nil {
			continue
		}
		if m, _ := vals[3].(string); m != mode {
			continue
		}
		msStr, _ := vals[2].(string)
		ms, _ := strconv.ParseInt(msStr, 10, 64)
		heroID, _ := vals[0].(string)
		ticket, _ := vals[1].(string)
		out = append(out, QueueEntry{
			UserID:     uid,
			HeroID:     heroID,
			Mode:       mode,
			TicketCode: ticket,
			JoinedAt:   time.UnixMilli(ms).UTC(),
		})
	}
	return out, nil
}

func (q *RedisQueue) TryMatch(ctx context.Context, mode string, now time.Time) (*MatchPair, error) {
	if !IsValidMode(mode) {
		return nil, ErrInvalidMode
	}
	raw, err := tryMatchScript.Run(ctx, q.rdb, []string{queueKeyPrefix + mode}, ticketKeyPrefix, mode).StringSlice()
	if err != nil && err != redis.Nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, nil
	}
	if len(raw) != 8 {
		return nil, fmt.Errorf("unexpected redis match tuple len %d", len(raw))
	}
	msA, _ := strconv.ParseInt(raw[3], 10, 64)
	msB, _ := strconv.ParseInt(raw[7], 10, 64)
	pair := &MatchPair{
		Mode: mode,
		PlayerA: QueueEntry{
			UserID: raw[0], HeroID: raw[1], Mode: mode, TicketCode: raw[2], JoinedAt: time.UnixMilli(msA).UTC(),
		},
		PlayerB: QueueEntry{
			UserID: raw[4], HeroID: raw[5], Mode: mode, TicketCode: raw[6], JoinedAt: time.UnixMilli(msB).UTC(),
		},
		SameHero:  raw[1] == raw[5],
		MatchedAt: now.UTC().Truncate(time.Millisecond),
	}
	return pair, nil
}

// MemQueue mirrors RedisQueue semantics for fast deterministic tests.
type MemQueue struct {
	mu      sync.Mutex
	entries map[string]QueueEntry
}

func NewMemQueue() *MemQueue {
	return &MemQueue{entries: map[string]QueueEntry{}}
}

func (m *MemQueue) Join(_ context.Context, mode, userID, heroID string, now time.Time) (*Ticket, error) {
	if !IsValidMode(mode) {
		return nil, ErrInvalidMode
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.entries[userID]; exists {
		return nil, ErrAlreadyQueued
	}
	code, err := GenerateTicketCode()
	if err != nil {
		return nil, err
	}
	joinedAt := now.UTC().Truncate(time.Millisecond)
	m.entries[userID] = QueueEntry{
		UserID: userID, HeroID: heroID, Mode: mode, TicketCode: code, JoinedAt: joinedAt,
	}
	return &Ticket{
		TicketCode: code, Mode: mode, UserID: userID, HeroID: heroID,
		JoinedAt: joinedAt, TimeoutSec: int(QueueTimeout.Seconds()),
	}, nil
}

func (m *MemQueue) Cancel(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.entries, userID)
	return nil
}

func (m *MemQueue) GetTicket(_ context.Context, userID string) (*Ticket, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.entries[userID]
	if !ok {
		return nil, ErrNotQueued
	}
	return &Ticket{
		TicketCode: e.TicketCode, Mode: e.Mode, UserID: e.UserID, HeroID: e.HeroID,
		JoinedAt: e.JoinedAt, TimeoutSec: int(QueueTimeout.Seconds()),
	}, nil
}

func (m *MemQueue) ListWaiting(_ context.Context, mode string) ([]QueueEntry, error) {
	if !IsValidMode(mode) {
		return nil, ErrInvalidMode
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]QueueEntry, 0, len(m.entries))
	for _, e := range m.entries {
		if e.Mode == mode {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].JoinedAt.Equal(out[j].JoinedAt) {
			return out[i].JoinedAt.Before(out[j].JoinedAt)
		}
		return out[i].UserID < out[j].UserID
	})
	return out, nil
}

func (m *MemQueue) TryMatch(_ context.Context, mode string, now time.Time) (*MatchPair, error) {
	if !IsValidMode(mode) {
		return nil, ErrInvalidMode
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var valid []QueueEntry
	for _, e := range m.entries {
		if e.Mode == mode {
			valid = append(valid, e)
		}
	}
	if len(valid) < 2 {
		return nil, nil
	}
	sort.Slice(valid, func(i, j int) bool {
		if !valid[i].JoinedAt.Equal(valid[j].JoinedAt) {
			return valid[i].JoinedAt.Before(valid[j].JoinedAt)
		}
		return valid[i].UserID < valid[j].UserID
	})
	iA, iB := -1, -1
	for i := 0; i < len(valid) && iA < 0; i++ {
		for j := i + 1; j < len(valid); j++ {
			if valid[i].UserID != valid[j].UserID && valid[i].HeroID != valid[j].HeroID {
				iA, iB = i, j
				break
			}
		}
	}
	if iA < 0 {
		for i := 0; i < len(valid) && iA < 0; i++ {
			for j := i + 1; j < len(valid); j++ {
				if valid[i].UserID != valid[j].UserID {
					iA, iB = i, j
					break
				}
			}
		}
	}
	if iA < 0 {
		return nil, nil
	}
	a, b := valid[iA], valid[iB]
	delete(m.entries, a.UserID)
	delete(m.entries, b.UserID)
	return &MatchPair{
		Mode: mode, PlayerA: a, PlayerB: b, SameHero: a.HeroID == b.HeroID,
		MatchedAt: now.UTC().Truncate(time.Millisecond),
	}, nil
}