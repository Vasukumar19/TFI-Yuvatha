package rankings

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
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
	"tfi-yuvatha/backend/internal/questions"
	"tfi-yuvatha/backend/internal/scoring"
)

func TestShareCardPNG(t *testing.T) {
	raw, err := RenderShareCardPNG(ShareCardData{
		AHandle: "TestFanA", AHeroMono: "PRB", AScore: 540,
		BHandle: "TestFanB", BHeroMono: "NTR", BScore: 410,
		AHeroName: "PRABHAS", BHeroName: "JR. NTR", WinnerHandle: "KUKATPALLY KING", WinnerHero: "PRABHAS", WinnerText: "WIN: TESTFANA", ModeBadge: "1 VS 1 CLIMAX",
	})
	if err != nil {
		t.Fatalf("render png: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	if img.Bounds().Dx() != 540 || img.Bounds().Dy() != 960 {
		t.Fatalf("expected 540x960, got %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}
	if out := os.Getenv("SAVE_SAMPLE_SHARE_PNG"); out != "" {
		_ = os.WriteFile(out, raw, 0644)
	}
}

func TestPostgresRankingsPrivacyAndDailyRound(t *testing.T) {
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

	var hA, hB string
	_ = pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 1`).Scan(&hA)
	_ = pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 2`).Scan(&hB)

	mkSess := func(handle, acct, hero string) (string, string) {
		var uid string
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE handle_lower = LOWER($1)`, handle)
		if err := pool.QueryRow(ctx, `
			INSERT INTO users (handle, handle_lower, selected_hero_id, account_type)
			VALUES ($1, LOWER($1), $2::uuid, $3) RETURNING id::text
		`, handle, hero, acct).Scan(&uid); err != nil {
			t.Fatal(err)
		}
		tok, hash, _ := auth.GenerateSessionToken()
		_, err := pool.Exec(ctx, `
			INSERT INTO sessions (user_id, token_hash, expires_at)
			VALUES ($1::uuid, $2, $3)
		`, uid, hash, time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		return uid, tok
	}

	uA, tokA := mkSess("TEST_RankA", "saved", hA)
	uB, tokB := mkSess("TEST_RankB", "saved", hB)
	uC, tokC := mkSess("TEST_RankC", "saved", hA)
	cleanup := func() {
		// delete_battles_phase: delete ledger -> daily -> battles -> users in FK-safe order.
		_, _ = pool.Exec(ctx, `DELETE FROM score_ledger WHERE user_id::text = ANY($1)`, []string{uA, uB, uC})
		_, _ = pool.Exec(ctx, `DELETE FROM daily_attempts WHERE user_id::text = ANY($1)`, []string{uA, uB, uC})
		_, _ = pool.Exec(ctx, `DELETE FROM battles WHERE id IN (SELECT battle_id FROM battle_players WHERE user_id::text = ANY($1))`, []string{uA, uB, uC})
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id::text = ANY($1)`, []string{uA, uB, uC})
	}
	defer cleanup()

	// Seed 199 answers on uC/hA -> still BELOW 200 gate; check after +1 answer!
	qRepo := questions.NewPgRepository(pool)
	store := battle.NewPgStore(pool)
	store.SetTxSettler(scoring.SettleBattleTx)
	clk := battle.NewFakeClock(time.Date(2026, 12, 22, 11, 0, 0, 0, scoring.IST))
	eng := battle.NewEngine(store, qRepo, clk, battle.DefaultConfig(), nil)

	b, err := eng.CreateBattle(ctx, battle.CreateBattleInput{
		Mode: "quiz_1v1", IsRanked: true,
		PlayerA: battle.PlayerSpec{UserID: uA, HeroID: hA, AccountType: "saved"},
		PlayerB: battle.PlayerSpec{UserID: uB, HeroID: hB, AccountType: "saved"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = eng.StartCountdown(ctx, b.ID)
	clk.Advance(battle.DefaultCountdown)
	_, _, _, _ = eng.Advance(ctx, b.ID)
	for r := 1; r <= 5; r++ {
		st, _ := eng.LoadStateForServer(ctx, b.ID)
		right := st.RoundByNo(r).Question.CorrectOption
		clk.Advance(time.Second)
		_, _, _ = eng.SubmitAnswer(ctx, b.ID, uA, r, right)
		_, _, _ = eng.SubmitAnswer(ctx, b.ID, uB, r, right)
		clk.Advance(battle.DefaultReveal)
		if r == 3 {
			_, _, _, _ = eng.Advance(ctx, b.ID)
			clk.Advance(battle.DefaultInterval)
			_, _, _, _ = eng.Advance(ctx, b.ID)
		} else if r == 4 {
			_, _, _, _ = eng.Advance(ctx, b.ID)
			clk.Advance(battle.DefaultClimaxIntro)
			_, _, _, _ = eng.Advance(ctx, b.ID)
		} else if r < 5 {
			_, _, _, _ = eng.Advance(ctx, b.ID)
		}
	}
	_, _, err = eng.FinishBattle(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	api := router.Group("/api/v1")
	authSvc := auth.NewService(auth.NewPgRepository(pool), moderation.DefaultFilter(), nil, nil, 20)
	authHandler := auth.NewHandler(authSvc, false)
	svc := NewService(pool, nil, qRepo, clk)
	NewHandler(svc, authSvc).Register(api, authHandler.RequireAuth())

	req := func(method, path, tok, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			r.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tok})
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}

	// 1. All 4 hero tabs return all 42 heroes (Tier 1-3 heroes + Tier 1 heroines).
	for _, tab := range []string{"knowledge", "power", "weekly", "monthly"} {
		w := req(http.MethodGet, "/api/v1/rankings?tab="+tab, "", "")
		if w.Code != 200 {
			t.Fatalf("tab %s status %d: %s", tab, w.Code, w.Body.String())
		}
		var rr RankingsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &rr)
		if len(rr.Heroes) != 42 {
			t.Fatalf("tab %s expected 42 heroes, got %d", tab, len(rr.Heroes))
		}
		if tab == "knowledge" {
			for _, h := range rr.Heroes {
				if h.HeroID == hA && h.Qualified {
					t.Fatalf("hero A with only 5 answers should NOT be qualified yet")
				}
			}
		}
	}

	// Add 195 synthetic saved answers for hA -> total 200 -> qualified!
	_, _ = pool.Exec(ctx, `
		INSERT INTO score_ledger (idempotency_key, user_id, hero_id, source_type, points, correct_count, answered_count, counts_for_knowledge, ist_week_start, ist_day)
		VALUES ('test-k200-' || $1, $1::uuid, $2::uuid, 'admin_adjustment', 0, 155, 195, TRUE, '2026-12-21', '2026-12-22')
	`, uC, hA)
	wk := req(http.MethodGet, "/api/v1/rankings?tab=knowledge", "", "")
	var rk RankingsResponse
	_ = json.Unmarshal(wk.Body.Bytes(), &rk)
	foundQ := false
	for _, h := range rk.Heroes {
		if h.HeroID == hA && h.Qualified && h.AccuracyPct != nil && *h.AccuracyPct == 80 { // (5+155)/200 = 80%
			foundQ = true
		}
	}
	if !foundQ {
		t.Fatalf("expected hero A qualified at 80%% (160/200), got %+v", rk.Heroes)
	}

	// 2. Result answer review privacy: 401 unauth, 403 for uC (non-player), 200 for uA & uB!
	if w := req(http.MethodGet, "/api/v1/battles/"+b.ID+"/result", "", ""); w.Code != 401 {
		t.Fatalf("expected 401 unauth on result, got %d", w.Code)
	}
	if w := req(http.MethodGet, "/api/v1/battles/"+b.ID+"/result", tokC, ""); w.Code != 403 {
		t.Fatalf("expected 403 non-player on result, got %d", w.Code)
	}
	wa := req(http.MethodGet, "/api/v1/battles/"+b.ID+"/result", tokA, "")
	if wa.Code != 200 {
		t.Fatalf("expected 200 player A result, got %d: %s", wa.Code, wa.Body.String())
	}
	var resA BattleResultResponse
	_ = json.Unmarshal(wa.Body.Bytes(), &resA)
	if len(resA.AnswerReview) != 5 || resA.RoundSum != resA.Me.Score {
		t.Fatalf("bad result review/sum: len=%d sum=%d score=%d", len(resA.AnswerReview), resA.RoundSum, resA.Me.Score)
	}
	_ = tokB

	// 3. Share PNG public endpoint: 200 PNG, NO Set-Cookie header!
	ws := req(http.MethodGet, "/api/v1/battles/"+b.ID+"/share.png", "", "")
	if ws.Code != 200 || ws.Header().Get("Content-Type") != "image/png" || ws.Header().Get("Set-Cookie") != "" {
		t.Fatalf("share.png unexpected: code=%d ct=%s set-cookie=%q", ws.Code, ws.Header().Get("Content-Type"), ws.Header().Get("Set-Cookie"))
	}

	// 4. First Day First Show daily round: 7 consecutive days unlocks badge, ZERO ledger rows & ZERO XP!
	var xpBefore, ledgerBefore int
	_ = pool.QueryRow(ctx, `SELECT xp FROM users WHERE id::text = $1`, uC).Scan(&xpBefore)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE user_id::text = $1 AND source_type = 'daily_solo'`, uC).Scan(&ledgerBefore)
	for day := 0; day < 7; day++ {
		clk.Set(time.Date(2026, 12, 10+day, 7, 0, 0, 0, scoring.IST))
		wsStart := req(http.MethodPost, "/api/v1/battles/daily/start", tokC, "{}")
		if wsStart.Code != 200 {
			t.Fatalf("daily start day %d: %d %s", day, wsStart.Code, wsStart.Body.String())
		}
		if strings.Contains(wsStart.Body.String(), "correctOption") {
			t.Fatalf("daily start leaked correctOption: %s", wsStart.Body.String())
		}
		var ds DailySessionResponse
		_ = json.Unmarshal(wsStart.Body.Bytes(), &ds)
		// Another user cannot answer your attempt.
		if day == 0 {
			if wf := req(http.MethodPost, "/api/v1/battles/daily/"+ds.AttemptID+"/answer", tokA, `{"index":0,"option":"A"}`); wf.Code != 403 {
				t.Fatalf("expected 403 when non-owner answers daily, got %d", wf.Code)
			}
		}
		for qi := 0; qi < 5; qi++ {
			waD := req(http.MethodPost, "/api/v1/battles/daily/"+ds.AttemptID+"/answer", tokC, `{"index":`+string(rune('0'+qi))+`,"option":"A"}`)
			if waD.Code != 200 {
				t.Fatalf("daily answer d%d q%d: %d %s", day, qi, waD.Code, waD.Body.String())
			}
			var dsAfter DailySessionResponse
			_ = json.Unmarshal(waD.Body.Bytes(), &dsAfter)
			if day == 6 && qi == 4 && (!dsAfter.BadgeUnlocked || dsAfter.Streak != 7) {
				t.Fatalf("expected 7-day FDFS badge unlock, got streak=%d unlocked=%v", dsAfter.Streak, dsAfter.BadgeUnlocked)
			}
		}
	}
	var xpAfter, ledgerAfter int
	_ = pool.QueryRow(ctx, `SELECT xp FROM users WHERE id::text = $1`, uC).Scan(&xpAfter)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM score_ledger WHERE user_id::text = $1 AND source_type = 'daily_solo'`, uC).Scan(&ledgerAfter)
	if xpAfter != xpBefore || ledgerAfter != ledgerBefore {
		t.Fatalf("daily round MUST award zero XP and zero ledger rows! xp=%d->%d ledger=%d->%d", xpBefore, xpAfter, ledgerBefore, ledgerAfter)
	}

	// 5. History endpoint returns finished battles.
	wh := req(http.MethodGet, "/api/v1/me/battles", tokA, "")
	if wh.Code != 200 {
		t.Fatalf("history status %d", wh.Code)
	}
	var hr HistoryResponse
	_ = json.Unmarshal(wh.Body.Bytes(), &hr)
	if len(hr.Items) != 1 || hr.Items[0].BattleID != b.ID {
		t.Fatalf("unexpected history: %+v", hr)
	}

	// 6. Personalized Home Side A vs Side B + visitor fallback.
	var h3, h4 string
	_ = pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 3`).Scan(&h3)
	_ = pool.QueryRow(ctx, `SELECT id::text FROM heroes WHERE display_order = 4`).Scan(&h4)
	uD, tokD := mkSess("TEST_RankD", "saved", h3)
	uE, _ := mkSess("TEST_RankE", "saved", h4)
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM score_ledger WHERE user_id::text = ANY($1)`, []string{uD, uE})
		_, _ = pool.Exec(ctx, `DELETE FROM daily_attempts WHERE user_id::text = ANY($1)`, []string{uD, uE})
		_, _ = pool.Exec(ctx, `DELETE FROM battles WHERE id IN (SELECT battle_id FROM battle_players WHERE user_id::text = ANY($1))`, []string{uD, uE})
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id::text = ANY($1)`, []string{uD, uE})
	}()

	// Signed-out visitor -> empty rivalry (prompts user to choose their hero/rivalry).
	wAnon := req(http.MethodGet, "/api/v1/home", "", "")
	if wAnon.Code != 200 {
		t.Fatalf("home anon status %d", wAnon.Code)
	}
	var homeAnon HomeResponse
	_ = json.Unmarshal(wAnon.Body.Bytes(), &homeAnon)
	if homeAnon.FanbaseWar.IsPersonalized || homeAnon.FanbaseWar.RivalSource != "none" ||
		homeAnon.FanbaseWar.HeroA != nil || homeAnon.FanbaseWar.HeroB != nil {
		t.Fatalf("expected empty rivalry for visitor, got %+v", homeAnon.FanbaseWar)
	}

	// Signed-in user with no rival battles -> their hero on Side A; Side B is weekly_leader only if points > 0, else empty.
	wNoHist := req(http.MethodGet, "/api/v1/home", tokD, "")
	var homeNoHist HomeResponse
	_ = json.Unmarshal(wNoHist.Body.Bytes(), &homeNoHist)
	if !homeNoHist.FanbaseWar.IsPersonalized || homeNoHist.FanbaseWar.HeroA == nil || homeNoHist.FanbaseWar.HeroA.HeroID != h3 {
		t.Fatalf("expected personalized heroA=h3 for uD, got %+v", homeNoHist.FanbaseWar)
	}
	if homeNoHist.FanbaseWar.HeroB != nil && homeNoHist.FanbaseWar.RivalSource != "weekly_leader" {
		t.Fatalf("unexpected rivalSource without match history: %+v", homeNoHist.FanbaseWar)
	}

	// Record a finished non-bot battle between uD (h3) and uE (h4) -> Side B becomes h4 (match_history).
	var bRivalID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO battles (mode, is_ranked, is_bot, state, current_round, finished_at, finish_reason)
		VALUES ('quiz_1v1', FALSE, FALSE, 'finished', 5, $1, 'completed')
		RETURNING id::text
	`, clk.Now().UTC()).Scan(&bRivalID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO battle_players (battle_id, user_id, side, hero_id, account_type_snapshot)
		VALUES ($1::uuid, $2::uuid, 'A', $3::uuid, 'saved'),
		       ($1::uuid, $4::uuid, 'B', $5::uuid, 'saved')
	`, bRivalID, uD, h3, uE, h4); err != nil {
		t.Fatal(err)
	}
	wHist := req(http.MethodGet, "/api/v1/home", tokD, "")
	var homeHist HomeResponse
	_ = json.Unmarshal(wHist.Body.Bytes(), &homeHist)
	if !homeHist.FanbaseWar.IsPersonalized || homeHist.FanbaseWar.RivalSource != "match_history" ||
		homeHist.FanbaseWar.HeroA == nil || homeHist.FanbaseWar.HeroA.HeroID != h3 ||
		homeHist.FanbaseWar.HeroB == nil || homeHist.FanbaseWar.HeroB.HeroID != h4 {
		t.Fatalf("expected personalized match_history h3 vs h4 for uD, got %+v", homeHist.FanbaseWar)
	}
}