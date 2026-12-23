package studio

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/moderation"
	"tfi-yuvatha/backend/internal/scoring"
)

func TestSweeperExactlyOnceConcurrentAndRestart(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var h1 string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 1`).Scan(&h1); err != nil {
		t.Fatal(err)
	}

	var userIDs, creationIDs []string
	mkUser := func(handle, acct string) string {
		var uid string
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE handle_lower = LOWER($1)`, handle)
		if err := pool.QueryRow(ctx, `
			INSERT INTO users (handle, handle_lower, selected_hero_id, account_type, role, status)
			VALUES ($1, LOWER($1), $2::uuid, $3, 'user', 'active') RETURNING id::text
		`, handle, h1, acct).Scan(&uid); err != nil {
			t.Fatal(err)
		}
		userIDs = append(userIDs, uid)
		return uid
	}
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM score_ledger WHERE user_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM community_votes WHERE user_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM release_clashes WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM dream_cast_picks WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM dream_casts WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM fan_court_cases WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM studio_creations WHERE id::text = ANY($1) OR creator_id::text = ANY($2)`, creationIDs, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id::text = ANY($1)`, userIDs)
	}()

	uA := mkUser("TEST_SWP_A", "saved")
	uB := mkUser("TEST_SWP_B", "saved")
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, scoring.IST)
	clk := battle.NewFakeClock(now)

	// Create 1 expired Fan Court (with 10 votes: 8 SIDE_A, 2 SIDE_B) and 1 future Fan Court.
	var fcExp, fcOpen string
	_ = pool.QueryRow(ctx, `
		INSERT INTO studio_creations (type, creator_id, title, visibility, status, vote_count, opens_at, closes_at, published_at, created_at)
		VALUES ('fan_court', $1::uuid, 'TEST Sweep Expired', 'everyone', 'published', 10, $2, $3, $2, $2) RETURNING id::text
	`, uA, now.Add(-49*time.Hour), now.Add(-1*time.Minute)).Scan(&fcExp)
	_ = pool.QueryRow(ctx, `
		INSERT INTO studio_creations (type, creator_id, title, visibility, status, opens_at, closes_at, published_at, created_at)
		VALUES ('fan_court', $1::uuid, 'TEST Sweep StillOpen', 'everyone', 'published', $2, $3, $2, $2) RETURNING id::text
	`, uA, now.Add(-1*time.Hour), now.Add(24*time.Hour)).Scan(&fcOpen)
	creationIDs = append(creationIDs, fcExp, fcOpen)

	_, _ = pool.Exec(ctx, `
		INSERT INTO fan_court_cases (creation_id, question, side_a_label, side_b_label, side_a_argument, side_b_argument, side_a_lawyer_id, side_b_lawyer_id)
		VALUES ($1::uuid, 'TEST Q1', 'A', 'B', 'Arg A', 'Arg B', $2::uuid, $3::uuid),
		       ($4::uuid, 'TEST Q2', 'A', 'B', 'Arg A', 'Arg B', $2::uuid, $3::uuid)
	`, fcExp, uA, uB, fcOpen)

	for i := 0; i < 10; i++ {
		vu := mkUser(fmt.Sprintf("TEST_SWP_V%d", i), "saved")
		ch := "SIDE_A"
		if i >= 8 {
			ch = "SIDE_B"
		}
		_, _ = pool.Exec(ctx, `
			INSERT INTO community_votes (target_type, target_id, user_id, choice, created_at)
			VALUES ('creation', $1::uuid, $2::uuid, $3, $4)
		`, fcExp, vu, ch, now.Add(-10*time.Minute))
	}

	// Simulate two independent instances sweeping concurrently, then a restart sweeping again.
	inst1 := NewService(pool, moderation.DefaultFilter(), clk)
	inst2 := NewService(pool, moderation.DefaultFilter(), clk)

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 2 {
		for _, inst := range []*Service{inst1, inst2} {
			wg.Add(1)
			go func(s *Service) {
				defer wg.Done()
				_, err := s.SweepExpired(ctx)
				errs <- err
			}(inst)
		}
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatalf("concurrent sweeper error: %v", e)
		}
	}

	// Simulated restart sweeper pass.
	restarted := NewService(pool, moderation.DefaultFilter(), clk)
	if _, err := restarted.SweepExpired(ctx); err != nil {
		t.Fatalf("restart sweeper error: %v", err)
	}

	var expStatus, openStatus, verdict string
	_ = pool.QueryRow(ctx, `SELECT status FROM studio_creations WHERE id = $1::uuid`, fcExp).Scan(&expStatus)
	_ = pool.QueryRow(ctx, `SELECT status FROM studio_creations WHERE id = $1::uuid`, fcOpen).Scan(&openStatus)
	_ = pool.QueryRow(ctx, `SELECT verdict FROM fan_court_cases WHERE creation_id = $1::uuid`, fcExp).Scan(&verdict)
	if expStatus != StatusClosed || openStatus != StatusPublished || verdict != "SIDE_A" {
		t.Fatalf("unexpected statuses: exp=%s open=%s verdict=%s", expStatus, openStatus, verdict)
	}

	var winRows, winPts int
	var war bool
	_ = pool.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(points), 0), COALESCE(BOOL_OR(counts_for_war), FALSE)
		FROM score_ledger WHERE idempotency_key = $1
	`, "studio:win:"+fcExp).Scan(&winRows, &winPts, &war)
	if winRows != 1 || winPts != 50 || war {
		t.Fatalf("expected 1 winner award of 50 pts (war=false), got rows=%d pts=%d war=%v", winRows, winPts, war)
	}
}