package studio

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/moderation"
	"tfi-yuvatha/backend/internal/scoring"
)

func TestReleaseClashWindowBoundariesIST(t *testing.T) {
	cases := []struct {
		name   string
		ist    time.Time
		active bool
	}{
		{"Thu noon", time.Date(2026, 12, 24, 12, 0, 0, 0, scoring.IST), false},
		{"Fri 17:59:59", time.Date(2026, 12, 25, 17, 59, 59, 0, scoring.IST), false},
		{"Fri 18:00:00", time.Date(2026, 12, 25, 18, 0, 0, 0, scoring.IST), true},
		{"Sat 12:00:00", time.Date(2026, 12, 26, 12, 0, 0, 0, scoring.IST), true},
		{"Sun 23:59:59", time.Date(2026, 12, 27, 23, 59, 59, 0, scoring.IST), true},
		{"Mon 00:00:00", time.Date(2026, 12, 28, 0, 0, 0, 0, scoring.IST), false},
	}
	for _, tc := range cases {
		op, cl, active := ReleaseClashWindow(tc.ist)
		if active != tc.active {
			t.Fatalf("%s: expected active=%v got %v (opens=%s closes=%s)", tc.name, tc.active, active, op.In(scoring.IST), cl.In(scoring.IST))
		}
		if op.In(scoring.IST).Weekday() != time.Friday || op.In(scoring.IST).Hour() != 18 {
			t.Fatalf("%s: expected Fri 18:00 IST open, got %s", tc.name, op.In(scoring.IST))
		}
		if cl.In(scoring.IST).Weekday() != time.Monday || cl.In(scoring.IST).Hour() != 0 {
			t.Fatalf("%s: expected Mon 00:00 IST close, got %s", tc.name, cl.In(scoring.IST))
		}
	}
}

func TestPhase6DreamCastDraftAndReleaseClash(t *testing.T) {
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

	var userIDs, creationIDs, roomIDs []string
	mkUser := func(handle, acct, role string) (string, string) {
		var uid string
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE handle_lower = LOWER($1)`, handle)
		if err := pool.QueryRow(ctx, `
			INSERT INTO users (handle, handle_lower, selected_hero_id, account_type, role, status)
			VALUES ($1, LOWER($1), $2::uuid, $3, $4, 'active') RETURNING id::text
		`, handle, h1, acct, role).Scan(&uid); err != nil {
			t.Fatal(err)
		}
		tok, hash, _ := auth.GenerateSessionToken()
		_, _ = pool.Exec(ctx, `INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1::uuid, $2, $3)`, uid, hash, time.Now().Add(time.Hour))
		userIDs = append(userIDs, uid)
		return uid, tok
	}
	mkFriend := func(a, b string) {
		lo, hi := orderPair(a, b)
		_, _ = pool.Exec(ctx, `
			INSERT INTO friendships (user_low_id, user_high_id, requester_id, status)
			VALUES ($1::uuid, $2::uuid, $1::uuid, 'accepted')
			ON CONFLICT (user_low_id, user_high_id) DO UPDATE SET status = 'accepted'
		`, lo, hi)
	}

	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM score_ledger WHERE user_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM moderation_actions WHERE admin_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM moderation_reports WHERE reporter_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM community_votes WHERE user_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM one_tap_comments WHERE user_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM release_clashes WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM draft_picks WHERE room_id::text = ANY($1)`, roomIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM draft_rooms WHERE id::text = ANY($1) OR player_a_id::text = ANY($2)`, roomIDs, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM dream_cast_picks WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM dream_casts WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM studio_creations WHERE id::text = ANY($1) OR creator_id::text = ANY($2)`, creationIDs, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM friendships WHERE user_low_id::text = ANY($1) OR user_high_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id::text = ANY($1)`, userIDs)
	}()

	// Pick real catalog rows (guaranteed present from data/talent.csv).
	findTal := func(role, order string) (string, string, int) {
		var id, name string
		var cost int
		if err := pool.QueryRow(ctx, `SELECT id::text, name, coin_cost FROM dream_cast_talent WHERE active = TRUE AND role = $1 ORDER BY coin_cost `+order+`, name ASC LIMIT 1`, role).Scan(&id, &name, &cost); err != nil {
			t.Fatalf("missing talent %s: %v", role, err)
		}
		return id, name, cost
	}
	findTalByName := func(role, name string) string {
		var id string
		if err := pool.QueryRow(ctx, `SELECT id::text FROM dream_cast_talent WHERE active = TRUE AND role = $1 AND name = $2 LIMIT 1`, role, name).Scan(&id); err != nil {
			t.Fatalf("missing %s (%s): %v", name, role, err)
		}
		return id
	}

	heroCheap, _, _ := findTal("HERO", "ASC")
	heroineCheap, _, _ := findTal("HEROINE", "ASC")
	villainCheap, _, _ := findTal("VILLAIN", "ASC")
	directorCheap, _, _ := findTal("DIRECTOR", "ASC")
	musicCheap, _, _ := findTal("MUSIC", "ASC")
	comedianCheap, _, _ := findTal("COMEDIAN", "ASC")
	sup1Cheap, sup1Name, _ := findTal("SUPPORTING", "ASC")
	var sup2Cheap string
	_ = pool.QueryRow(ctx, `SELECT id::text FROM dream_cast_talent WHERE active = TRUE AND role = 'SUPPORTING' AND LOWER(name) <> LOWER($1) ORDER BY coin_cost ASC, name ASC LIMIT 1`, sup1Name).Scan(&sup2Cheap)

	heroRich, _, _ := findTal("HERO", "DESC")
	heroineRich, _, _ := findTal("HEROINE", "DESC")
	villainRich, _, _ := findTal("VILLAIN", "DESC")
	directorRich, _, _ := findTal("DIRECTOR", "DESC")
	musicRich, _, _ := findTal("MUSIC", "DESC")

	prakashVillain := findTalByName("VILLAIN", "Prakash Raj")
	prakashSup := findTalByName("SUPPORTING", "Prakash Raj")

	// Start on Thursday 2026-12-24 12:00 IST (outside public Fri 18:00 window).
	clk := battle.NewFakeClock(time.Date(2026, 12, 24, 12, 0, 0, 0, scoring.IST))
	filter := moderation.DefaultFilter()
	_, _ = filter.LoadFromDB(ctx, pool)
	authSvc := auth.NewService(auth.NewPgRepository(pool), filter, nil, nil, 100)
	svc := NewService(pool, filter, clk)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	api := router.Group("/api/v1")
	authHandler := auth.NewHandler(authSvc, false)
	NewHandler(svc, authSvc).Register(api, authHandler.RequireAuth())

	do := func(method, path, tok string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tok})
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	uA, tA := mkUser("TEST_P6_OwnerA", "saved", "user")
	uB, tB := mkUser("TEST_P6_OwnerB", "saved", "user")
	_, tG := mkUser("TEST_P6_Guest", "guest", "user")
	_, tStr := mkUser("TEST_P6_Stranger", "saved", "user")
	_, tAdm := mkUser("TEST_P6_Admin", "saved", "admin")
	mkFriend(uA, uB)

	// --- 1. DREAM CAST ---
	basePicks := []map[string]string{
		{"slotKey": "HERO", "talentId": heroCheap},
		{"slotKey": "HEROINE", "talentId": heroineCheap},
		{"slotKey": "VILLAIN", "talentId": villainCheap},
		{"slotKey": "DIRECTOR", "talentId": directorCheap},
		{"slotKey": "MUSIC", "talentId": musicCheap},
	}

	// Missing required role.
	if w := do("POST", "/api/v1/studio/dream-cast", tA, map[string]any{
		"filmTitle": "TEST Missing", "visibility": "friends", "picks": basePicks[:4],
	}); w.Code != 400 {
		t.Fatalf("expected 400 missing role, got %d %s", w.Code, w.Body.String())
	}

	// Over budget (>100 coins from DB prices).
	if w := do("POST", "/api/v1/studio/dream-cast", tA, map[string]any{
		"filmTitle": "TEST Rich", "visibility": "friends",
		"picks": []map[string]string{
			{"slotKey": "HERO", "talentId": heroRich},
			{"slotKey": "HEROINE", "talentId": heroineRich},
			{"slotKey": "VILLAIN", "talentId": villainRich},
			{"slotKey": "DIRECTOR", "talentId": directorRich},
			{"slotKey": "MUSIC", "talentId": musicRich},
		},
	}); w.Code != 400 {
		t.Fatalf("expected 400 over budget, got %d %s", w.Code, w.Body.String())
	}

	// Duplicate talent NAME across different roles (Prakash Raj as VILLAIN and SUPPORTING_1).
	if w := do("POST", "/api/v1/studio/dream-cast", tA, map[string]any{
		"filmTitle": "TEST DupName", "visibility": "friends",
		"picks": []map[string]string{
			{"slotKey": "HERO", "talentId": heroCheap},
			{"slotKey": "HEROINE", "talentId": heroineCheap},
			{"slotKey": "VILLAIN", "talentId": prakashVillain},
			{"slotKey": "DIRECTOR", "talentId": directorCheap},
			{"slotKey": "MUSIC", "talentId": musicCheap},
			{"slotKey": "SUPPORTING_1", "talentId": prakashSup},
		},
	}); w.Code != 400 {
		t.Fatalf("expected 400 duplicate talent name, got %d %s", w.Code, w.Body.String())
	}

	// >3 genre tags and blocked word in genre tag.
	if w := do("POST", "/api/v1/studio/dream-cast", tA, map[string]any{
		"filmTitle": "TEST FourTags", "visibility": "friends",
		"genreTags": []string{"Mass", "Action", "Drama", "Thriller"},
		"picks":     basePicks,
	}); w.Code != 400 {
		t.Fatalf("expected 400 >3 tags, got %d %s", w.Code, w.Body.String())
	}
	if w := do("POST", "/api/v1/studio/dream-cast", tA, map[string]any{
		"filmTitle": "TEST SafeTag", "visibility": "friends",
		"genreTags": []string{"castewar"},
		"picks":     basePicks,
	}); w.Code != 422 {
		t.Fatalf("expected 422 safety blocked tag, got %d %s", w.Code, w.Body.String())
	}

	// Guest cannot publish to Everyone.
	if w := do("POST", "/api/v1/studio/dream-cast", tG, map[string]any{
		"filmTitle": "TEST GuestPub", "visibility": "everyone", "picks": basePicks,
	}); w.Code != 403 {
		t.Fatalf("expected 403 guest public, got %d %s", w.Code, w.Body.String())
	}

	// Full valid cast: 5 required + 1 comedian + 2 supporting + 3 tags.
	fullPicks := append(append([]map[string]string{}, basePicks...),
		map[string]string{"slotKey": "COMEDIAN", "talentId": comedianCheap},
		map[string]string{"slotKey": "SUPPORTING_1", "talentId": sup1Cheap},
		map[string]string{"slotKey": "SUPPORTING_2", "talentId": sup2Cheap},
	)
	wFilmA := do("POST", "/api/v1/studio/dream-cast", tA, map[string]any{
		"filmTitle": "TEST Film Alpha", "visibility": "everyone",
		"genreTags": []string{"Mass", "Action", "Heist"},
		"picks":     fullPicks,
	})
	if wFilmA.Code != 201 {
		t.Fatalf("expected 201 Film A, got %d %s", wFilmA.Code, wFilmA.Body.String())
	}
	var filmA CreationView
	_ = json.Unmarshal(wFilmA.Body.Bytes(), &filmA)
	creationIDs = append(creationIDs, filmA.ID)
	if filmA.Status != StatusInReview || len(filmA.DreamCast.Picks) != 8 || len(filmA.DreamCast.GenreTags) != 3 {
		t.Fatalf("bad Film A: status=%s picks=%d tags=%v", filmA.Status, len(filmA.DreamCast.Picks), filmA.DreamCast.GenreTags)
	}
	if w := do("POST", "/api/v1/admin/moderation/targets/creation/"+filmA.ID+"/decision", tAdm, map[string]string{"decision": "approve"}); w.Code != 200 {
		t.Fatalf("approve Film A failed: %d %s", w.Code, w.Body.String())
	}

	wFilmB := do("POST", "/api/v1/studio/dream-cast", tB, map[string]any{
		"filmTitle": "TEST Film Beta", "visibility": "everyone",
		"genreTags": []string{"Action", "Drama"},
		"picks":     basePicks,
	})
	if wFilmB.Code != 201 {
		t.Fatalf("expected 201 Film B, got %d %s", wFilmB.Code, wFilmB.Body.String())
	}
	var filmB CreationView
	_ = json.Unmarshal(wFilmB.Body.Bytes(), &filmB)
	creationIDs = append(creationIDs, filmB.ID)
	_ = do("POST", "/api/v1/admin/moderation/targets/creation/"+filmB.ID+"/decision", tAdm, map[string]string{"decision": "approve"})

	// --- 2. FANBASE DRAFT ---
	// Snake order verification.
	expectedSnake := []string{"A:HERO", "B:HERO", "B:VILLAIN", "A:VILLAIN", "A:DIRECTOR", "B:DIRECTOR", "B:MUSIC", "A:MUSIC"}
	for i, want := range expectedSnake {
		s, r := DraftTurnSpec(i)
		if s+":"+r != want {
			t.Fatalf("snake turn %d: want %s got %s:%s", i, want, s, r)
		}
	}

	wDr := do("POST", "/api/v1/studio/drafts", tA, map[string]string{"filmATitle": "TEST Draft A"})
	if wDr.Code != 201 {
		t.Fatalf("create draft failed: %d %s", wDr.Code, wDr.Body.String())
	}
	var drv DraftRoomView
	_ = json.Unmarshal(wDr.Body.Bytes(), &drv)
	roomIDs = append(roomIDs, drv.ID)
	if drv.InviteCode == nil || len(*drv.InviteCode) != 8 {
		t.Fatalf("expected 8-char invite code, got %v", drv.InviteCode)
	}
	// Self join blocked.
	if w := do("POST", "/api/v1/studio/drafts/join/"+*drv.InviteCode, tA, map[string]string{"filmBTitle": "Self"}); w.Code != 409 {
		t.Fatalf("expected 409 self join, got %d", w.Code)
	}
	// Friend joins -> turn 0 is A (HERO).
	wJ := do("POST", "/api/v1/studio/drafts/join/"+*drv.InviteCode, tB, map[string]string{"filmBTitle": "TEST Draft B"})
	if wJ.Code != 200 {
		t.Fatalf("join draft failed: %d %s", wJ.Code, wJ.Body.String())
	}
	// Wrong turn (B tries turn 0).
	if w := do("POST", "/api/v1/studio/drafts/"+drv.ID+"/pick", tB, map[string]any{"turnIndex": 0, "talentId": heroCheap}); w.Code != 409 {
		t.Fatalf("expected 409 wrong turn, got %d %s", w.Code, w.Body.String())
	}
	// Concurrent two picks at once for turn 0 by A: strictly 1 succeeds!
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, tid := range []string{heroCheap, heroRich} {
		wg.Add(1)
		go func(idx int, tID string) {
			defer wg.Done()
			w := do("POST", "/api/v1/studio/drafts/"+drv.ID+"/pick", tA, map[string]any{"turnIndex": 0, "talentId": tID})
			codes[idx] = w.Code
		}(i, tid)
	}
	wg.Wait()
	if !((codes[0] == 200 && codes[1] == 409) || (codes[1] == 200 && codes[0] == 409)) {
		t.Fatalf("expected exactly one 200 and one 409 in concurrent pick race, got %v", codes)
	}
	// Verify already taken card rejected on turn 1 (B tries same hero as turn 0).
	wSnap := do("GET", "/api/v1/studio/drafts/"+drv.ID, tB, nil)
	_ = json.Unmarshal(wSnap.Body.Bytes(), &drv)
	takenHero := drv.Picks[0].TalentID
	if w := do("POST", "/api/v1/studio/drafts/"+drv.ID+"/pick", tB, map[string]any{"turnIndex": 1, "talentId": takenHero}); w.Code != 409 {
		t.Fatalf("expected 409 card taken, got %d %s", w.Code, w.Body.String())
	}

	// Disconnect timeout simulation: advance clock 25s -> server auto-picks turn 1!
	clk.Advance(25 * time.Second)
	wRec := do("GET", "/api/v1/studio/drafts/"+drv.ID, tA, nil)
	_ = json.Unmarshal(wRec.Body.Bytes(), &drv)
	if len(drv.Picks) < 2 || !drv.Picks[1].AutoPicked {
		t.Fatalf("expected auto-pick on turn 1 after 25s disconnect, got picks=%+v", drv.Picks)
	}
	// Advance clock 180s -> server finishes all remaining picks -> state ready + creationId!
	clk.Advance(180 * time.Second)
	wDone := do("GET", "/api/v1/studio/drafts/"+drv.ID, tA, nil)
	_ = json.Unmarshal(wDone.Body.Bytes(), &drv)
	if drv.State != "ready" || drv.CreationID == nil || len(drv.Picks) != 8 {
		t.Fatalf("expected ready draft with 8 picks, got state=%s picks=%d cid=%v", drv.State, len(drv.Picks), drv.CreationID)
	}
	creationIDs = append(creationIDs, *drv.CreationID)

	// Draft friends vote: stranger blocked, players self-vote blocked, friend blind before vote!
	if w := do("GET", "/api/v1/studio/creations/"+*drv.CreationID, tStr, nil); w.Code != 403 {
		t.Fatalf("expected 403 stranger on friends draft vote, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/studio/creations/"+*drv.CreationID+"/votes", tA, map[string]string{"targetType": "creation", "choice": "FILM_A"}); w.Code != 409 {
		t.Fatalf("expected 409 player A self-vote, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/studio/creations/"+*drv.CreationID+"/votes", tB, map[string]string{"targetType": "creation", "choice": "FILM_B"}); w.Code != 409 {
		t.Fatalf("expected 409 player B self-vote, got %d", w.Code)
	}
	uFr, tFr := mkUser("TEST_P6_Friend1", "saved", "user")
	mkFriend(uA, uFr)
	wBlind := do("GET", "/api/v1/studio/creations/"+*drv.CreationID, tFr, nil)
	var dcv CreationView
	_ = json.Unmarshal(wBlind.Body.Bytes(), &dcv)
	if !dcv.Blind || dcv.CreatorHandle != nil || dcv.Draft.FilmAOwner != nil || dcv.Draft.FilmAVotes != nil {
		t.Fatalf("draft vote leaked identity/totals before vote: %s", wBlind.Body.String())
	}
	if w := do("POST", "/api/v1/studio/creations/"+*drv.CreationID+"/votes", tFr, map[string]string{"targetType": "creation", "choice": "FILM_A"}); w.Code != 200 {
		t.Fatalf("friend draft vote failed: %d %s", w.Code, w.Body.String())
	}

	// --- 3. RELEASE CLASH ---
	// Guest public clash blocked.
	if w := do("POST", "/api/v1/studio/release-clash", tG, map[string]string{"filmAId": filmA.ID, "filmBId": filmB.ID, "visibility": "everyone"}); w.Code != 403 {
		t.Fatalf("expected 403 guest public clash, got %d", w.Code)
	}
	// Self-clash (same owner / film) rejected.
	if w := do("POST", "/api/v1/studio/release-clash", tA, map[string]string{"filmAId": filmA.ID, "filmBId": filmA.ID, "visibility": "friends"}); w.Code != 400 {
		t.Fatalf("expected 400 same film clash, got %d", w.Code)
	}
	// Create public clash -> awaits opponent consent!
	wPub := do("POST", "/api/v1/studio/release-clash", tA, map[string]string{"filmAId": filmA.ID, "filmBId": filmB.ID, "visibility": "everyone"})
	if wPub.Code != 201 {
		t.Fatalf("create public clash failed: %d %s", wPub.Code, wPub.Body.String())
	}
	var rcPub CreationView
	_ = json.Unmarshal(wPub.Body.Bytes(), &rcPub)
	creationIDs = append(creationIDs, rcPub.ID)
	if rcPub.Status != StatusAwaitingOpponent || rcPub.ReleaseClash.OpponentStatus != "pending" {
		t.Fatalf("expected awaiting_opponent, got status=%s opp=%s", rcPub.Status, rcPub.ReleaseClash.OpponentStatus)
	}
	// Voting and admin approval blocked without opponent consent!
	if w := do("POST", "/api/v1/studio/creations/"+rcPub.ID+"/votes", tStr, map[string]string{"targetType": "creation", "choice": "FILM_A"}); w.Code != 409 {
		t.Fatalf("expected 409 voting before consent, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/admin/moderation/targets/creation/"+rcPub.ID+"/decision", tAdm, map[string]string{"decision": "approve"}); w.Code != 409 {
		t.Fatalf("expected 409 admin approve before consent, got %d", w.Code)
	}
	// Creator cannot respond on behalf of opponent.
	if w := do("POST", "/api/v1/studio/release-clash/"+rcPub.ID+"/respond", tA, map[string]string{"action": "accept"}); w.Code != 403 {
		t.Fatalf("expected 403 non-opponent consent, got %d", w.Code)
	}
	// Opponent accepts -> enters in_review; admin approves on Thursday -> scheduled until Fri 18:00 IST!
	if w := do("POST", "/api/v1/studio/release-clash/"+rcPub.ID+"/respond", tB, map[string]string{"action": "accept"}); w.Code != 200 {
		t.Fatalf("opponent accept failed: %d %s", w.Code, w.Body.String())
	}
	if w := do("POST", "/api/v1/admin/moderation/targets/creation/"+rcPub.ID+"/decision", tAdm, map[string]string{"decision": "approve"}); w.Code != 200 {
		t.Fatalf("admin approve public clash failed: %d %s", w.Code, w.Body.String())
	}
	// Still Thursday -> voting blocked (WINDOW_NOT_OPEN)!
	if w := do("POST", "/api/v1/studio/creations/"+rcPub.ID+"/votes", tStr, map[string]string{"targetType": "creation", "choice": "FILM_A"}); w.Code != 409 {
		t.Fatalf("expected 409 before Fri 18:00 IST, got %d %s", w.Code, w.Body.String())
	}
	// Advance to Friday 18:00 IST -> open!
	clk.Set(time.Date(2026, 12, 25, 18, 0, 0, 0, scoring.IST))
	// Both owners self-vote blocked.
	if w := do("POST", "/api/v1/studio/creations/"+rcPub.ID+"/votes", tA, map[string]string{"targetType": "creation", "choice": "FILM_A"}); w.Code != 409 {
		t.Fatalf("expected 409 owner A self-vote, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/studio/creations/"+rcPub.ID+"/votes", tB, map[string]string{"targetType": "creation", "choice": "FILM_B"}); w.Code != 409 {
		t.Fatalf("expected 409 owner B self-vote, got %d", w.Code)
	}
	// Blind check before vote.
	wb := do("GET", "/api/v1/studio/creations/"+rcPub.ID, tStr, nil)
	var bView CreationView
	_ = json.Unmarshal(wb.Body.Bytes(), &bView)
	if !bView.Blind || bView.ReleaseClash.FilmAOwner != nil || bView.ReleaseClash.FilmAVotes != nil {
		t.Fatalf("release clash leaked owner/votes before vote: %s", wb.Body.String())
	}
	// Cast 10 votes (7 for FILM_A, 3 for FILM_B) so winner bonus (+50) qualifies!
	for i := 0; i < 10; i++ {
		_, tok := mkUser(fmt.Sprintf("TEST_P6_Voter_%d", i), "saved", "user")
		ch := "FILM_A"
		if i >= 7 {
			ch = "FILM_B"
		}
		if w := do("POST", "/api/v1/studio/creations/"+rcPub.ID+"/votes", tok, map[string]string{"targetType": "creation", "choice": ch}); w.Code != 200 {
			t.Fatalf("voter %d failed: %d %s", i, w.Code, w.Body.String())
		}
	}
	// Advance to Monday 00:00:00 IST -> closed & concurrent double settlement produces strictly 1 winner row!
	clk.Set(time.Date(2026, 12, 28, 0, 0, 0, 0, scoring.IST))
	var swg sync.WaitGroup
	for i := 0; i < 4; i++ {
		swg.Add(1)
		go func() {
			defer swg.Done()
			_ = svc.SettleIfExpired(ctx, rcPub.ID)
		}()
	}
	swg.Wait()

	var winRows, winPts int
	var anyWar bool
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(points), 0), COALESCE(BOOL_OR(counts_for_war), FALSE)
		FROM score_ledger
		WHERE idempotency_key = $1
	`, "studio:win:"+rcPub.ID).Scan(&winRows, &winPts, &anyWar); err != nil {
		t.Fatal(err)
	}
	if winRows != 1 || winPts != 50 || anyWar {
		t.Fatalf("expected 1 winner row = 50 pts (war=false), got rows=%d pts=%d war=%v", winRows, winPts, anyWar)
	}

	// Friends-only clash: starts immediately after consent & closes strictly at +48h.
	wFrC := do("POST", "/api/v1/studio/release-clash", tA, map[string]string{"filmAId": filmA.ID, "filmBId": filmB.ID, "visibility": "friends"})
	var rcFr CreationView
	_ = json.Unmarshal(wFrC.Body.Bytes(), &rcFr)
	creationIDs = append(creationIDs, rcFr.ID)
	if w := do("POST", "/api/v1/studio/release-clash/"+rcFr.ID+"/respond", tB, map[string]string{"action": "accept"}); w.Code != 200 {
		t.Fatalf("friends clash accept failed: %d %s", w.Code, w.Body.String())
	}
	// +47h59m still open.
	clk.Advance(47*time.Hour + 59*time.Minute)
	if w := do("POST", "/api/v1/studio/creations/"+rcFr.ID+"/votes", tFr, map[string]string{"targetType": "creation", "choice": "FILM_B"}); w.Code != 200 {
		t.Fatalf("expected vote allowed at 47h59m, got %d %s", w.Code, w.Body.String())
	}
	// +48h00m closed (use an accepted friend so friends check passes and window closure is tested).
	uFr2, tFr2 := mkUser("TEST_P6_Friend2", "saved", "user")
	mkFriend(uA, uFr2)
	clk.Advance(2 * time.Minute)
	if w := do("POST", "/api/v1/studio/creations/"+rcFr.ID+"/votes", tFr2, map[string]string{"targetType": "creation", "choice": "FILM_A"}); w.Code != 410 {
		t.Fatalf("expected 410 closed after 48h, got %d %s", w.Code, w.Body.String())
	}

	// Decline flow check.
	wDec := do("POST", "/api/v1/studio/release-clash", tA, map[string]string{"filmAId": filmA.ID, "filmBId": filmB.ID, "visibility": "friends"})
	var rcDec CreationView
	_ = json.Unmarshal(wDec.Body.Bytes(), &rcDec)
	creationIDs = append(creationIDs, rcDec.ID)
	if w := do("POST", "/api/v1/studio/release-clash/"+rcDec.ID+"/respond", tB, map[string]string{"action": "decline"}); w.Code != 200 {
		t.Fatalf("decline failed: %d", w.Code)
	}
	if w := do("POST", "/api/v1/studio/creations/"+rcDec.ID+"/votes", tFr, map[string]string{"targetType": "creation", "choice": "FILM_A"}); w.Code != 409 {
		t.Fatalf("expected 409 voting on declined clash, got %d", w.Code)
	}
}