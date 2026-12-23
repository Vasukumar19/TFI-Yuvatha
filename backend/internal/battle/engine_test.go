package battle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/questions"
)

type fakeQuestionRepo struct {
	items []questions.Question
}

func (f *fakeQuestionRepo) UpsertQuestions(_ context.Context, items []questions.Question) (int, error) {
	f.items = items
	return len(items), nil
}

func (f *fakeQuestionRepo) SelectForBattle(_ context.Context, _, _ string, count int, _ time.Time) ([]questions.Question, error) {
	if len(f.items) < count {
		return nil, questions.ErrNotEnoughQuestions
	}
	return append([]questions.Question(nil), f.items[:count]...), nil
}

func testQuestions() []questions.Question {
	opts := []string{"A", "B", "C", "D", "A"}
	out := make([]questions.Question, 5)
	for i := 0; i < 5; i++ {
		out[i] = questions.Question{
			ID:            fmt.Sprintf("00000000-0000-4000-8000-00000000000%d", i+1),
			Prompt:        fmt.Sprintf("TEST Q%d?", i+1),
			OptionA:       "TEST A",
			OptionB:       "TEST B",
			OptionC:       "TEST C",
			OptionD:       "TEST D",
			CorrectOption: opts[i],
			Film:          fmt.Sprintf("TEST Film %d", i+1),
			Category:      "DIALOGUES",
			Difficulty:    1,
			SourceLink:    "https://example.invalid/test",
			IsTest:        true,
		}
	}
	return out
}

func wrongOpt(correct string) string {
	if correct == "A" {
		return "B"
	}
	return "A"
}

func newTestHarness(t *testing.T) (*Engine, *MemStore, *FakeClock, *int) {
	t.Helper()
	store := NewMemStore()
	clock := NewFakeClock(time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	settled := 0
	eng := NewEngine(store, &fakeQuestionRepo{items: testQuestions()}, clock, DefaultConfig(), func(context.Context, Result, BattleState) error {
		settled++
		return nil
	})
	return eng, store, clock, &settled
}

func createStartedBattle(t *testing.T, eng *Engine, clock *FakeClock) *Battle {
	t.Helper()
	ctx := context.Background()
	b, err := eng.CreateBattle(ctx, CreateBattleInput{
		Mode:     "quiz_1v1",
		IsRanked: true,
		PlayerA:  PlayerSpec{UserID: "user-a", HeroID: "hero-p", AccountType: "saved"},
		PlayerB:  PlayerSpec{UserID: "user-b", HeroID: "hero-n", AccountType: "saved"},
	})
	if err != nil {
		t.Fatalf("CreateBattle: %v", err)
	}
	if b.State != StateWaiting {
		t.Fatalf("expected waiting, got %s", b.State)
	}
	if _, err := eng.StartCountdown(ctx, b.ID); err != nil {
		t.Fatalf("StartCountdown: %v", err)
	}
	clock.Advance(DefaultCountdown)
	state, _, _, err := eng.Advance(ctx, b.ID)
	if err != nil || state != StateRoundActive {
		t.Fatalf("expected round_active R1, got %s (%v)", state, err)
	}
	return b
}

func TestFullFlowMax750NoLeakAndRound4NotSkipped(t *testing.T) {
	ctx := context.Background()
	eng, _, clock, settled := newTestHarness(t)
	b := createStartedBattle(t, eng, clock)
	qs := testQuestions()

	seenStates := []string{}
	for r := 1; r <= 5; r++ {
		snap, err := eng.GetSnapshot(ctx, b.ID, "user-a")
		if err != nil {
			t.Fatalf("GetSnapshot R%d: %v", r, err)
		}
		if snap.Round != r {
			t.Fatalf("expected round %d, got %d (state=%s)", r, snap.Round, snap.State)
		}
		// Never expose correct_option while round is active!
		raw, _ := json.Marshal(snap)
		if strings.Contains(strings.ToLower(string(raw)), "correctoption") {
			t.Fatalf("Snapshot leaked correctOption before round close: %s", string(raw))
		}
		if r == 5 && snap.Multiplier != 2 {
			t.Fatalf("expected Round 5 multiplier=2, got %d", snap.Multiplier)
		}

		// Both answer instantaneously -> time_left_ms = 15000 -> 125 pts (250 in R5) -> max 750!
		ack, rev, err := eng.SubmitAnswer(ctx, b.ID, "user-a", r, qs[r-1].CorrectOption)
		if err != nil || rev != nil {
			t.Fatalf("A submit R%d: ack=%v rev=%v err=%v", r, ack, rev, err)
		}
		ackJSON, _ := json.Marshal(ack)
		if strings.Contains(strings.ToLower(string(ackJSON)), "correct") || strings.Contains(strings.ToLower(string(ackJSON)), "points") {
			t.Fatalf("AnswerAck leaked grading before close: %s", string(ackJSON))
		}

		// Player B answers wrong on R1..R4 and right on R5.
		pickB := wrongOpt(qs[r-1].CorrectOption)
		if r == 5 {
			pickB = qs[r-1].CorrectOption
		}
		_, rev, err = eng.SubmitAnswer(ctx, b.ID, "user-b", r, pickB)
		if err != nil || rev == nil {
			t.Fatalf("B submit R%d expected reveal, got rev=%v err=%v", r, rev, err)
		}
		if rev.CorrectOption != qs[r-1].CorrectOption {
			t.Fatalf("expected revealed correct option %s, got %s", qs[r-1].CorrectOption, rev.CorrectOption)
		}
		if r == 3 {
			if !rev.Players[0].Streak3 || rev.Players[0].PointsAwarded != 125 {
				t.Fatalf("expected 3x streak flag with NO bonus points (125), got %+v", rev.Players[0])
			}
		}
		if r == 5 && !rev.SameChoice {
			t.Fatalf("expected SameChoice=true on R5")
		}

		clock.Advance(DefaultReveal)
		st, _, res, err := eng.Advance(ctx, b.ID)
		if err != nil {
			t.Fatalf("Advance after R%d reveal: %v", r, err)
		}
		seenStates = append(seenStates, st)
		if st == StateInterval {
			clock.Advance(DefaultInterval)
			st2, _, _, err := eng.Advance(ctx, b.ID)
			if err != nil || st2 != StateRoundActive {
				t.Fatalf("expected interval -> round_active R4, got %s (%v)", st2, err)
			}
			seenStates = append(seenStates, "after_interval:R4")
		} else if st == StateClimaxIntro {
			clock.Advance(DefaultClimaxIntro)
			st2, _, _, err := eng.Advance(ctx, b.ID)
			if err != nil || st2 != StateRoundActive {
				t.Fatalf("expected climax_intro -> round_active R5, got %s (%v)", st2, err)
			}
			seenStates = append(seenStates, "after_climax:R5")
		} else if r == 5 {
			if res == nil || res.State != StateCompleted || res.FinishReason != ReasonCompleted {
				t.Fatalf("unexpected final result: %+v", res)
			}
			if res.Players[0].Score != MaxMatchScore || res.Players[1].Score != 250 {
				t.Fatalf("expected scores 750 vs 250, got %+v", res.Players)
			}
		}
	}
	if *settled != 1 {
		t.Fatalf("expected exactly 1 settlement call, got %d", *settled)
	}
	joined := strings.Join(seenStates, ",")
	if !strings.Contains(joined, "interval,after_interval:R4,climax_intro,after_climax:R5,completed") {
		t.Fatalf("unexpected state sequence: %s", joined)
	}
}

func TestLateAnswer(t *testing.T) {
	ctx := context.Background()
	eng, _, clock, _ := newTestHarness(t)
	b := createStartedBattle(t, eng, clock)

	clock.Advance(RoundDuration + time.Millisecond)
	_, _, err := eng.SubmitAnswer(ctx, b.ID, "user-a", 1, "A")
	if !errors.Is(err, ErrLateAnswer) {
		t.Fatalf("expected ErrLateAnswer, got %v", err)
	}
}

func TestDoubleAnswer(t *testing.T) {
	ctx := context.Background()
	eng, _, clock, _ := newTestHarness(t)
	b := createStartedBattle(t, eng, clock)

	if _, _, err := eng.SubmitAnswer(ctx, b.ID, "user-a", 1, "A"); err != nil {
		t.Fatalf("first answer failed: %v", err)
	}
	if _, _, err := eng.SubmitAnswer(ctx, b.ID, "user-a", 1, "B"); !errors.Is(err, ErrAlreadyAnswered) {
		t.Fatalf("expected ErrAlreadyAnswered, got %v", err)
	}
}

func TestNonPlayerAnswer(t *testing.T) {
	ctx := context.Background()
	eng, _, clock, _ := newTestHarness(t)
	b := createStartedBattle(t, eng, clock)

	if _, _, err := eng.SubmitAnswer(ctx, b.ID, "intruder", 1, "A"); !errors.Is(err, ErrNotPlayer) {
		t.Fatalf("expected ErrNotPlayer, got %v", err)
	}
	if _, err := eng.GetSnapshot(ctx, b.ID, "intruder"); !errors.Is(err, ErrNotPlayer) {
		t.Fatalf("expected ErrNotPlayer on snapshot, got %v", err)
	}
}

func TestWrongRound(t *testing.T) {
	ctx := context.Background()
	eng, _, clock, _ := newTestHarness(t)
	b := createStartedBattle(t, eng, clock)

	if _, _, err := eng.SubmitAnswer(ctx, b.ID, "user-a", 2, "A"); !errors.Is(err, ErrWrongRound) {
		t.Fatalf("expected ErrWrongRound, got %v", err)
	}
}

func TestBothPlayersTimeout(t *testing.T) {
	ctx := context.Background()
	eng, _, clock, _ := newTestHarness(t)
	b := createStartedBattle(t, eng, clock)

	clock.Advance(RoundDuration)
	st, rev, _, err := eng.Advance(ctx, b.ID)
	if err != nil || st != StateRoundReveal || rev == nil {
		t.Fatalf("expected round_reveal on timeout, got state=%s rev=%v err=%v", st, rev, err)
	}
	if rev.Players[0].PointsAwarded != 0 || rev.Players[1].PointsAwarded != 0 {
		t.Fatalf("expected 0 points for both timeouts, got %+v", rev.Players)
	}
	if rev.Players[0].ChosenOption != "" || rev.Players[1].ChosenOption != "" {
		t.Fatalf("expected empty chosen options on timeout")
	}
}

func TestTieBreakAndDraw(t *testing.T) {
	// Equal score (100 vs 100), A faster -> A wins via tie_time.
	a := Player{UserID: "user-a", Score: 500, CorrectResponseMs: 4200}
	b := Player{UserID: "user-b", Score: 500, CorrectResponseMs: 6500}
	w, reason := DetermineWinner(a, b)
	if w == nil || *w != "user-a" || reason != ReasonTieTime {
		t.Fatalf("expected user-a tie_time, got w=%v reason=%s", w, reason)
	}

	// Verify exact engine round timing tie-break: same speed bonus bucket (floor(25*t/15000))
	// but different response_ms! At t_left=14900ms vs 14500ms, both get floor(24.x)=24 bonus = 124 pts.
	ctx := context.Background()
	eng, _, clock, _ := newTestHarness(t)
	bt := createStartedBattle(t, eng, clock)
	qs := testQuestions()
	for r := 1; r <= 5; r++ {
		if r == 1 {
			clock.Advance(100 * time.Millisecond) // A: 14900ms left -> speed 24 (124 pts)
			_, _, err := eng.SubmitAnswer(ctx, bt.ID, "user-a", r, qs[r-1].CorrectOption)
			if err != nil {
				t.Fatal(err)
			}
			clock.Advance(400 * time.Millisecond) // B: 14500ms left -> speed 24 (124 pts)
			_, _, err = eng.SubmitAnswer(ctx, bt.ID, "user-b", r, qs[r-1].CorrectOption)
			if err != nil {
				t.Fatal(err)
			}
		} else {
			// Both wrong -> 0 pts
			_, _, _ = eng.SubmitAnswer(ctx, bt.ID, "user-a", r, wrongOpt(qs[r-1].CorrectOption))
			_, _, _ = eng.SubmitAnswer(ctx, bt.ID, "user-b", r, wrongOpt(qs[r-1].CorrectOption))
		}
		clock.Advance(DefaultReveal)
		st, _, res, err := eng.Advance(ctx, bt.ID)
		if err != nil {
			t.Fatal(err)
		}
		if st == StateInterval {
			clock.Advance(DefaultInterval)
			_, _, _, _ = eng.Advance(ctx, bt.ID)
		} else if st == StateClimaxIntro {
			clock.Advance(DefaultClimaxIntro)
			_, _, _, _ = eng.Advance(ctx, bt.ID)
		} else if r == 5 {
			if res == nil || res.WinnerUserID == nil || *res.WinnerUserID != "user-a" || res.FinishReason != ReasonTieTime {
				t.Fatalf("expected user-a tie_time win, got %+v", res)
			}
		}
	}

	// Exact draw: equal score AND equal correct_response_ms -> winner=nil, reason=draw
	w2, reason2 := DetermineWinner(
		Player{UserID: "user-a", Score: 300, CorrectResponseMs: 5000},
		Player{UserID: "user-b", Score: 300, CorrectResponseMs: 5000},
	)
	if w2 != nil || reason2 != ReasonDraw {
		t.Fatalf("expected draw, got w=%v reason=%s", w2, reason2)
	}
}

func TestDisconnectAndReturnAndClaimWinTooEarly(t *testing.T) {
	ctx := context.Background()
	eng, _, clock, settled := newTestHarness(t)
	b := createStartedBattle(t, eng, clock)

	// Cannot claim win while opponent connected.
	if _, err := eng.ClaimWin(ctx, b.ID, "user-a"); !errors.Is(err, ErrOpponentConnected) {
		t.Fatalf("expected ErrOpponentConnected, got %v", err)
	}

	grace, err := eng.Disconnect(ctx, b.ID, "user-b")
	if err != nil || grace == nil {
		t.Fatalf("Disconnect failed: %v", err)
	}
	// Repeating Disconnect must NOT extend original deadline.
	clock.Advance(5 * time.Second)
	grace2, _ := eng.Disconnect(ctx, b.ID, "user-b")
	if !grace2.Equal(*grace) {
		t.Fatalf("repeated disconnect moved grace deadline: %v -> %v", grace, grace2)
	}

	// Claim at +14.999s (too early!) -> ErrGraceNotExpired
	clock.Advance(9999 * time.Millisecond)
	if _, err := eng.ClaimWin(ctx, b.ID, "user-a"); !errors.Is(err, ErrGraceNotExpired) {
		t.Fatalf("expected ErrGraceNotExpired at 14.999s, got %v", err)
	}

	// User B reconnects just before expiry -> clears disconnect -> ClaimWin rejected!
	if err := eng.Reconnect(ctx, b.ID, "user-b"); err != nil {
		t.Fatalf("Reconnect failed: %v", err)
	}
	clock.Advance(5 * time.Second)
	if _, err := eng.ClaimWin(ctx, b.ID, "user-a"); !errors.Is(err, ErrOpponentConnected) {
		t.Fatalf("expected ErrOpponentConnected after reconnect, got %v", err)
	}

	// Now disconnect again and wait full 15s -> ClaimWin succeeds!
	if _, err := eng.Disconnect(ctx, b.ID, "user-b"); err != nil {
		t.Fatal(err)
	}
	clock.Advance(ReconnectWindow)
	res, err := eng.ClaimWin(ctx, b.ID, "user-a")
	if err != nil || res.State != StateForfeited || res.FinishReason != ReasonForfeit || res.WinnerUserID == nil || *res.WinnerUserID != "user-a" {
		t.Fatalf("expected forfeit win for user-a, got res=%+v err=%v", res, err)
	}
	if *settled != 1 {
		t.Fatalf("expected 1 settlement on forfeit, got %d", *settled)
	}
}

func TestServerRestartMidBattle(t *testing.T) {
	ctx := context.Background()
	store := NewMemStore()
	clock := NewFakeClock(time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	qs := testQuestions()

	eng1 := NewEngine(store, &fakeQuestionRepo{items: qs}, clock, DefaultConfig(), nil)
	b := createStartedBattle(t, eng1, clock)

	// Play Round 1 partially on eng1.
	clock.Advance(1 * time.Second)
	if _, _, err := eng1.SubmitAnswer(ctx, b.ID, "user-a", 1, qs[0].CorrectOption); err != nil {
		t.Fatal(err)
	}

	// Simulate crash + brand new server Engine instance backed by the same persisted store!
	eng2 := NewEngine(store, &fakeQuestionRepo{items: qs}, clock, DefaultConfig(), nil)
	snap, err := eng2.GetSnapshot(ctx, b.ID, "user-b")
	if err != nil {
		t.Fatalf("restarted snapshot failed: %v", err)
	}
	if !snap.RivalAnswered || snap.MyChoiceSubmitted || snap.State != StateRoundActive || snap.Round != 1 {
		t.Fatalf("unexpected state after restart: %+v", snap)
	}

	// User B submits on restarted eng2 -> reveals cleanly with User A's persisted answer!
	clock.Advance(2 * time.Second)
	_, rev, err := eng2.SubmitAnswer(ctx, b.ID, "user-b", 1, wrongOpt(qs[0].CorrectOption))
	if err != nil || rev == nil {
		t.Fatalf("submit after restart failed: rev=%v err=%v", rev, err)
	}
	if rev.Players[0].PointsAwarded <= 0 || rev.Players[1].PointsAwarded != 0 {
		t.Fatalf("unexpected reveal scores after restart: %+v", rev.Players)
	}
}

func TestFinishBattleTwiceIdempotent(t *testing.T) {
	ctx := context.Background()
	eng, _, clock, settled := newTestHarness(t)
	b := createStartedBattle(t, eng, clock)
	qs := testQuestions()

	for r := 1; r <= 5; r++ {
		_, _, _ = eng.SubmitAnswer(ctx, b.ID, "user-a", r, qs[r-1].CorrectOption)
		_, _, _ = eng.SubmitAnswer(ctx, b.ID, "user-b", r, wrongOpt(qs[r-1].CorrectOption))
		if r < 5 {
			clock.Advance(DefaultReveal)
			st, _, _, _ := eng.Advance(ctx, b.ID)
			if st == StateInterval {
				clock.Advance(DefaultInterval)
				_, _, _, _ = eng.Advance(ctx, b.ID)
			} else if st == StateClimaxIntro {
				clock.Advance(DefaultClimaxIntro)
				_, _, _, _ = eng.Advance(ctx, b.ID)
			}
		}
	}

	res1, fresh1, err := eng.FinishBattle(ctx, b.ID)
	if err != nil || !fresh1 {
		t.Fatalf("first finish failed: fresh=%v err=%v", fresh1, err)
	}
	clock.Advance(10 * time.Minute)
	res2, fresh2, err := eng.FinishBattle(ctx, b.ID)
	if err != nil || fresh2 {
		t.Fatalf("second finish must be idempotent: fresh=%v err=%v", fresh2, err)
	}
	if !res1.FinishedAt.Equal(res2.FinishedAt) || !res1.SettledAt.Equal(res2.SettledAt) {
		t.Fatalf("second finish mutated timestamps: %v vs %v", res1, res2)
	}
	if *settled != 1 {
		t.Fatalf("expected settlement hook called strictly once, got %d", *settled)
	}
}

// Live PostgreSQL integration test: runs when DATABASE_URL is set.
func TestPostgresFullLifecycleAndRestart(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set; skipping live Postgres integration test")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	defer pool.Close()

	var heroP, heroN string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE slug='prabhas'`).Scan(&heroP); err != nil {
		t.Fatalf("fetch hero prabhas: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE slug='jr-ntr'`).Scan(&heroN); err != nil {
		t.Fatalf("fetch hero jr-ntr: %v", err)
	}

	var uA, uB string
	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	_ = pool.QueryRow(ctx, `INSERT INTO users (handle, handle_lower, selected_hero_id, account_type) VALUES ($1, $2, $3::uuid, 'saved') RETURNING id::text`,
		"TstA_"+suffix, "tsta_"+suffix, heroP).Scan(&uA)
	_ = pool.QueryRow(ctx, `INSERT INTO users (handle, handle_lower, selected_hero_id, account_type) VALUES ($1, $2, $3::uuid, 'saved') RETURNING id::text`,
		"TstB_"+suffix, "tstb_"+suffix, heroN).Scan(&uB)

	store := NewPgStore(pool)
	qRepo := questions.NewPgRepository(pool)
	clock := NewFakeClock(time.Now().UTC())
	settled := 0
	eng1 := NewEngine(store, qRepo, clock, DefaultConfig(), func(context.Context, Result, BattleState) error {
		settled++
		return nil
	})

	b, err := eng1.CreateBattle(ctx, CreateBattleInput{
		Mode: "quiz_1v1", IsRanked: true,
		PlayerA: PlayerSpec{UserID: uA, HeroID: heroP, AccountType: "saved"},
		PlayerB: PlayerSpec{UserID: uB, HeroID: heroN, AccountType: "saved"},
	})
	if err != nil {
		t.Fatalf("CreateBattle PG: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM battles WHERE id::text = $1`, b.ID)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id::text IN ($1, $2)`, uA, uB)
	}()

	_, _ = eng1.StartCountdown(ctx, b.ID)
	clock.Advance(DefaultCountdown)
	_, _, _, err = eng1.Advance(ctx, b.ID)
	if err != nil {
		t.Fatalf("Advance R1 PG: %v", err)
	}

	// Simulate server restart mid-battle with brand-new PgStore + Engine!
	eng2 := NewEngine(NewPgStore(pool), qRepo, clock, DefaultConfig(), func(context.Context, Result, BattleState) error {
		settled++
		return nil
	})
	st, err := store.LoadBattle(ctx, b.ID)
	if err != nil {
		t.Fatalf("LoadBattle PG: %v", err)
	}
	for r := 1; r <= 5; r++ {
		c := st.RoundByNo(r).Question.CorrectOption
		if _, _, err := eng2.SubmitAnswer(ctx, b.ID, uA, r, c); err != nil {
			t.Fatalf("A submit R%d PG: %v", r, err)
		}
		if _, _, err := eng2.SubmitAnswer(ctx, b.ID, uB, r, wrongOpt(c)); err != nil {
			t.Fatalf("B submit R%d PG: %v", r, err)
		}
		clock.Advance(DefaultReveal)
		next, _, _, err := eng2.Advance(ctx, b.ID)
		if err != nil {
			t.Fatalf("Advance R%d PG: %v", r, err)
		}
		if next == StateInterval {
			clock.Advance(DefaultInterval)
			_, _, _, _ = eng2.Advance(ctx, b.ID)
		} else if next == StateClimaxIntro {
			clock.Advance(DefaultClimaxIntro)
			_, _, _, _ = eng2.Advance(ctx, b.ID)
		}
	}

	// Double finish must remain idempotent in PG.
	_, fresh, err := eng2.FinishBattle(ctx, b.ID)
	if err != nil || fresh || settled != 1 {
		t.Fatalf("expected idempotent already-settled result, fresh=%v settled=%d err=%v", fresh, settled, err)
	}

	// Verify 30-day no-repeat: second battle between same players must pick DIFFERENT questions (since 15 TEST rows exist).
	b2, err := eng2.CreateBattle(ctx, CreateBattleInput{
		Mode: "quiz_1v1", IsRanked: true,
		PlayerA: PlayerSpec{UserID: uA, HeroID: heroP, AccountType: "saved"},
		PlayerB: PlayerSpec{UserID: uB, HeroID: heroN, AccountType: "saved"},
	})
	if err != nil {
		t.Fatalf("CreateBattle 2 PG: %v", err)
	}
	defer func() { _, _ = pool.Exec(ctx, `DELETE FROM battles WHERE id::text = $1`, b2.ID) }()
	st2, _ := store.LoadBattle(ctx, b2.ID)
	firstSet := map[string]bool{}
	for _, r := range st.Rounds {
		firstSet[r.Question.ID] = true
	}
	for _, r := range st2.Rounds {
		if firstSet[r.Question.ID] {
			t.Fatalf("question %s repeated inside 30-day window despite 15 unused rows!", r.Question.ID)
		}
	}
}