package realtime

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/moderation"
)

type instrumentStore struct {
	inner     *battle.MemStore
	mu        sync.Mutex
	inFlight  map[string]int
	maxPerID  int
	globalCur atomic.Int64
	globalMax atomic.Int64
	slowID    string
	slowGate  chan struct{}
	slowEnter chan struct{}
	enterOnce sync.Once
}

func newInstrumentStore(inner *battle.MemStore, slowID string) *instrumentStore {
	return &instrumentStore{
		inner:     inner,
		inFlight:  map[string]int{},
		slowID:    slowID,
		slowGate:  make(chan struct{}),
		slowEnter: make(chan struct{}, 1),
	}
}

func (s *instrumentStore) recordEnter(id string) {
	s.mu.Lock()
	s.inFlight[id]++
	if s.inFlight[id] > s.maxPerID {
		s.maxPerID = s.inFlight[id]
	}
	s.mu.Unlock()

	cur := s.globalCur.Add(1)
	for {
		prev := s.globalMax.Load()
		if cur <= prev || s.globalMax.CompareAndSwap(prev, cur) {
			break
		}
	}
}

func (s *instrumentStore) recordExit(id string) {
	s.mu.Lock()
	s.inFlight[id]--
	s.mu.Unlock()
	s.globalCur.Add(-1)
}

func (s *instrumentStore) CreateBattle(ctx context.Context, st battle.BattleState, seenAt time.Time) error {
	return s.inner.CreateBattle(ctx, st, seenAt)
}

func (s *instrumentStore) WithLockedBattle(ctx context.Context, battleID string, fn func(st *battle.BattleState, tx battle.TxHandle) error) error {
	return s.inner.WithLockedBattle(ctx, battleID, fn)
}

func (s *instrumentStore) LoadBattle(ctx context.Context, battleID string) (*battle.BattleState, error) {
	s.recordEnter(battleID)
	defer s.recordExit(battleID)
	if battleID == s.slowID {
		s.enterOnce.Do(func() { close(s.slowEnter) })
		<-s.slowGate
	} else {
		time.Sleep(15 * time.Millisecond)
	}
	return s.inner.LoadBattle(ctx, battleID)
}

func (s *instrumentStore) ListActiveBattleIDs(ctx context.Context) ([]string, error) {
	return s.inner.ListActiveBattleIDs(ctx)
}

func TestTickBattlesConcurrentWorkersNoDoubleAdvanceNoGlobalLock(t *testing.T) {
	clk := battle.NewFakeClock(time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC))
	baseStore := battle.NewMemStore()
	qr := newFakeQRepo()
	baseEng := battle.NewEngine(baseStore, qr, clk, battle.DefaultConfig(), nil)

	ids := make([]string, 6)
	for i := range ids {
		b, err := baseEng.CreateBattle(context.Background(), battle.CreateBattleInput{
			Mode:    "quiz_1v1",
			PlayerA: battle.PlayerSpec{UserID: "uA", HeroID: "hA", AccountType: "saved"},
			PlayerB: battle.PlayerSpec{UserID: "uB", HeroID: "hB", AccountType: "saved"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := baseEng.StartCountdown(context.Background(), b.ID); err != nil {
			t.Fatal(err)
		}
		ids[i] = b.ID
	}

	inst := newInstrumentStore(baseStore, ids[0])
	eng := battle.NewEngine(inst, qr, clk, battle.DefaultConfig(), nil)
	meta := NewMemMetaStore(PlayerCard{UserID: "bot", Handle: BotHandle, HeroID: "hB", IsBot: true})
	_ = auth.NewService(newFakeAuthRepo(), moderation.DefaultFilter(), NewMemRateLimiter(), nil, 20)

	hub := NewHub(eng, nil, nil, meta, NoopPresence{}, NewMemRateLimiter(), Config{
		TickInterval: 20 * time.Millisecond,
		TickWorkers:  4,
		Clock:        clk,
	}, nil)
	for _, id := range ids {
		hub.trackBattle(id, battle.StateCountdown, 0)
	}

	clk.Advance(battle.DefaultCountdown)
	now := clk.Now().UTC().Truncate(time.Millisecond)

	// Start two overlapping tickBattles calls simultaneously.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); hub.tickBattles(context.Background(), now, true, false) }()
	go func() { defer wg.Done(); hub.tickBattles(context.Background(), now, true, false) }()

	// Wait until ids[0] is blocked inside LoadBattle (proving a worker is holding the room in DB).
	select {
	case <-inst.slowEnter:
	case <-time.After(2 * time.Second):
		t.Fatal("slow room did not enter LoadBattle")
	}

	// Verify Hub global mutex is NOT held across DB calls.
	lockAcquired := make(chan struct{})
	go func() {
		hub.trackBattle("probe-while-blocked", battle.StateWaiting, 0)
		close(lockAcquired)
	}()
	select {
	case <-lockAcquired:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("hub.mu was blocked while a worker executed LoadBattle")
	}

	// Verify other rooms complete even while ids[0] is stalled.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		allOthersDone := true
		for _, id := range ids[1:] {
			st, _ := baseStore.LoadBattle(context.Background(), id)
			if st.Battle.State != battle.StateRoundActive {
				allOthersDone = false
				break
			}
		}
		if allOthersDone {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, id := range ids[1:] {
		st, _ := baseStore.LoadBattle(context.Background(), id)
		if st.Battle.State != battle.StateRoundActive {
			t.Fatalf("expected room %s to advance independently while slow room blocked, got %s", id, st.Battle.State)
		}
	}

	// Release slow room and wait for both tickBattles calls to finish.
	close(inst.slowGate)
	wg.Wait()

	inst.mu.Lock()
	maxPerID := inst.maxPerID
	inst.mu.Unlock()
	if maxPerID > 1 {
		t.Fatalf("two workers entered the same battle concurrently: maxPerID=%d", maxPerID)
	}
	if inst.globalMax.Load() < 2 {
		t.Fatalf("expected concurrent worker execution across rooms, globalMax=%d", inst.globalMax.Load())
	}
	if inst.globalMax.Load() > 4 {
		t.Fatalf("worker pool exceeded TickWorkers=4 bound: globalMax=%d", inst.globalMax.Load())
	}
}