package battle

import (
	"context"
	"sync"
	"time"
)

// MemStore is a thread-safe in-memory Store for deterministic unit tests.
type MemStore struct {
	mu        sync.Mutex
	battles   map[string]BattleState
	txSettler func(ctx context.Context, result Result, st BattleState) error
}

func (m *MemStore) SetTxSettler(fn func(ctx context.Context, result Result, st BattleState) error) {
	m.mu.Lock()
	m.txSettler = fn
	m.mu.Unlock()
}

func NewMemStore() *MemStore {
	return &MemStore{battles: map[string]BattleState{}}
}

func (m *MemStore) CreateBattle(_ context.Context, st BattleState, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.battles[st.Battle.ID] = cloneState(st)
	return nil
}

func (m *MemStore) LoadBattle(_ context.Context, battleID string) (*BattleState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.battles[battleID]
	if !ok {
		return nil, ErrBattleNotFound
	}
	cp := cloneState(st)
	return &cp, nil
}

func (m *MemStore) WithLockedBattle(_ context.Context, battleID string, fn func(st *BattleState, tx TxHandle) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.battles[battleID]
	if !ok {
		return ErrBattleNotFound
	}
	working := cloneState(st)
	tx := &memTxHandle{working: &working, txSettler: m.txSettler}
	if err := fn(&working, tx); err != nil {
		return err
	}
	m.battles[battleID] = working
	return nil
}

type memTxHandle struct {
	working   *BattleState
	txSettler func(ctx context.Context, result Result, st BattleState) error
}

func (t *memTxHandle) SettleBattle(ctx context.Context, result Result, st BattleState) error {
	if t.txSettler == nil {
		return nil
	}
	return t.txSettler(ctx, result, st)
}

func (t *memTxHandle) SaveBattle(_ context.Context, b Battle) error {
	t.working.Battle = b
	return nil
}

func (t *memTxHandle) SavePlayers(_ context.Context, players [2]Player) error {
	t.working.Players = players
	return nil
}

func (t *memTxHandle) SaveRound(_ context.Context, r Round) error {
	for i := range t.working.Rounds {
		if t.working.Rounds[i].RoundNo == r.RoundNo {
			t.working.Rounds[i] = r
			return nil
		}
	}
	return ErrWrongRound
}

func (t *memTxHandle) InsertAnswer(_ context.Context, a Answer) error {
	if t.working.Answers[a.RoundNo] == nil {
		t.working.Answers[a.RoundNo] = map[string]Answer{}
	}
	if _, exists := t.working.Answers[a.RoundNo][a.UserID]; exists {
		return ErrAlreadyAnswered
	}
	t.working.Answers[a.RoundNo][a.UserID] = a
	return nil
}

func cloneState(st BattleState) BattleState {
	cp := st
	cp.Rounds = make([]Round, len(st.Rounds))
	copy(cp.Rounds, st.Rounds)
	cp.Answers = make(map[int]map[string]Answer, len(st.Answers))
	for k, inner := range st.Answers {
		m := make(map[string]Answer, len(inner))
		for uid, ans := range inner {
			m[uid] = ans
		}
		cp.Answers[k] = m
	}
	return cp
}
func (m *MemStore) ListActiveBattleIDs(_ context.Context) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []string
	for id, st := range m.battles {
		if !IsTerminalState(st.Battle.State) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}