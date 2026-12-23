package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/platform/db"
	"tfi-yuvatha/backend/internal/questions"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required")
		os.Exit(1)
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect db: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Ensure two clearly marked TEST demo users exist.
	prabhasID, ntrID := mustGetHeroIDs(ctx, pool)
	userA := mustEnsureDemoUser(ctx, pool, "TEST_DemoFanA", prabhasID)
	userB := mustEnsureDemoUser(ctx, pool, "TEST_DemoFanB", ntrID)

	clock := battle.NewFakeClock(time.Now().UTC())
	cfg := battle.DefaultConfig()
	store := battle.NewPgStore(pool)
	qRepo := questions.NewPgRepository(pool)

	settlements := 0
	eng := battle.NewEngine(store, qRepo, clock, cfg, func(_ context.Context, res battle.Result, _ battle.BattleState) error {
		settlements++
		return nil
	})

	b, err := eng.CreateBattle(ctx, battle.CreateBattleInput{
		Mode:     "quiz_1v1",
		IsRanked: true,
		PlayerA:  battle.PlayerSpec{UserID: userA, HeroID: prabhasID, AccountType: "saved"},
		PlayerB:  battle.PlayerSpec{UserID: userB, HeroID: ntrID, AccountType: "saved"},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "create battle: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Battle %s created -> state=%s\n", b.ID, b.State)

	// Peek server-only loaded rounds ONLY so the demo bot can pick realistic options.
	st, err := store.LoadBattle(ctx, b.ID)
	if err != nil {
		panic(err)
	}

	cd, err := eng.StartCountdown(ctx, b.ID)
	if err != nil {
		panic(err)
	}
	fmt.Printf("StartCountdown -> state=%s (ends +%s)\n", cd.State, cfg.CountdownDuration)

	// Advance past 3s countdown into Round 1.
	clock.Advance(cfg.CountdownDuration)
	state, _, _, err := eng.Advance(ctx, b.ID)
	must(err)

	// Scripted answers: A gets all 5 right (fast), B misses R3 so A leads & wins.
	for round := 1; round <= battle.TotalRounds; round++ {
		snapA, err := eng.GetSnapshot(ctx, b.ID, userA)
		must(err)
		fmt.Printf("\n=== STATE: %s | ROUND %d/%d | %dX ===\n", state, snapA.Round, snapA.TotalRounds, snapA.Multiplier)
		fmt.Printf("Question (correct option hidden!): %s\n", snapA.ActiveQuestion.Prompt)

		correct := st.RoundByNo(round).Question.CorrectOption
		pickA := correct
		pickB := correct
		if round == 3 {
			pickB = wrongOption(correct)
		}

		// Player A answers after 2s; Player B answers after 6s (triggers immediate reveal).
		clock.Advance(2 * time.Second)
		ackA, revA, err := eng.SubmitAnswer(ctx, b.ID, userA, round, pickA)
		must(err)
		if revA != nil {
			panic("unexpected early reveal")
		}
		fmt.Printf("  TEST_DemoFanA submitted %s at +2s (ack accepted=%v, no correctness leaked)\n", pickA, ackA.Accepted)

		clock.Advance(4 * time.Second)
		_, rev, err := eng.SubmitAnswer(ctx, b.ID, userB, round, pickB)
		must(err)
		fmt.Printf("  TEST_DemoFanB submitted %s at +6s -> ROUND REVEAL! correct=%s sameChoice=%v\n", pickB, rev.CorrectOption, rev.SameChoice)
		for _, pr := range rev.Players {
			name := "TEST_DemoFanA"
			if pr.UserID == userB {
				name = "TEST_DemoFanB"
			}
			streakTag := ""
			if pr.Streak3 {
				streakTag = " [3X STREAK LINE - NO BONUS]"
			}
			fmt.Printf("    %s: choice=%s correct=%v base=%d speed=%d x%d => +%d (total=%d)%s\n",
				name, pr.ChosenOption, pr.IsCorrect, pr.BasePoints, pr.SpeedBonus, pr.Multiplier, pr.PointsAwarded, pr.NewTotalScore, streakTag)
		}

		// Advance past reveal phase -> next round / interval / climax_intro / completed.
		clock.Advance(cfg.RevealDuration)
		state, _, res, err := eng.Advance(ctx, b.ID)
		must(err)
		if state == battle.StateInterval {
			fmt.Printf("\n--- INTERVAL (after Round 3, %s) ---\n", cfg.IntervalDuration)
			clock.Advance(cfg.IntervalDuration)
			state, _, _, err = eng.Advance(ctx, b.ID)
			must(err)
			fmt.Printf("Interval done -> state=%s (Round 4 NOT skipped!)\n", state)
		} else if state == battle.StateClimaxIntro {
			fmt.Printf("\n--- CLIMAX INTRO (before Round 5 2X, %s) ---\n", cfg.ClimaxIntroDuration)
			clock.Advance(cfg.ClimaxIntroDuration)
			state, _, _, err = eng.Advance(ctx, b.ID)
			must(err)
		} else if res != nil {
			printResult(res, userA, userB, settlements)
		}
	}

	// Verify DB row count & idempotent second finish.
	_, fresh, err := eng.FinishBattle(ctx, b.ID)
	must(err)
	var ansCount int
	must(pool.QueryRow(ctx, `SELECT COUNT(*) FROM battle_answers WHERE battle_id::text = $1`, b.ID).Scan(&ansCount))
	fmt.Printf("Second FinishBattle fresh=%v, total settlements=%d, saved battle_answers rows=%d\n", fresh, settlements, ansCount)
}

func mustGetHeroIDs(ctx context.Context, pool *pgxpool.Pool) (string, string) {
	var p, n string
	must(pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE slug='prabhas'`).Scan(&p))
	must(pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE slug='jr-ntr'`).Scan(&n))
	return p, n
}

func mustEnsureDemoUser(ctx context.Context, pool *pgxpool.Pool, handle, heroID string) string {
	var id string
	err := pool.QueryRow(ctx, `
		INSERT INTO users (handle, handle_lower, selected_hero_id, hero_changed_at, account_type, role, status)
		VALUES ($1, $2, $3::uuid, NOW(), 'saved', 'user', 'active')
		ON CONFLICT (handle_lower) DO UPDATE SET updated_at = NOW()
		RETURNING id::text
	`, handle, strings.ToLower(handle), heroID).Scan(&id)
	must(err)
	return id
}

func wrongOption(correct string) string {
	if correct == "A" {
		return "B"
	}
	return "A"
}

func printResult(res *battle.Result, userA, userB string, settlements int) {
	winner := "DRAW"
	if res.WinnerUserID != nil {
		if *res.WinnerUserID == userA {
			winner = "TEST_DemoFanA"
		} else if *res.WinnerUserID == userB {
			winner = "TEST_DemoFanB"
		}
	}
	fmt.Printf("\n=== BATTLE %s ===\n", strings.ToUpper(res.State))
	fmt.Printf("Winner: %s | Reason: %s | Settlements run: %d\n", winner, res.FinishReason, settlements)
	for _, p := range res.Players {
		name := "TEST_DemoFanA"
		if p.UserID == userB {
			name = "TEST_DemoFanB"
		}
		fmt.Printf("  %s (Side %s): score=%d correct=%d correctRespMs=%d\n",
			name, p.Side, p.Score, p.CorrectCount, p.CorrectResponseMs)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}