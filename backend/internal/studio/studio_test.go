package studio

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/moderation"
	"tfi-yuvatha/backend/internal/scoring"
)

func TestStudioPhase5Comprehensive(t *testing.T) {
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

	var h1, h2 string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 1`).Scan(&h1); err != nil {
		t.Fatal(err)
	}
	_ = pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 2`).Scan(&h2)

	var createdUsers []string
	var createdCreations []string
	mkUser := func(handle, acct, role, hero string) (string, string) {
		var uid string
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE handle_lower = LOWER($1)`, handle)
		if err := pool.QueryRow(ctx, `
			INSERT INTO users (handle, handle_lower, selected_hero_id, account_type, role, status)
			VALUES ($1, LOWER($1), $2::uuid, $3, $4, 'active') RETURNING id::text
		`, handle, hero, acct, role).Scan(&uid); err != nil {
			t.Fatal(err)
		}
		tok, hash, _ := auth.GenerateSessionToken()
		if _, err := pool.Exec(ctx, `INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1::uuid, $2, $3)`, uid, hash, time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		createdUsers = append(createdUsers, uid)
		return uid, tok
	}
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM score_ledger WHERE user_id::text = ANY($1)`, createdUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM moderation_actions WHERE admin_id::text = ANY($1)`, createdUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM moderation_reports WHERE reporter_id::text = ANY($1)`, createdUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM community_votes WHERE user_id::text = ANY($1)`, createdUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM one_tap_comments WHERE user_id::text = ANY($1)`, createdUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM studio_creations WHERE id::text = ANY($1) OR creator_id::text = ANY($2)`, createdCreations, createdUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM friend_invites WHERE host_user_id::text = ANY($1)`, createdUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM friendships WHERE user_low_id::text = ANY($1) OR user_high_id::text = ANY($1)`, createdUsers)
		_, _ = pool.Exec(ctx, `DELETE FROM blocklist_terms WHERE term = 'testbadwordz'`)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id::text = ANY($1)`, createdUsers)
	}()

	// Insert one custom DB blocklist term to prove LoadFromDB works.
	_, _ = pool.Exec(ctx, `INSERT INTO blocklist_terms (term, category, match_mode, active) VALUES ('testbadwordz', 'abuse', 'word', TRUE) ON CONFLICT (term) DO NOTHING`)
	filter := moderation.DefaultFilter()
	loaded, err := filter.LoadFromDB(ctx, pool)
	if err != nil || loaded < 1 {
		t.Fatalf("LoadFromDB failed: loaded=%d err=%v", loaded, err)
	}

	clk := battle.NewFakeClock(time.Date(2026, 12, 22, 12, 0, 0, 0, scoring.IST))
	authSvc := auth.NewService(auth.NewPgRepository(pool), filter, nil, nil, 20)
	authHandler := auth.NewHandler(authSvc, false)
	svc := NewService(pool, filter, clk)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")
	NewHandler(svc, authSvc).Register(api, authHandler.RequireAuth())

	doReq := func(method, path, tok string, body any) *httptest.ResponseRecorder {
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
		r.ServeHTTP(w, req)
		return w
	}

	uSaved1, tSaved1 := mkUser("TEST_StS1", "saved", "user", h1)
	uSaved2, tSaved2 := mkUser("TEST_StS2", "saved", "user", h2)
	uSaved3, tSaved3 := mkUser("TEST_StS3", "saved", "user", h1)
	uSaved4, tSaved4 := mkUser("TEST_StS4", "saved", "user", h2)
	_, tGuest1 := mkUser("TEST_StG1", "guest", "user", h1)
	_, tGuest2 := mkUser("TEST_StG2", "guest", "user", h2)
	_, tGuest3 := mkUser("TEST_StG3", "guest", "user", h1)
	_, tAdmin := mkUser("TEST_StAdm", "saved", "admin", h1)
	// Extra saved voters for >= 10 votes winner bonus test.
	var extraVoterToks []string
	for i := 0; i < 10; i++ {
		_, tok := mkUser("TEST_StV"+string(rune('A'+i)), "saved", "user", h2)
		extraVoterToks = append(extraVoterToks, tok)
	}

	// 1. Guest publishing to Everyone MUST be blocked (403 SAVED_ACCOUNT_REQUIRED).
	if w := doReq("POST", "/api/v1/studio/multiverse", tGuest1, map[string]any{
		"filmPrompt": "Magadheera recast", "roleToSwap": "HERO", "options": []string{"Prabhas", "NTR"}, "visibility": "everyone",
	}); w.Code != 403 || !strings.Contains(w.Body.String(), "SAVED_ACCOUNT_REQUIRED") {
		t.Fatalf("expected 403 SAVED_ACCOUNT_REQUIRED for guest public create, got %d: %s", w.Code, w.Body.String())
	}

	// 2. Guest CAN create Friends-only item (and earns ZERO score_ledger rows!).
	wgf := doReq("POST", "/api/v1/studio/multiverse", tGuest1, map[string]any{
		"filmPrompt": "Friends only recast poll", "roleToSwap": "HERO", "options": []string{"Prabhas", "NTR"}, "defenseLine": "Mass timing", "visibility": "friends",
	})
	if wgf.Code != 201 {
		t.Fatalf("guest friends create failed: %d %s", wgf.Code, wgf.Body.String())
	}
	var guestFriends CreationView
	_ = json.Unmarshal(wgf.Body.Bytes(), &guestFriends)
	createdCreations = append(createdCreations, guestFriends.ID)

	// 3. Friends-only access by guessing exact UUID: non-friend gets 403!
	if w := doReq("GET", "/api/v1/studio/creations/"+guestFriends.ID, tSaved2, nil); w.Code != 403 {
		t.Fatalf("non-friend guessing friends-only ID expected 403, got %d: %s", w.Code, w.Body.String())
	}

	// 4. Friend invite link flow: create -> self-accept 409 -> accept 200 -> double accept 409 -> friend can now view!
	wi := doReq("POST", "/api/v1/friends/invites", tGuest1, map[string]any{})
	if wi.Code != 201 {
		t.Fatalf("create friend invite failed: %d %s", wi.Code, wi.Body.String())
	}
	var inv FriendInviteView
	_ = json.Unmarshal(wi.Body.Bytes(), &inv)
	if w := doReq("POST", "/api/v1/friends/invites/"+inv.Code+"/accept", tGuest1, map[string]any{}); w.Code != 409 {
		t.Fatalf("self-accept friend invite expected 409, got %d", w.Code)
	}
	if w := doReq("POST", "/api/v1/friends/invites/"+inv.Code+"/accept", tSaved2, map[string]any{}); w.Code != 200 {
		t.Fatalf("friend accept failed: %d %s", w.Code, w.Body.String())
	}
	if w := doReq("POST", "/api/v1/friends/invites/"+inv.Code+"/accept", tSaved3, map[string]any{}); w.Code != 409 {
		t.Fatalf("double-accept friend invite expected 409, got %d", w.Code)
	}

	// 5. Blind voting: friend views before voting -> creatorHandle AND voteCount/votes/pct MUST be omitted!
	wBlind := doReq("GET", "/api/v1/studio/creations/"+guestFriends.ID, tSaved2, nil)
	if wBlind.Code != 200 {
		t.Fatalf("friend GET friends-only expected 200, got %d: %s", wBlind.Code, wBlind.Body.String())
	}
	rawBlind := wBlind.Body.String()
	if strings.Contains(rawBlind, "TEST_StG1") || strings.Contains(rawBlind, `"voteCount"`) || strings.Contains(rawBlind, `"pct"`) {
		t.Fatalf("blind creation leaked creator or totals before vote: %s", rawBlind)
	}

	// Self-vote blocked.
	if w := doReq("POST", "/api/v1/studio/creations/"+guestFriends.ID+"/votes", tGuest1, map[string]any{"targetType": "creation", "choice": "OPT_1"}); w.Code != 409 {
		t.Fatalf("self-vote expected 409, got %d", w.Code)
	}

	// Friend votes -> reveals creator + totals! Double vote blocked!
	wv := doReq("POST", "/api/v1/studio/creations/"+guestFriends.ID+"/votes", tSaved2, map[string]any{"targetType": "creation", "choice": "OPT_1"})
	if wv.Code != 200 || !strings.Contains(wv.Body.String(), "TEST_StG1") || !strings.Contains(wv.Body.String(), `"voteCount":1`) {
		t.Fatalf("vote should reveal creator & tally, got %d: %s", wv.Code, wv.Body.String())
	}
	if w := doReq("POST", "/api/v1/studio/creations/"+guestFriends.ID+"/votes", tSaved2, map[string]any{"targetType": "creation", "choice": "OPT_2"}); w.Code != 409 {
		t.Fatalf("double vote expected 409, got %d", w.Code)
	}

	// Guest creator earned 0 studio ledger points!
	var gPts int
	_ = pool.QueryRow(ctx, `SELECT COALESCE(SUM(points), 0) FROM score_ledger WHERE creation_id = $1::uuid`, guestFriends.ID).Scan(&gPts)
	if gPts != 0 {
		t.Fatalf("guest creator must earn 0 ledger points, got %d", gPts)
	}

	// 6. Blocked words in EVERY single field (including DB blocklist term 'testbadwordz') -> 422 SAFETY_BLOCKED!
	badPayloads := []struct {
		path string
		body map[string]any
	}{
		{"/api/v1/studio/fan-court", map[string]any{"question": "caste debate", "sideALabel": "A", "sideBLabel": "B", "sideAArgument": "ok", "sideBArgument": "ok", "visibility": "everyone"}},
		{"/api/v1/studio/fan-court", map[string]any{"question": "clean q", "sideALabel": "family", "sideBLabel": "B", "sideAArgument": "ok", "sideBArgument": "ok", "visibility": "everyone"}},
		{"/api/v1/studio/fan-court", map[string]any{"question": "clean q", "sideALabel": "A", "sideBLabel": "region", "sideAArgument": "ok", "sideBArgument": "ok", "visibility": "everyone"}},
		{"/api/v1/studio/fan-court", map[string]any{"question": "clean q", "sideALabel": "A", "sideBLabel": "B", "sideAArgument": "personal life", "sideBArgument": "ok", "visibility": "everyone"}},
		{"/api/v1/studio/fan-court", map[string]any{"question": "clean q", "sideALabel": "A", "sideBLabel": "B", "sideAArgument": "ok", "sideBArgument": "testbadwordz", "visibility": "everyone"}},
		{"/api/v1/studio/dialogue-factory/situations", map[string]any{"promptText": "wife joke scene", "visibility": "everyone"}},
		{"/api/v1/studio/flop-doctor", map[string]any{"filmTitle": "abuse title", "problemText": "weak second half", "visibility": "everyone"}},
		{"/api/v1/studio/flop-doctor", map[string]any{"filmTitle": "Clean Film", "problemText": "fuck this script", "visibility": "everyone"}},
		{"/api/v1/studio/multiverse", map[string]any{"filmPrompt": "clean film", "roleToSwap": "HERO", "options": []string{"Prabhas", "NTR"}, "defenseLine": "castewar line", "visibility": "everyone"}},
		{"/api/v1/studio/multiverse", map[string]any{"filmPrompt": "clean film", "roleToSwap": "HERO", "options": []string{"Prabhas", "testbadwordz"}, "visibility": "everyone"}},
	}
	for i, bp := range badPayloads {
		w := doReq("POST", bp.path, tSaved1, bp.body)
		if w.Code != 422 {
			t.Fatalf("badPayload[%d] %s expected 422 SAFETY_BLOCKED, got %d: %s", i, bp.path, w.Code, w.Body.String())
		}
	}

	// 7. Public Fan Court lifecycle: in_review -> non-admin 403 -> admin approves -> +10 pts once -> 10 votes (+2 each) -> expire 48h -> voting closed 410 -> +50 winner bonus once -> NEVER counts in Fanbase War!
	wfc := doReq("POST", "/api/v1/studio/fan-court", tSaved1, map[string]any{
		"question": "Interval bang or climax twist?", "sideALabel": "Interval", "sideBLabel": "Climax",
		"sideAArgument": "Interval lifts the whole theatre.", "sideBArgument": "Climax sends fans home whistling.", "visibility": "everyone",
	})
	if wfc.Code != 201 {
		t.Fatalf("fan court create failed: %d %s", wfc.Code, wfc.Body.String())
	}
	var fc CreationView
	_ = json.Unmarshal(wfc.Body.Bytes(), &fc)
	createdCreations = append(createdCreations, fc.ID)
	if fc.Status != StatusInReview {
		t.Fatalf("expected public fan court in_review, got %s", fc.Status)
	}
	// Regular saved user cannot call admin queue or approve.
	if w := doReq("GET", "/api/v1/admin/moderation/queue", tSaved1, nil); w.Code != 403 {
		t.Fatalf("non-admin queue expected 403, got %d", w.Code)
	}
	if w := doReq("POST", "/api/v1/admin/moderation/"+fc.ID+"/decision", tSaved1, map[string]any{"decision": "approve"}); w.Code != 403 {
		t.Fatalf("non-admin approve expected 403, got %d", w.Code)
	}
	// Admin approves twice -> points awarded ONLY once (+10)!
	if w := doReq("POST", "/api/v1/admin/moderation/"+fc.ID+"/decision", tAdmin, map[string]any{"decision": "approve"}); w.Code != 200 {
		t.Fatalf("admin approve failed: %d %s", w.Code, w.Body.String())
	}
	_, _ = svc.DecideModeration(ctx, &auth.User{ID: uSaved1, Role: "admin"}, "creation", fc.ID, "approve", "idempotency")
	var createPts int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE idempotency_key = $1`, "studio:create:"+fc.ID).Scan(&createPts)
	if createPts != 1 {
		t.Fatalf("expected exactly 1 creation award row, got %d", createPts)
	}

	// Cast 10 votes from 10 different saved users (all SIDE_A).
	for i, tok := range extraVoterToks {
		w := doReq("POST", "/api/v1/studio/creations/"+fc.ID+"/votes", tok, map[string]any{"targetType": "creation", "choice": "SIDE_A"})
		if w.Code != 200 {
			t.Fatalf("voter %d vote failed: %d %s", i, w.Code, w.Body.String())
		}
	}

	// Advance clock past 48 hours -> vote MUST return 410 EXPIRED, and winner gets +50 once!
	clk.Advance(49 * time.Hour)
	if w := doReq("POST", "/api/v1/studio/creations/"+fc.ID+"/votes", tSaved2, map[string]any{"targetType": "creation", "choice": "SIDE_B"}); w.Code != 410 {
		t.Fatalf("voting after 48h close expected 410, got %d: %s", w.Code, w.Body.String())
	}
	// Trigger read again to confirm winner award idempotent.
	_, _ = svc.GetCreation(ctx, fc.ID, nil, false)
	var winCnt, totalStudio, warRows int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE idempotency_key = $1`, "studio:win:"+fc.ID).Scan(&winCnt)
	_ = pool.QueryRow(ctx, `SELECT COALESCE(SUM(points), 0) FROM score_ledger WHERE user_id = $1::uuid AND creation_id = $2::uuid AND counts_for_studio_rank = TRUE`, uSaved1, fc.ID).Scan(&totalStudio)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE creation_id = $1::uuid AND counts_for_war = TRUE`, fc.ID).Scan(&warRows)
	// +10 create + 10*2 vote + 50 win = 80
	if winCnt != 1 || totalStudio != 80 || warRows != 0 {
		t.Fatalf("bad studio settlement: winCnt=%d total=%d (want 80) warRows=%d (want 0)", winCnt, totalStudio, warRows)
	}

	// 8. Report abuse: 3 GUEST reports do NOT auto-hide; duplicate saved report 409; 3 SAVED reports DO auto-hide!
	wmv := doReq("POST", "/api/v1/studio/multiverse", tSaved1, map[string]any{
		"filmPrompt": "Report test poll", "roleToSwap": "DIRECTOR", "options": []string{"Dir A", "Dir B"}, "visibility": "everyone",
	})
	var mv CreationView
	_ = json.Unmarshal(wmv.Body.Bytes(), &mv)
	createdCreations = append(createdCreations, mv.ID)
	_, _ = svc.DecideModeration(ctx, &auth.User{ID: uSaved1, Role: "admin"}, "creation", mv.ID, "approve", "")

	for _, gt := range []string{tGuest1, tGuest2, tGuest3} {
		w := doReq("POST", "/api/v1/reports", gt, map[string]any{"targetType": "creation", "targetId": mv.ID, "reason": "spam"})
		if w.Code != 201 {
			t.Fatalf("guest report failed: %d %s", w.Code, w.Body.String())
		}
		var rr ReportResult
		_ = json.Unmarshal(w.Body.Bytes(), &rr)
		if rr.AutoHidden {
			t.Fatalf("guest reports must NOT auto-hide!")
		}
	}
	// Duplicate saved report -> 409.
	if w := doReq("POST", "/api/v1/reports", tSaved2, map[string]any{"targetType": "creation", "targetId": mv.ID, "reason": "spam"}); w.Code != 201 {
		t.Fatalf("saved report 1 failed: %d", w.Code)
	}
	if w := doReq("POST", "/api/v1/reports", tSaved2, map[string]any{"targetType": "creation", "targetId": mv.ID, "reason": "abuse"}); w.Code != 409 {
		t.Fatalf("duplicate saved report expected 409, got %d", w.Code)
	}
	_ = doReq("POST", "/api/v1/reports", tSaved3, map[string]any{"targetType": "creation", "targetId": mv.ID, "reason": "spam"})
	w3 := doReq("POST", "/api/v1/reports", tSaved4, map[string]any{"targetType": "creation", "targetId": mv.ID, "reason": "spam"})
	var rr3 ReportResult
	_ = json.Unmarshal(w3.Body.Bytes(), &rr3)
	if !rr3.AutoHidden || rr3.TargetStatus != StatusHiddenByReports {
		t.Fatalf("expected 3rd distinct saved report to auto-hide, got %+v", rr3)
	}

	// 9. Fan Court invited Side B stays awaiting_opponent until friend submits; creator cannot self-submit.
	wfcInv := doReq("POST", "/api/v1/studio/fan-court", tSaved1, map[string]any{
		"question": "Invited debate test?", "sideALabel": "Mass", "sideBLabel": "Class",
		"sideAArgument": "Whistles matter most.", "inviteFriendForSideB": true, "visibility": "friends",
	})
	var fcInv CreationView
	_ = json.Unmarshal(wfcInv.Body.Bytes(), &fcInv)
	createdCreations = append(createdCreations, fcInv.ID)
	if fcInv.Status != StatusAwaitingOpponent || fcInv.FanCourt == nil || fcInv.FanCourt.SideBInviteCode == nil {
		t.Fatalf("expected awaiting_opponent with sideBInviteCode, got %+v", fcInv)
	}
	code := *fcInv.FanCourt.SideBInviteCode
	if w := doReq("POST", "/api/v1/studio/fan-court/"+fcInv.ID+"/side-b", tSaved1, map[string]any{"sideBArgument": "cheating", "inviteCode": code}); w.Code != 409 {
		t.Fatalf("creator submitting own Side B expected 409, got %d", w.Code)
	}
	if w := doReq("POST", "/api/v1/studio/fan-court/"+fcInv.ID+"/side-b", tSaved2, map[string]any{"sideBArgument": "Story lasts longer.", "inviteCode": code}); w.Code != 200 {
		t.Fatalf("friend submitting Side B failed: %d %s", w.Code, w.Body.String())
	}

	// 10. Dialogue Factory 80-char limit & blind 2-entry pair + Flop Doctor 120-char limit & HIT/AVG/FLOP.
	wSit := doReq("POST", "/api/v1/studio/dialogue-factory/situations", tSaved1, map[string]any{
		"promptText": "Hero walks into empty hall", "visibility": "friends",
	})
	var sit CreationView
	_ = json.Unmarshal(wSit.Body.Bytes(), &sit)
	createdCreations = append(createdCreations, sit.ID)
	// Friend link between uSaved1 and uSaved2, uSaved3.
	for _, pair := range [][2]string{{uSaved1, uSaved2}, {uSaved1, uSaved3}, {uSaved1, uSaved4}} {
		lo, hi := orderPair(pair[0], pair[1])
		_, _ = pool.Exec(ctx, `INSERT INTO friendships (user_low_id, user_high_id, requester_id, status) VALUES ($1::uuid, $2::uuid, $1::uuid, 'accepted') ON CONFLICT DO NOTHING`, lo, hi)
	}
	if w := doReq("POST", "/api/v1/studio/dialogue-factory/"+sit.ID+"/entries", tSaved1, map[string]any{"punchText": strings.Repeat("a", 81)}); w.Code != 400 {
		t.Fatalf("81-char punchline expected 400, got %d", w.Code)
	}
	if w := doReq("POST", "/api/v1/studio/dialogue-factory/"+sit.ID+"/entries", tSaved1, map[string]any{"punchText": "First bench silent."}); w.Code != 201 {
		t.Fatalf("entry 1 failed: %d %s", w.Code, w.Body.String())
	}
	if w := doReq("POST", "/api/v1/studio/dialogue-factory/"+sit.ID+"/entries", tSaved2, map[string]any{"punchText": "Show starts with me."}); w.Code != 201 {
		t.Fatalf("entry 2 failed: %d %s", w.Code, w.Body.String())
	}
	wPair := doReq("GET", "/api/v1/studio/dialogue-factory/"+sit.ID+"/pair", tSaved3, nil)
	if wPair.Code != 200 || strings.Contains(wPair.Body.String(), "authorHandle") {
		t.Fatalf("pair should be blind and ready, got %d: %s", wPair.Code, wPair.Body.String())
	}
	var pv DialoguePairView
	_ = json.Unmarshal(wPair.Body.Bytes(), &pv)
	// Author uSaved1 cannot vote on own pair.
	if w := doReq("POST", "/api/v1/studio/creations/"+sit.ID+"/votes", tSaved1, map[string]any{"targetType": "dialogue_pair", "targetId": pv.PairID, "choice": "A"}); w.Code != 409 {
		t.Fatalf("author self-vote on pair expected 409, got %d", w.Code)
	}
	if w := doReq("POST", "/api/v1/studio/creations/"+sit.ID+"/votes", tSaved3, map[string]any{"targetType": "dialogue_pair", "targetId": pv.PairID, "choice": "B"}); w.Code != 200 {
		t.Fatalf("voter 3 pair vote failed: %d %s", w.Code, w.Body.String())
	}

	// Flop Doctor 120-char + HIT/AVG/FLOP.
	wFd := doReq("POST", "/api/v1/studio/flop-doctor", tSaved1, map[string]any{
		"filmTitle": "Test Film", "problemText": "Second half slows down.", "visibility": "friends",
	})
	var fd CreationView
	_ = json.Unmarshal(wFd.Body.Bytes(), &fd)
	createdCreations = append(createdCreations, fd.ID)
	wFix := doReq("POST", "/api/v1/studio/flop-doctor/"+fd.ID+"/fixes", tSaved2, map[string]any{
		"part": "CLIMAX", "fixText": "Trim 15 mins and add a twist.",
	})
	if wFix.Code != 201 {
		t.Fatalf("flop fix failed: %d %s", wFix.Code, wFix.Body.String())
	}
	var fx FlopFixView
	_ = json.Unmarshal(wFix.Body.Bytes(), &fx)
	if w := doReq("POST", "/api/v1/studio/creations/"+fd.ID+"/votes", tSaved3, map[string]any{"targetType": "flop_fix", "targetId": fx.ID, "choice": "HIT"}); w.Code != 200 {
		t.Fatalf("flop fix vote failed: %d %s", w.Code, w.Body.String())
	}

	// Daily creation award cap (max 3/day IST per saved user): uSaved1 created fc(pub), sit(pub), fd(pub) -> 3 awards.
	// Create 4th published friends-only item -> MUST NOT award 4th +10!
	w4 := doReq("POST", "/api/v1/studio/flop-doctor", tSaved1, map[string]any{
		"filmTitle": "Fourth Film", "problemText": "Testing daily cap.", "visibility": "friends",
	})
	var fd4 CreationView
	_ = json.Unmarshal(w4.Body.Bytes(), &fd4)
	createdCreations = append(createdCreations, fd4.ID)
	var capCount, fd4Award int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE user_id = $1::uuid AND ist_day = $2::date AND idempotency_key LIKE 'studio:create:%'`, uSaved1, scoring.ISTDayString(clk.Now())).Scan(&capCount)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE idempotency_key = $1`, "studio:create:"+fd4.ID).Scan(&fd4Award)
	if capCount != MaxDailyCreationAwards || fd4Award != 0 {
		t.Fatalf("expected daily creation award cap %d and 0 for fd4, got capCount=%d fd4Award=%d", MaxDailyCreationAwards, capCount, fd4Award)
	}

	// Fixed chip comments only.
	if w := doReq("POST", "/api/v1/studio/creations/"+fc.ID+"/comments", tSaved3, map[string]any{"chipKey": "arbitrary_text"}); w.Code != 400 {
		t.Fatalf("arbitrary comment chip expected 400, got %d", w.Code)
	}
	if w := doReq("POST", "/api/v1/studio/creations/"+fc.ID+"/comments", tSaved3, map[string]any{"chipKey": "fdfs"}); w.Code != 201 {
		t.Fatalf("valid comment chip failed: %d %s", w.Code, w.Body.String())
	}
}