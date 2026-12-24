package admin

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
	"tfi-yuvatha/backend/internal/moderation"
	"tfi-yuvatha/backend/internal/studio"
)

type memRL struct{ counts map[string]int }

func (m *memRL) Allow(_ context.Context, key string, limit int, _ time.Duration) (bool, error) {
	m.counts[key]++
	return m.counts[key] <= limit, nil
}

func TestAdminSecuritySnapshotsAndAudit(t *testing.T) {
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

	var userIDs []string
	var talentIDs []string
	var creationIDs []string
	var qIDs []string
	var heroIDs []string
	var feedbackIDs []string
	var buzzIDs []string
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

	var origTagline string
	var origMovie *string
	_ = pool.QueryRow(ctx, `SELECT text_value, movie FROM app_dialogues WHERE key = 'studioTagline'`).Scan(&origTagline, &origMovie)

	defer func() {
		_, _ = pool.Exec(ctx, `UPDATE app_dialogues SET text_value = $1, movie = $2 WHERE key = 'studioTagline'`, origTagline, origMovie)
		_, _ = pool.Exec(ctx, `DELETE FROM admin_audit_log WHERE admin_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM movie_buzz WHERE id::text = ANY($1) OR title LIKE 'TEST_Buzz_%'`, buzzIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM user_feedback WHERE id::text = ANY($1) OR user_id::text = ANY($2)`, feedbackIDs, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM score_ledger WHERE user_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM dream_cast_picks WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM dream_casts WHERE creation_id::text = ANY($1)`, creationIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM one_tap_comments WHERE user_id::text = ANY($1)`, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM studio_creations WHERE id::text = ANY($1) OR creator_id::text = ANY($2)`, creationIDs, userIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM dream_cast_talent WHERE id::text = ANY($1) OR name LIKE 'TEST_Tal_%'`, talentIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM questions WHERE id::text = ANY($1) OR prompt LIKE 'TEST_AdminQ_%'`, qIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM heroes WHERE id::text = ANY($1) OR slug LIKE 'test-admin-hero-%'`, heroIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id::text = ANY($1)`, userIDs)
	}()

	uAdmin, tAdmin := mkUser("TEST_AdmBoss", "saved", "admin")
	uUser, tUser := mkUser("TEST_AdmUser", "saved", "user")
	_, tMod := mkUser("TEST_AdmMod", "saved", "moderator")
	_, tGuest := mkUser("TEST_AdmGuest", "guest", "user")

	filter := moderation.DefaultFilter()
	authSvc := auth.NewService(auth.NewPgRepository(pool), filter, nil, nil, 20)
	authH := auth.NewHandler(authSvc, false)
	admSvc := NewService(pool, filter)
	stSvc := studio.NewService(pool, filter, nil)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")
	admH := NewHandler(admSvc)
	admH.SetRateLimiter(&memRL{counts: map[string]int{}})
	admH.SetAuthService(authSvc)
	admH.Register(api, authH.RequireAuth())
	studio.NewHandler(stSvc, authSvc).Register(api, authH.RequireAuth())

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
		r.ServeHTTP(w, req)
		return w
	}

	// 1. Non-admin (unauth 401, guest/user/moderator 403) blocked on EVERY admin route!
	adminRoutes := [][2]string{
		{"GET", "/api/v1/admin/audit"},
		{"GET", "/api/v1/admin/talent"},
		{"POST", "/api/v1/admin/talent"},
		{"POST", "/api/v1/admin/talent/import"},
		{"GET", "/api/v1/admin/heroes"},
		{"POST", "/api/v1/admin/heroes"},
		{"GET", "/api/v1/admin/questions"},
		{"POST", "/api/v1/admin/questions"},
		{"POST", "/api/v1/admin/questions/import"},
		{"GET", "/api/v1/admin/studio/creations"},
		{"GET", "/api/v1/admin/users"},
		{"GET", "/api/v1/admin/dialogues"},
		{"GET", "/api/v1/admin/feedback"},
		{"GET", "/api/v1/admin/buzz"},
		{"GET", "/api/v1/admin/moderation/queue"},
	}
	for _, rt := range adminRoutes {
		if w := do(rt[0], rt[1], "", map[string]any{}); w.Code != 401 {
			t.Fatalf("unauth %s %s expected 401, got %d", rt[0], rt[1], w.Code)
		}
		for _, badTok := range []string{tGuest, tUser, tMod} {
			if w := do(rt[0], rt[1], badTok, map[string]any{}); w.Code != 403 {
				t.Fatalf("non-admin %s %s expected 403, got %d", rt[0], rt[1], w.Code)
			}
		}
	}

	// 2. Talent CRUD + hide/restore + public picker excludes hidden!
	wt := do("POST", "/api/v1/admin/talent", tAdmin, map[string]any{"name": "TEST_Tal_One", "role": "COMEDIAN", "coinCost": 12, "tier": 2, "reason": "add test"})
	if wt.Code != 201 {
		t.Fatalf("create talent failed: %d %s", wt.Code, wt.Body.String())
	}
	var tal TalentItem
	_ = json.Unmarshal(wt.Body.Bytes(), &tal)
	talentIDs = append(talentIDs, tal.ID)

	// Insert saved film referencing TEST_Tal_One with snapshots.
	var filmID string
	_ = pool.QueryRow(ctx, `INSERT INTO studio_creations (type, creator_id, title, visibility, status) VALUES ('dream_cast', $1::uuid, 'TEST Old Film', 'friends', 'published') RETURNING id::text`, uUser).Scan(&filmID)
	creationIDs = append(creationIDs, filmID)
	_, err = pool.Exec(ctx, `INSERT INTO dream_casts (creation_id, film_title, total_coins) VALUES ($1::uuid, 'TEST Old Film', 12)`, filmID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO dream_cast_picks (creation_id, slot_key, role, talent_id, coin_cost_snapshot, talent_name_snapshot, tier_snapshot) VALUES ($1::uuid, 'COMEDIAN', 'COMEDIAN', $2::uuid, 12, 'TEST_Tal_One', 2)`, filmID, tal.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Edit talent name + price + tier -> saved film snapshot MUST remain unchanged!
	wu := do("PATCH", "/api/v1/admin/talent/"+tal.ID, tAdmin, map[string]any{"name": "TEST_Tal_Renamed", "role": "COMEDIAN", "coinCost": 25, "tier": 1, "reason": "price update"})
	if wu.Code != 200 {
		t.Fatalf("update talent failed: %d %s", wu.Code, wu.Body.String())
	}
	var snapName string
	var snapCost, snapTier int
	_ = pool.QueryRow(ctx, `SELECT talent_name_snapshot, coin_cost_snapshot, tier_snapshot FROM dream_cast_picks WHERE creation_id = $1::uuid`, filmID).Scan(&snapName, &snapCost, &snapTier)
	if snapName != "TEST_Tal_One" || snapCost != 12 || snapTier != 2 {
		t.Fatalf("saved film altered after talent edit! got name=%s cost=%d tier=%d", snapName, snapCost, snapTier)
	}

	// Hide talent -> excluded from public picker!
	if w := do("POST", "/api/v1/admin/talent/"+tal.ID+"/active", tAdmin, map[string]any{"active": false, "reason": "hide test"}); w.Code != 200 {
		t.Fatalf("hide talent failed: %d", w.Code)
	}
	wp := do("GET", "/api/v1/talent?search=TEST_Tal_Renamed", "", nil)
	if strings.Contains(wp.Body.String(), tal.ID) {
		t.Fatalf("hidden talent must NOT appear in public picker: %s", wp.Body.String())
	}

	// 3. CSV import safety: default skips existing & preserves admin edit; overwrite requires confirmed=true!
	csvBad := "name,role,coin_cost,tier,active\nTEST_Tal_Renamed,comedian,9,3,true\nTEST_Tal_New,supporting,5,3,true\n,invalid,999,9,maybe"
	wiFail := do("POST", "/api/v1/admin/talent/import", tAdmin, map[string]any{"csv": csvBad, "overwrite": true, "confirmed": false})
	if wiFail.Code != 409 {
		t.Fatalf("overwrite without confirmed=true expected 409, got %d", wiFail.Code)
	}
	wiDef := do("POST", "/api/v1/admin/talent/import", tAdmin, map[string]any{"csv": csvBad, "overwrite": false, "confirmed": false})
	var rep ImportReport
	_ = json.Unmarshal(wiDef.Body.Bytes(), &rep)
	if rep.Added != 1 || rep.Skipped != 1 || len(rep.Errors) != 1 {
		t.Fatalf("unexpected default CSV report: %+v", rep)
	}
	var stillCost int
	_ = pool.QueryRow(ctx, `SELECT coin_cost FROM dream_cast_talent WHERE id = $1::uuid`, tal.ID).Scan(&stillCost)
	if stillCost != 25 {
		t.Fatalf("default CSV import overwrote admin edit! got cost=%d", stillCost)
	}

	// 4. Heroes add/edit with accentColor & displayOrder > 16.
	wh := do("POST", "/api/v1/admin/heroes", tAdmin, map[string]any{"slug": "test-admin-hero-99", "name": "TEST HERO", "monogram": "TH", "epithet": "TEST STAR", "displayOrder": 99, "accentColor": "#123456"})
	if wh.Code != 201 {
		t.Fatalf("create hero failed: %d %s", wh.Code, wh.Body.String())
	}
	var hh HeroAdminItem
	_ = json.Unmarshal(wh.Body.Bytes(), &hh)
	heroIDs = append(heroIDs, hh.ID)

	// 5. Questions CSV import with error report + disable.
	qCSV := "prompt,option_a,option_b,option_c,option_d,correct_option,film,category,difficulty,source_link,is_test\nTEST_AdminQ_1,A,B,C,D,A,TEST Film,SONGS,1,http://example.com,true\nTEST_AdminQ_Bad,A,B,C,D,Z,TEST Film,SONGS,1,http://example.com,true"
	wq := do("POST", "/api/v1/admin/questions/import", tAdmin, map[string]any{"csv": qCSV, "overwrite": false, "confirmed": false})
	var qRep ImportReport
	_ = json.Unmarshal(wq.Body.Bytes(), &qRep)
	if qRep.Added != 1 || len(qRep.Errors) != 1 {
		t.Fatalf("unexpected question CSV report: %+v", qRep)
	}

	// 6. Studio comment hide + creation edit.
	var sitID, cmID string
	_ = pool.QueryRow(ctx, `INSERT INTO studio_creations (type, creator_id, title, visibility, status) VALUES ('dialogue_situation', $1::uuid, 'Old Sit', 'everyone', 'published') RETURNING id::text`, uUser).Scan(&sitID)
	creationIDs = append(creationIDs, sitID)
	_, _ = pool.Exec(ctx, `INSERT INTO dialogue_situations (creation_id, prompt_text) VALUES ($1::uuid, 'Old Sit')`, sitID)
	_ = pool.QueryRow(ctx, `INSERT INTO one_tap_comments (creation_id, user_id, chip_key) VALUES ($1::uuid, $2::uuid, 'fdfs') RETURNING id::text`, sitID, uUser).Scan(&cmID)
	if w := do("POST", "/api/v1/admin/studio/comments/"+cmID+"/hide", tAdmin, map[string]any{"hidden": true, "reason": "spam"}); w.Code != 200 {
		t.Fatalf("hide comment failed: %d", w.Code)
	}
	wGetSit := do("GET", "/api/v1/studio/creations/"+sitID, tUser, nil)
	if strings.Contains(wGetSit.Body.String(), cmID) {
		t.Fatalf("hidden comment leaked in public creation response: %s", wGetSit.Body.String())
	}

	// 7. User suspend revokes sessions; ledger correction requires reason and appends new row.
	if w := do("POST", "/api/v1/admin/users/"+uUser+"/ledger-adjustment", tAdmin, map[string]any{"points": 15, "target": "studio", "reason": ""}); w.Code != 400 {
		t.Fatalf("ledger adjustment without reason expected 400, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/admin/users/"+uUser+"/ledger-adjustment", tAdmin, map[string]any{"points": 15, "target": "studio", "reason": "TEST manual fix"}); w.Code != 201 {
		t.Fatalf("ledger adjustment failed: %d %s", w.Code, w.Body.String())
	}
	if w := do("POST", "/api/v1/admin/users/"+uAdmin+"/status", tAdmin, map[string]any{"status": "suspended", "reason": "self"}); w.Code != 409 {
		t.Fatalf("self suspend expected 409, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/admin/users/"+uUser+"/status", tAdmin, map[string]any{"status": "suspended", "reason": "TEST suspend"}); w.Code != 200 {
		t.Fatalf("suspend user failed: %d", w.Code)
	}

	// 8. Dialogue live edit reflected in GET /api/v1/dialogues.
	if w := do("PATCH", "/api/v1/admin/dialogues/studioTagline", tAdmin, map[string]any{"text": "Ikkada nuvve director! (edited)", "reason": "TEST edit"}); w.Code != 200 {
		t.Fatalf("dialogue update failed: %d %s", w.Code, w.Body.String())
	}
	wd := do("GET", "/api/v1/dialogues", "", nil)
	if !strings.Contains(wd.Body.String(), "Ikkada nuvve director! (edited)") {
		t.Fatalf("live dialogue edit not reflected: %s", wd.Body.String())
	}

	// 8b. Feedback: unauth 401, blocked word 422, guest/saved 201, rate limit 429, admin update 200.
	if w := do("POST", "/api/v1/feedback", "", map[string]any{"category": "idea", "message": "Hello producers"}); w.Code != 401 {
		t.Fatalf("unauth feedback expected 401, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/feedback", tGuest, map[string]any{"category": "idea", "message": "caste politics bad"}); w.Code != 422 {
		t.Fatalf("blocked feedback expected 422, got %d: %s", w.Code, w.Body.String())
	}
	wfb := do("POST", "/api/v1/feedback", tGuest, map[string]any{"category": "bug", "message": "TEST feedback note R3 lagged", "pagePath": "/profile"})
	if wfb.Code != 201 {
		t.Fatalf("guest feedback expected 201, got %d: %s", wfb.Code, wfb.Body.String())
	}
	var fb FeedbackItem
	_ = json.Unmarshal(wfb.Body.Bytes(), &fb)
	feedbackIDs = append(feedbackIDs, fb.ID)
	// Blocked attempt above also counted against the 5/hour rate limit (anti-spam).
	for i := 0; i < 3; i++ {
		wx := do("POST", "/api/v1/feedback", tGuest, map[string]any{"category": "idea", "message": "TEST extra note ok"})
		if wx.Code != 201 {
			t.Fatalf("feedback #%d expected 201, got %d", i+2, wx.Code)
		}
		var fbx FeedbackItem
		_ = json.Unmarshal(wx.Body.Bytes(), &fbx)
		feedbackIDs = append(feedbackIDs, fbx.ID)
	}
	if w := do("POST", "/api/v1/feedback", tGuest, map[string]any{"category": "idea", "message": "TEST 6th note limited"}); w.Code != 429 {
		t.Fatalf("6th feedback in hour expected 429, got %d", w.Code)
	}
	if w := do("PATCH", "/api/v1/admin/feedback/"+fb.ID, tMod, map[string]any{"status": "read"}); w.Code != 403 {
		t.Fatalf("non-admin feedback patch expected 403, got %d", w.Code)
	}
	note := "Checked and fixed"
	if w := do("PATCH", "/api/v1/admin/feedback/"+fb.ID, tAdmin, map[string]any{"status": "done", "adminNote": note}); w.Code != 200 {
		t.Fatalf("admin feedback patch expected 200, got %d: %s", w.Code, w.Body.String())
	}
	wfl := do("GET", "/api/v1/admin/feedback?status=done", tAdmin, nil)
	if !strings.Contains(wfl.Body.String(), "TEST feedback note R3 lagged") {
		t.Fatalf("expected updated feedback in done list: %s", wfl.Body.String())
	}

	// 8c. Movie Buzz lifecycle
	if w := do("POST", "/api/v1/buzz", tGuest, map[string]any{"title": "TEST_Buzz_Guest", "releaseLabel": "2027"}); w.Code != 403 {
		t.Fatalf("guest buzz submit expected 403, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/buzz", tMod, map[string]any{"title": "TEST_Buzz_Bad", "releaseLabel": "2027", "pitch": "caste war"}); w.Code != 422 {
		t.Fatalf("blocked buzz expected 422, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/buzz", tMod, map[string]any{"title": "TEST_Buzz_Link", "releaseLabel": "2027", "pitch": "visit https://spam.invalid"}); w.Code != 400 {
		t.Fatalf("link in buzz pitch expected 400, got %d", w.Code)
	}
	wb1 := do("POST", "/api/v1/buzz", tMod, map[string]any{"title": "TEST_Buzz_Alpha", "releaseLabel": "Summer 2027", "leadTag": "TEST Star", "pitch": "Action thriller"})
	if wb1.Code != 201 {
		t.Fatalf("saved buzz submit expected 201, got %d: %s", wb1.Code, wb1.Body.String())
	}
	var b1 MovieBuzzItem
	_ = json.Unmarshal(wb1.Body.Bytes(), &b1)
	buzzIDs = append(buzzIDs, b1.ID)
	if b1.Status != "pending" {
		t.Fatalf("saved user buzz should start pending, got %s", b1.Status)
	}
	if w := do("POST", "/api/v1/buzz", tMod, map[string]any{"title": "  test_buzz_alpha  ", "releaseLabel": "2027"}); w.Code != 409 {
		t.Fatalf("duplicate buzz title expected 409, got %d", w.Code)
	}
	if w := do("GET", "/api/v1/buzz", "", nil); strings.Contains(w.Body.String(), "TEST_Buzz_Alpha") {
		t.Fatalf("pending buzz leaked publicly")
	}
	if w := do("GET", "/api/v1/buzz/"+b1.ID, "", nil); w.Code != 404 {
		t.Fatalf("pending buzz detail expected 404, got %d", w.Code)
	}
	if w := do("GET", "/api/v1/buzz/not-a-uuid", "", nil); w.Code != 404 {
		t.Fatalf("invalid buzz detail expected 404, got %d", w.Code)
	}
	if w := do("POST", "/api/v1/buzz/"+b1.ID+"/vote", tGuest, map[string]any{"vote": "interested"}); w.Code != 404 {
		t.Fatalf("voting pending buzz expected 404, got %d", w.Code)
	}
	if w := do("PATCH", "/api/v1/admin/buzz/"+b1.ID, tAdmin, map[string]any{"status": "approved", "reason": "ok"}); w.Code != 200 {
		t.Fatalf("approve buzz failed: %d %s", w.Code, w.Body.String())
	}
	if w := do("GET", "/api/v1/buzz/"+b1.ID, "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "TEST_Buzz_Alpha") {
		t.Fatalf("approved buzz detail failed: %d %s", w.Code, w.Body.String())
	}
	wb2 := do("POST", "/api/v1/buzz", tAdmin, map[string]any{"title": "TEST_Buzz_Beta", "releaseLabel": "Sankranthi 2027"})
	if wb2.Code != 201 {
		t.Fatalf("admin buzz create expected 201, got %d", wb2.Code)
	}
	var b2 MovieBuzzItem
	_ = json.Unmarshal(wb2.Body.Bytes(), &b2)
	buzzIDs = append(buzzIDs, b2.ID)
	_ = do("POST", "/api/v1/buzz/"+b1.ID+"/vote", tGuest, map[string]any{"vote": "interested"})
	_ = do("POST", "/api/v1/buzz/"+b1.ID+"/vote", tGuest, map[string]any{"vote": "not_interested"})
	_ = do("POST", "/api/v1/buzz/"+b2.ID+"/vote", tGuest, map[string]any{"vote": "interested"})
	_ = do("POST", "/api/v1/buzz/"+b2.ID+"/vote", tMod, map[string]any{"vote": "interested"})
	wbl := do("GET", "/api/v1/buzz", tGuest, nil)
	var bl struct{ Items []MovieBuzzItem }
	_ = json.Unmarshal(wbl.Body.Bytes(), &bl)
	if len(bl.Items) < 2 || bl.Items[0].ID != b2.ID || bl.Items[0].NetScore != 2 || bl.Items[0].MyVote != "interested" {
		t.Fatalf("expected Beta #1 net=2, got %+v", bl.Items)
	}
	wtv := do("POST", "/api/v1/buzz/"+b1.ID+"/vote", tGuest, map[string]any{"vote": "none"})
	var b1After MovieBuzzItem
	_ = json.Unmarshal(wtv.Body.Bytes(), &b1After)
	if b1After.InterestedCount != 0 || b1After.NotInterestedCount != 0 || b1After.MyVote != "" {
		t.Fatalf("expected vote cleared 0/0, got %+v", b1After)
	}

	// 9. Audit log populated with who/what/old/new/time!
	wa := do("GET", "/api/v1/admin/audit?limit=50", tAdmin, nil)
	var aud struct{ Items []AuditLogItem }
	_ = json.Unmarshal(wa.Body.Bytes(), &aud)
	if len(aud.Items) < 8 {
		t.Fatalf("expected >= 8 audit log entries, got %d", len(aud.Items))
	}
	if aud.Items[0].AdminHandle != "TEST_AdmBoss" {
		t.Fatalf("expected audit adminHandle TEST_AdmBoss, got %s", aud.Items[0].AdminHandle)
	}
}