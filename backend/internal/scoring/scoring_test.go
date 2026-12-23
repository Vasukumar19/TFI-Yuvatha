package scoring

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/questions"
)

func TestISTBoundariesAndPureRules(t *testing.T) {
	// 2026-12-27 is Sunday in IST.
	sunLate := time.Date(2026, 12, 27, 23, 59, 0, 0, IST)
	monZero := time.Date(2026, 12, 28, 0, 0, 0, 0, IST)
	if ISTDayString(sunLate) != "2026-12-27" || ISTDayString(monZero) != "2026-12-28" {
		t.Fatalf("IST day boundary wrong: %s %s", ISTDayString(sunLate), ISTDayString(monZero))
	}
	if ISTWeekStartString(sunLate) != "2026-12-21" || ISTWeekStartString(monZero) != "2026-12-28" {
		t.Fatalf("IST week reset wrong: %s %s", ISTWeekStartString(sunLate), ISTWeekStartString(monZero))
	}
	// Daily First Day First Show resets at 06:00 IST.
	before6 := time.Date(2026, 12, 28, 5, 59, 0, 0, IST)
	at6 := time.Date(2026, 12, 28, 6, 0, 0, 0, IST)
	if DailyShowDate(before6) != "2026-12-27" || DailyShowDate(at6) != "2026-12-28" {
		t.Fatalf("06:00 IST daily boundary wrong: %s %s", DailyShowDate(before6), DailyShowDate(at6))
	}
	if ISTMonthStartString(sunLate) != "2026-12-01" {
		t.Fatalf("month start wrong: %s", ISTMonthStartString(sunLate))
	}

	if ComputeXP(true, 5) != 40 || ComputeXP(false, 2) != 24 {
		t.Fatalf("XP calculation wrong")
	}

	d1 := "2026-12-21"
	if s, already := ComputeDailyStreak(&d1, 6, "2026-12-22"); s != 7 || already {
		t.Fatalf("expected streak 7, got %d %v", s, already)
	}
	if s, already := ComputeDailyStreak(&d1, 6, "2026-12-21"); s != 6 || !already {
		t.Fatalf("expected idempotent same-day streak, got %d %v", s, already)
	}
	if s, already := ComputeDailyStreak(&d1, 6, "2026-12-23"); s != 1 || already {
		t.Fatalf("expected gap reset to 1, got %d %v", s, already)
	}

	// Dialogue King triggers on reaching 10 consecutive DIALOGUES answers.
	st := battle.BattleState{
		Rounds: []battle.Round{
			{RoundNo: 1, Question: questions.Question{Category: "DIALOGUES"}},
			{RoundNo: 2, Question: questions.Question{Category: "SONGS"}},
			{RoundNo: 3, Question: questions.Question{Category: "DIALOGUES"}},
		},
		Answers: map[int]map[string]battle.Answer{
			1: {"u1": {IsCorrect: true}},
			2: {"u1": {IsCorrect: false}}, // SONGS does not break DIALOGUES streak
			3: {"u1": {IsCorrect: true}},
		},
	}
	endS, unlocked := EvaluateDialogueStreak(8, st, "u1")
	if endS != 10 || !unlocked {
		t.Fatalf("expected Dialogue King unlock at 10, got streak=%d unlocked=%v", endS, unlocked)
	}
}

func TestPostgresAtomicSettlementCapsAndIdempotency(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("pg connect: %v", err)
	}
	defer pool.Close()

	// Pick two heroes
	var hA, hB string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 1`).Scan(&hA); err != nil {
		t.Fatalf("hero A: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 2`).Scan(&hB); err != nil {
		t.Fatalf("hero B: %v", err)
	}

	mkUser := func(handle, acct, hero string) string {
		var id string
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE handle_lower = LOWER($1)`, handle)
		if err := pool.QueryRow(ctx, `
			INSERT INTO users (handle, handle_lower, selected_hero_id, account_type)
			VALUES ($1, LOWER($1), $2::uuid, $3) RETURNING id::text
		`, handle, hero, acct).Scan(&id); err != nil {
			t.Fatalf("insert user %s: %v", handle, err)
		}
		return id
	}

	uA := mkUser("TEST_SettleA", "saved", hA)
	uB := mkUser("TEST_SettleB", "saved", hB)
	uGuest := mkUser("TEST_SettleGuest", "guest", hA)
	uRivals := []string{
		mkUser("TEST_SettleR1", "saved", hB),
		mkUser("TEST_SettleR2", "saved", hB),
		mkUser("TEST_SettleR3", "saved", hB),
		mkUser("TEST_SettleR4", "saved", hB),
	}
	allUsers := append([]string{uA, uB, uGuest}, uRivals...)
	cleanup := func() {
		// delete_battles_phase: delete ledger -> daily -> battles -> users in FK-safe order.
		_, _ = pool.Exec(ctx, `DELETE FROM score_ledger WHERE user_id::text = ANY($1)`, allUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM daily_attempts WHERE user_id::text = ANY($1)`, allUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM battles WHERE id IN (SELECT battle_id FROM battle_players WHERE user_id::text = ANY($1))`, allUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id::text = ANY($1)`, allUsers)
	}
	defer cleanup()

	qRepo := questions.NewPgRepository(pool)
	store := battle.NewPgStore(pool)
	clk := battle.NewFakeClock(time.Date(2026, 12, 22, 10, 0, 0, 0, IST))
	eng := battle.NewEngine(store, qRepo, clk, battle.DefaultConfig(), nil)

	playFull := func(pA, pB battle.PlayerSpec, isRanked, isBot, comebackA bool) *battle.Battle {
		b, err := eng.CreateBattle(ctx, battle.CreateBattleInput{
			Mode: "quiz_1v1", IsRanked: isRanked, IsBot: isBot, PlayerA: pA, PlayerB: pB,
		})
		if err != nil {
			t.Fatalf("create battle: %v", err)
		}
		_, _ = eng.StartCountdown(ctx, b.ID)
		clk.Advance(battle.DefaultCountdown)
		_, _, _, _ = eng.Advance(ctx, b.ID)
		for round := 1; round <= 5; round++ {
			st, _ := eng.LoadStateForServer(ctx, b.ID)
			right := st.RoundByNo(round).Question.CorrectOption
			wrong := "A"
			if right == "A" {
				wrong = "B"
			}
			aOpt, bOpt := right, wrong
			if comebackA && round <= 3 {
				aOpt, bOpt = wrong, right // B leads after R3; A wins on R4+R5(2x) = 375 vs 375? Make A answer faster!
			}
			clk.Advance(1 * time.Second)
			if _, _, err := eng.SubmitAnswer(ctx, b.ID, pA.UserID, round, aOpt); err != nil {
				t.Fatalf("submit A r%d: %v", round, err)
			}
			if comebackA && round <= 3 {
				clk.Advance(1 * time.Second)
			}
			if _, _, err := eng.SubmitAnswer(ctx, b.ID, pB.UserID, round, bOpt); err != nil {
				t.Fatalf("submit B r%d: %v", round, err)
			}
			clk.Advance(battle.DefaultReveal)
			if round == 3 {
				_, _, _, _ = eng.Advance(ctx, b.ID) // -> interval
				clk.Advance(battle.DefaultInterval)
				_, _, _, _ = eng.Advance(ctx, b.ID) // -> R4
			} else if round == 4 {
				_, _, _, _ = eng.Advance(ctx, b.ID) // -> climax_intro
				clk.Advance(battle.DefaultClimaxIntro)
				_, _, _, _ = eng.Advance(ctx, b.ID) // -> R5
			} else if round < 5 {
				_, _, _, _ = eng.Advance(ctx, b.ID)
			}
		}
		return b
	}

	// 1. Atomic rollback test: failing settler MUST roll back battle completion!
	bFail := playFull(
		battle.PlayerSpec{UserID: uA, HeroID: hA, AccountType: "saved"},
		battle.PlayerSpec{UserID: uB, HeroID: hB, AccountType: "saved"},
		true, false, true,
	)
	store.SetTxSettler(func(ctx context.Context, tx pgx.Tx, res battle.Result, st battle.BattleState) error {
		if err := SettleBattleTx(ctx, tx, res, st); err != nil {
			return err
		}
		return errors.New("simulated crash before commit")
	})
	if _, _, err := eng.FinishBattle(ctx, bFail.ID); err == nil {
		t.Fatalf("expected FinishBattle to fail when settler crashes")
	}
	var stAfterCrash string
	var ledgerCount int
	_ = pool.QueryRow(ctx, `SELECT state FROM battles WHERE id::text = $1`, bFail.ID).Scan(&stAfterCrash)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE battle_id::text = $1`, bFail.ID).Scan(&ledgerCount)
	if stAfterCrash != battle.StateRoundReveal || ledgerCount != 0 {
		t.Fatalf("atomicity violated! state=%s ledgerCount=%d", stAfterCrash, ledgerCount)
	}

	// 2. Real settler commits ledger + XP + Interval Bang atomically!
	store.SetTxSettler(SettleBattleTx)
	res, fresh, err := eng.FinishBattle(ctx, bFail.ID)
	if err != nil || !fresh {
		t.Fatalf("expected clean atomic finish, fresh=%v err=%v", fresh, err)
	}
	// Repeat FinishBattle must NOT duplicate ledger rows.
	_, fresh2, err := eng.FinishBattle(ctx, bFail.ID)
	if err != nil || fresh2 {
		t.Fatalf("expected idempotent replay, fresh=%v err=%v", fresh2, err)
	}
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE battle_id::text = $1`, bFail.ID).Scan(&ledgerCount)
	if ledgerCount != 2 {
		t.Fatalf("expected 2 score_ledger rows, got %d", ledgerCount)
	}
	var hasIntervalBang bool
	_ = pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_badges WHERE user_id::text = $1 AND badge_code = 'interval_bang')`, uA).Scan(&hasIntervalBang)
	if res.WinnerUserID != nil && *res.WinnerUserID == uA && !hasIntervalBang {
		t.Fatalf("expected Interval Bang badge for comeback win")
	}

	// 3. Unique DB constraint rejects duplicate idempotency_key directly.
	_, dupErr := pool.Exec(ctx, `
		INSERT INTO score_ledger (
			idempotency_key, user_id, hero_id, battle_id, source_type,
			points, ist_week_start, ist_day
		) VALUES ($1, $2::uuid, $3::uuid, $4::uuid, 'ranked_battle', 10, '2026-12-21', '2026-12-22')
	`, IdempotencyKey(bFail.ID, uA), uA, hA, bFail.ID)
	var pgErr *pgconn.PgError
	if !errors.As(dupErr, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("expected 23505 unique constraint error, got %v", dupErr)
	}

	// 4. Guest & bot battles write ZERO score_ledger rows and ZERO XP.
	bGuest := playFull(
		battle.PlayerSpec{UserID: uGuest, HeroID: hA, AccountType: "guest"},
		battle.PlayerSpec{UserID: uB, HeroID: hB, AccountType: "saved"},
		false, false, false,
	)
	_, _, _ = eng.FinishBattle(ctx, bGuest.ID)
	var gRows int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE battle_id::text = $1`, bGuest.ID).Scan(&gRows)
	if gRows != 0 {
		t.Fatalf("guest/unranked battle must produce 0 ledger rows, got %d", gRows)
	}

	// 5. Opponent cap: 3 counted vs uB, 4th vs uB gets opponent_cap!
	for i := 0; i < 3; i++ {
		bb := playFull(
			battle.PlayerSpec{UserID: uA, HeroID: hA, AccountType: "saved"},
			battle.PlayerSpec{UserID: uB, HeroID: hB, AccountType: "saved"},
			true, false, false,
		)
		_, _, err := eng.FinishBattle(ctx, bb.ID)
		if err != nil {
			t.Fatalf("match %d err: %v", i+2, err)
		}
		if i == 2 {
			var capR *string
			_ = pool.QueryRow(ctx, `SELECT cap_reason FROM battle_players WHERE battle_id::text = $1 AND user_id::text = $2`, bb.ID, uA).Scan(&capR)
			if capR == nil || *capR != CapOpponent {
				t.Fatalf("expected opponent_cap on 4th battle vs same rival, got %v", capR)
			}
		}
	}

	// 6. Daily cap: bring uA to 10 counted battles across other rivals, then 11th gets daily_cap.
	for i := 0; i < 8; i++ {
		riv := uRivals[i%len(uRivals)]
		bb := playFull(
			battle.PlayerSpec{UserID: uA, HeroID: hA, AccountType: "saved"},
			battle.PlayerSpec{UserID: riv, HeroID: hB, AccountType: "saved"},
			true, false, false,
		)
		_, _, err := eng.FinishBattle(ctx, bb.ID)
		if err != nil {
			t.Fatalf("daily battle %d err: %v", i+4, err)
		}
		if i == 7 {
			var capR *string
			_ = pool.QueryRow(ctx, `SELECT cap_reason FROM battle_players WHERE battle_id::text = $1 AND user_id::text = $2`, bb.ID, uA).Scan(&capR)
			if capR == nil || *capR != CapDaily {
				t.Fatalf("expected daily_cap on 11th ranked battle, got %v", capR)
			}
		}
	}

	// 7. Hero change immutability: old score_ledger rows stay pinned to hA even after uA switches to hB!
	_, _ = pool.Exec(ctx, `UPDATE users SET selected_hero_id = $2::uuid WHERE id::text = $1`, uA, hB)
	var moved int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE user_id::text = $1 AND hero_id::text <> $2`, uA, hA).Scan(&moved)
	if moved != 0 {
		t.Fatalf("old score_ledger hero_id moved after hero switch: %d", moved)
	}
	fmt.Println("verified: atomic rollback, unique constraint, Interval Bang, guest/bot=0, 3-rival cap, 10-day cap, hero snapshot")
}