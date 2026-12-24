package rankings

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/questions"
	"tfi-yuvatha/backend/internal/scoring"
	"tfi-yuvatha/backend/internal/users"
)

type Service struct {
	pool  *pgxpool.Pool
	rdb   *redis.Client
	qRepo questions.Repository
	clock battle.Clock
}

func NewService(pool *pgxpool.Pool, rdb *redis.Client, qRepo questions.Repository, clock battle.Clock) *Service {
	if clock == nil {
		clock = battle.RealClock{}
	}
	return &Service{pool: pool, rdb: rdb, qRepo: qRepo, clock: clock}
}

const (
	SiteOnlineKey    = "site_online_users"
	SiteOnlineWindow = 120 * time.Second
)

// PresenceMemberKey returns a privacy-safe Redis sorted-set member (never stores raw IP or UA).
func PresenceMemberKey(userID, clientIP, userAgent string) string {
	if userID != "" {
		return "u:" + userID
	}
	sum := sha256.Sum256([]byte(clientIP + "|" + userAgent))
	return "a:" + hex.EncodeToString(sum[:8])
}

func (s *Service) TouchAndCountOnline(ctx context.Context, memberKey string) int {
	if s.rdb == nil {
		return 0
	}
	now := s.clock.Now().UTC().Unix()
	cutoff := now - int64(SiteOnlineWindow.Seconds())
	pipe := s.rdb.Pipeline()
	if memberKey != "" {
		pipe.ZAdd(ctx, SiteOnlineKey, redis.Z{Score: float64(now), Member: memberKey})
	}
	pipe.ZRemRangeByScore(ctx, SiteOnlineKey, "-inf", fmt.Sprintf("%d", cutoff))
	pipe.Expire(ctx, SiteOnlineKey, 5*time.Minute)
	card := pipe.ZCard(ctx, SiteOnlineKey)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0
	}
	return int(card.Val())
}

func (s *Service) countOnline(ctx context.Context) int {
	return s.TouchAndCountOnline(ctx, "")
}

func (s *Service) GetHome(ctx context.Context, viewerUserID string) (*HomeResponse, error) {
	now := s.clock.Now().UTC()
	weekly, err := s.queryHeroRanks(ctx, "weekly", now)
	if err != nil {
		return nil, err
	}
	weekStart := scoring.ISTWeekStartString(now)
	totalWeeklyPts := 0
	for _, h := range weekly {
		totalWeeklyPts += h.Points
	}

	heroA, heroB, isPersonalized, rivalSource := s.pickHomeRivalry(ctx, viewerUserID, weekly, now)
	top3 := make([]HeroRankItem, 0, 3)
	for i := 0; i < len(weekly) && i < 3; i++ {
		top3 = append(top3, weekly[i])
	}

	recent, err := s.queryRecentBattles(ctx, 5)
	if err != nil {
		return nil, err
	}
	topFans, err := s.queryPlayerRanks(ctx, 5)
	if err != nil {
		return nil, err
	}

	daily := DailyStatus{
		ISTDate:     scoring.DailyShowDate(now),
		NextResetAt: scoring.DailyShowNextReset(now),
		Status:      "not_started",
	}
	if viewerUserID != "" {
		if ds, dErr := s.GetDailyStatus(ctx, viewerUserID); dErr == nil {
			daily = *ds
		}
	}

	return &HomeResponse{
		OnlineCount: func() int {
			if viewerUserID != "" {
				return s.TouchAndCountOnline(ctx, "u:"+viewerUserID)
			}
			return s.countOnline(ctx)
		}(),
		FanbaseWar: FanbaseWarSummary{
			WeekStart:      weekStart,
			IsEmpty:        totalWeeklyPts == 0,
			IsPersonalized: isPersonalized,
			RivalSource:    rivalSource,
			TotalPoints:    totalWeeklyPts,
			HeroA:          heroA,
			HeroB:          heroB,
		},
		Top3Heroes:    top3,
		RecentBattles: recent,
		TopFans:       topFans,
		Daily:         daily,
		ServerNow:     now,
	}, nil
}

func (s *Service) pickHomeRivalry(ctx context.Context, viewerUserID string, weekly []HeroRankItem, now time.Time) (heroA, heroB *HeroRankItem, isPersonalized bool, rivalSource string) {
	if len(weekly) >= 2 {
		a := weekly[0]
		b := weekly[1]
		heroA = &a
		heroB = &b
		rivalSource = "global_top2"
	}
	if viewerUserID == "" || len(weekly) < 2 {
		return heroA, heroB, false, rivalSource
	}

	var viewerHeroID string
	if err := s.pool.QueryRow(ctx, `SELECT selected_hero_id::text FROM users WHERE id = $1::uuid`, viewerUserID).Scan(&viewerHeroID); err != nil || viewerHeroID == "" {
		return heroA, heroB, false, rivalSource
	}

	byID := make(map[string]HeroRankItem, len(weekly))
	for _, h := range weekly {
		byID[h.HeroID] = h
	}
	mine, ok := byID[viewerHeroID]
	if !ok {
		return heroA, heroB, false, rivalSource
	}
	heroA = &mine
	isPersonalized = true

	// Prefer the rival hero this player faced most in non-bot finished battles (current IST week first, then all-time).
	in := now.In(scoring.IST)
	offset := (int(in.Weekday()) + 6) % 7
	weekStartUTC := time.Date(in.Year(), in.Month(), in.Day()-offset, 0, 0, 0, 0, scoring.IST).UTC()
	var rivalHeroID string
	if err := s.pool.QueryRow(ctx, `
		SELECT bp2.hero_id::text
		FROM battle_players bp1
		JOIN battle_players bp2 ON bp2.battle_id = bp1.battle_id AND bp2.user_id <> bp1.user_id
		JOIN battles b ON b.id = bp1.battle_id
		WHERE bp1.user_id = $1::uuid
		  AND bp2.hero_id <> $2::uuid
		  AND b.is_bot = FALSE
		  AND b.state IN ('finished', 'forfeited')
		GROUP BY bp2.hero_id
		ORDER BY COUNT(*) FILTER (WHERE b.finished_at >= $3) DESC,
		         COUNT(*) DESC,
		         MAX(b.finished_at) DESC
		LIMIT 1
	`, viewerUserID, viewerHeroID, weekStartUTC).Scan(&rivalHeroID); err == nil && rivalHeroID != "" {
		if r, exists := byID[rivalHeroID]; exists {
			heroB = &r
			return heroA, heroB, true, "match_history"
		}
	}

	// Fallback for signed-in user with no rival battle history: highest-ranked other hero this week.
	for i := range weekly {
		if weekly[i].HeroID != viewerHeroID {
			r := weekly[i]
			heroB = &r
			return heroA, heroB, true, "weekly_leader"
		}
	}
	return heroA, heroB, false, rivalSource
}

func (s *Service) GetRankings(ctx context.Context, tab string) (*RankingsResponse, error) {
	now := s.clock.Now().UTC()
	tab = strings.ToLower(strings.TrimSpace(tab))
	if tab == "" {
		tab = "weekly"
	}

	resp := &RankingsResponse{Tab: tab, ServerNow: now}
	switch tab {
	case "knowledge", "power", "weekly", "monthly":
		if tab == "weekly" {
			resp.PeriodKey = scoring.ISTWeekStartString(now)
		} else if tab == "monthly" {
			resp.PeriodKey = scoring.ISTMonthStartString(now)
		} else {
			resp.PeriodKey = "all_time"
		}
		heroes, err := s.queryHeroRanks(ctx, tab, now)
		if err != nil {
			return nil, err
		}
		empty := true
		for _, h := range heroes {
			if tab == "knowledge" {
				if h.AnsweredCount > 0 {
					empty = false
					break
				}
			} else if h.Points > 0 {
				empty = false
				break
			}
		}
		resp.Heroes = heroes
		resp.IsEmpty = empty
		return resp, nil

	case "players":
		resp.PeriodKey = "all_time"
		players, err := s.queryPlayerRanks(ctx, 50)
		if err != nil {
			return nil, err
		}
		resp.Players = players
		resp.IsEmpty = len(players) == 0
		return resp, nil

	case "studio":
		resp.PeriodKey = "all_time"
		players, err := s.queryStudioRanks(ctx, 50)
		if err != nil {
			return nil, err
		}
		resp.Players = players
		resp.IsEmpty = len(players) == 0
		return resp, nil

	default:
		return nil, ErrInvalidTab
	}
}

func (s *Service) queryHeroRanks(ctx context.Context, tab string, now time.Time) ([]HeroRankItem, error) {
	var rows pgx.Rows
	var err error
	switch tab {
	case "knowledge":
		rows, err = s.pool.Query(ctx, `
			SELECT h.id::text, h.slug, h.name, h.monogram, h.epithet, h.display_order, h.chant_line, h.chant_movie,
			       0 AS points,
			       COALESCE(SUM(sl.answered_count) FILTER (WHERE sl.counts_for_knowledge = TRUE), 0) AS answered_cnt,
			       COALESCE(SUM(sl.correct_count)  FILTER (WHERE sl.counts_for_knowledge = TRUE), 0) AS correct_cnt
			FROM heroes h
			LEFT JOIN score_ledger sl ON sl.hero_id = h.id
			WHERE h.active = TRUE
			GROUP BY h.id
			ORDER BY
				(CASE WHEN COALESCE(SUM(sl.answered_count) FILTER (WHERE sl.counts_for_knowledge = TRUE), 0) >= $1 THEN 1 ELSE 0 END) DESC,
				(CASE WHEN COALESCE(SUM(sl.answered_count) FILTER (WHERE sl.counts_for_knowledge = TRUE), 0) >= $1
				      THEN (SUM(sl.correct_count) FILTER (WHERE sl.counts_for_knowledge = TRUE))::float /
				           NULLIF(SUM(sl.answered_count) FILTER (WHERE sl.counts_for_knowledge = TRUE), 0)
				      ELSE -1 END) DESC,
				answered_cnt DESC,
				h.display_order ASC
		`, KnowledgeMinAnswers)
	case "power":
		rows, err = s.pool.Query(ctx, `
			SELECT h.id::text, h.slug, h.name, h.monogram, h.epithet, h.display_order, h.chant_line, h.chant_movie,
			       COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_war = TRUE), 0) AS points,
			       COALESCE(SUM(sl.answered_count) FILTER (WHERE sl.counts_for_knowledge = TRUE), 0) AS answered_cnt,
			       COALESCE(SUM(sl.correct_count)  FILTER (WHERE sl.counts_for_knowledge = TRUE), 0) AS correct_cnt
			FROM heroes h
			LEFT JOIN score_ledger sl ON sl.hero_id = h.id
			WHERE h.active = TRUE
			GROUP BY h.id
			ORDER BY points DESC, h.display_order ASC
		`)
	case "weekly":
		weekStart := scoring.ISTWeekStartString(now)
		rows, err = s.pool.Query(ctx, `
			SELECT h.id::text, h.slug, h.name, h.monogram, h.epithet, h.display_order, h.chant_line, h.chant_movie,
			       COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_war = TRUE AND sl.ist_week_start = $1::date), 0) AS points,
			       COALESCE(SUM(sl.answered_count) FILTER (WHERE sl.counts_for_knowledge = TRUE AND sl.ist_week_start = $1::date), 0) AS answered_cnt,
			       COALESCE(SUM(sl.correct_count)  FILTER (WHERE sl.counts_for_knowledge = TRUE AND sl.ist_week_start = $1::date), 0) AS correct_cnt
			FROM heroes h
			LEFT JOIN score_ledger sl ON sl.hero_id = h.id
			WHERE h.active = TRUE
			GROUP BY h.id
			ORDER BY points DESC, h.display_order ASC
		`, weekStart)
	case "monthly":
		monthStart := scoring.ISTMonthStartString(now)
		rows, err = s.pool.Query(ctx, `
			SELECT h.id::text, h.slug, h.name, h.monogram, h.epithet, h.display_order, h.chant_line, h.chant_movie,
			       COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_war = TRUE AND sl.ist_day >= $1::date), 0) AS points,
			       COALESCE(SUM(sl.answered_count) FILTER (WHERE sl.counts_for_knowledge = TRUE AND sl.ist_day >= $1::date), 0) AS answered_cnt,
			       COALESCE(SUM(sl.correct_count)  FILTER (WHERE sl.counts_for_knowledge = TRUE AND sl.ist_day >= $1::date), 0) AS correct_cnt
			FROM heroes h
			LEFT JOIN score_ledger sl ON sl.hero_id = h.id
			WHERE h.active = TRUE
			GROUP BY h.id
			ORDER BY points DESC, h.display_order ASC
		`, monthStart)
	default:
		return nil, ErrInvalidTab
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]HeroRankItem, 0, 10)
	rank := 1
	for rows.Next() {
		var h HeroRankItem
		if err := rows.Scan(
			&h.HeroID, &h.Slug, &h.Name, &h.Monogram, &h.Epithet, &h.DisplayOrder, &h.ChantLine, &h.ChantMovie,
			&h.Points, &h.AnsweredCount, &h.CorrectCount,
		); err != nil {
			return nil, err
		}
		h.Rank = rank
		h.RequiredAnswers = KnowledgeMinAnswers
		if h.AnsweredCount >= KnowledgeMinAnswers {
			h.Qualified = true
			pct := (h.CorrectCount * 100) / h.AnsweredCount
			h.AccuracyPct = &pct
		}
		out = append(out, h)
		rank++
	}
	return out, rows.Err()
}

func (s *Service) queryPlayerRanks(ctx context.Context, limit int) ([]PlayerRankItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.handle, u.avatar_key, COALESCE(h.name, '-'), COALESCE(h.monogram, '-'),
		       COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_player_rank = TRUE), 0) AS pts,
		       u.xp
		FROM users u
		LEFT JOIN heroes h ON h.id = u.selected_hero_id
		LEFT JOIN score_ledger sl ON sl.user_id = u.id
		WHERE u.account_type = 'saved' AND u.status = 'active'
		GROUP BY u.id, h.name, h.monogram
		HAVING COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_player_rank = TRUE), 0) > 0
		ORDER BY pts DESC, u.xp DESC, u.handle ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]PlayerRankItem, 0, limit)
	rank := 1
	for rows.Next() {
		var p PlayerRankItem
		if err := rows.Scan(&p.Handle, &p.AvatarKey, &p.HeroName, &p.HeroMonogram, &p.Points, &p.XP); err != nil {
			return nil, err
		}
		p.Rank = rank
		p.Level = users.ComputeLevel(p.XP)
		out = append(out, p)
		rank++
	}
	return out, rows.Err()
}

func (s *Service) queryStudioRanks(ctx context.Context, limit int) ([]PlayerRankItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.handle, u.avatar_key, COALESCE(h.name, '-'), COALESCE(h.monogram, '-'),
		       COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_studio_rank = TRUE), 0) AS pts,
		       u.xp
		FROM users u
		LEFT JOIN heroes h ON h.id = u.selected_hero_id
		LEFT JOIN score_ledger sl ON sl.user_id = u.id
		WHERE u.account_type = 'saved' AND u.status = 'active'
		GROUP BY u.id, h.name, h.monogram
		HAVING COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_studio_rank = TRUE), 0) > 0
		ORDER BY pts DESC, u.handle ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]PlayerRankItem, 0, limit)
	rank := 1
	for rows.Next() {
		var p PlayerRankItem
		if err := rows.Scan(&p.Handle, &p.AvatarKey, &p.HeroName, &p.HeroMonogram, &p.Points, &p.XP); err != nil {
			return nil, err
		}
		p.Rank = rank
		p.Level = users.ComputeLevel(p.XP)
		out = append(out, p)
		rank++
	}
	return out, rows.Err()
}

func (s *Service) queryRecentBattles(ctx context.Context, limit int) ([]RecentBattle, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			b.id::text, b.mode, b.is_ranked, COALESCE(b.finish_reason, 'completed'), b.finished_at,
			b.winner_user_id::text,
			ua.id::text, ua.handle, ha.monogram, bpa.score,
			ub.id::text, ub.handle, hb.monogram, bpb.score
		FROM battles b
		JOIN battle_players bpa ON bpa.battle_id = b.id AND bpa.side = 'A'
		JOIN users ua ON ua.id = bpa.user_id
		JOIN heroes ha ON ha.id = bpa.hero_id
		JOIN battle_players bpb ON bpb.battle_id = b.id AND bpb.side = 'B'
		JOIN users ub ON ub.id = bpb.user_id
		JOIN heroes hb ON hb.id = bpb.hero_id
		WHERE b.state IN ('completed', 'finished', 'forfeited')
		  AND b.is_bot = FALSE
		  AND b.finished_at IS NOT NULL
		ORDER BY b.finished_at DESC, b.id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]RecentBattle, 0, limit)
	for rows.Next() {
		var rb RecentBattle
		var winnerID *string
		var aID, bID string
		if err := rows.Scan(
			&rb.BattleID, &rb.Mode, &rb.IsRanked, &rb.Reason, &rb.FinishedAt, &winnerID,
			&aID, &rb.AHandle, &rb.AHeroMono, &rb.AScore,
			&bID, &rb.BHandle, &rb.BHeroMono, &rb.BScore,
		); err != nil {
			return nil, err
		}
		rb.WinnerSide = "DRAW"
		if winnerID != nil {
			if *winnerID == aID {
				rb.WinnerSide = "A"
			} else if *winnerID == bID {
				rb.WinnerSide = "B"
			}
		}
		out = append(out, rb)
	}
	return out, rows.Err()
}

func (s *Service) GetMyBattles(ctx context.Context, userID, cursor string, limit int) (*HistoryResponse, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	var cursorTime *time.Time
	var cursorID *string
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err == nil {
			parts := strings.SplitN(string(raw), "|", 2)
			if len(parts) == 2 {
				if ts, pErr := time.Parse(time.RFC3339Nano, parts[0]); pErr == nil {
					cursorTime = &ts
					cursorID = &parts[1]
				}
			}
		}
	}

	var rows pgx.Rows
	var err error
	const baseSQL = `
		SELECT
			b.id::text, b.mode, b.is_ranked, b.is_bot, COALESCE(b.finish_reason, 'completed'),
			b.winner_user_id::text, b.finished_at,
			me.score, me.points_counted, me.cap_reason, me.xp_awarded, hme.name,
			op.score, uo.handle, hop.name
		FROM battle_players me
		JOIN battles b ON b.id = me.battle_id
		JOIN heroes hme ON hme.id = me.hero_id
		JOIN battle_players op ON op.battle_id = b.id AND op.user_id <> me.user_id
		JOIN users uo ON uo.id = op.user_id
		JOIN heroes hop ON hop.id = op.hero_id
		WHERE me.user_id::text = $1
		  AND b.state IN ('completed', 'finished', 'forfeited')
		  AND b.finished_at IS NOT NULL
	`
	if cursorTime != nil && cursorID != nil {
		rows, err = s.pool.Query(ctx, baseSQL+`
		  AND (b.finished_at, b.id::text) < ($2, $3)
		ORDER BY b.finished_at DESC, b.id DESC
		LIMIT $4`, userID, *cursorTime, *cursorID, limit+1)
	} else {
		rows, err = s.pool.Query(ctx, baseSQL+`
		ORDER BY b.finished_at DESC, b.id DESC
		LIMIT $2`, userID, limit+1)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]HistoryStub, 0, limit)
	for rows.Next() {
		var h HistoryStub
		var reason string
		var winnerID *string
		if err := rows.Scan(
			&h.BattleID, &h.Mode, &h.IsRanked, &h.IsBot, &reason, &winnerID, &h.FinishedAt,
			&h.MyScore, &h.PointsCounted, &h.CapReason, &h.XPAwarded, &h.MyHero,
			&h.OpponentScore, &h.OpponentHandle, &h.OpponentHero,
		); err != nil {
			return nil, err
		}
		h.Outcome = formatOutcome(userID, winnerID, reason)
		items = append(items, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var nextCursor *string
	if len(items) > limit {
		last := items[limit-1]
		items = items[:limit]
		tok := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%s|%s", last.FinishedAt.UTC().Format(time.RFC3339Nano), last.BattleID)))
		nextCursor = &tok
	}
	return &HistoryResponse{Items: items, NextCursor: nextCursor}, nil
}

// GetBattleResult returns full report card + 5-round answer review.
// Strictly restricted to the TWO players in the battle (403 for everyone else).
func (s *Service) GetBattleResult(ctx context.Context, battleID, viewerUserID string) (*BattleResultResponse, error) {
	var mode, state, reason string
	var isRanked, isBot bool
	var winnerID, rematchBattleID *string
	var finishedAt *time.Time

	err := s.pool.QueryRow(ctx, `
		SELECT mode, is_ranked, is_bot, state, COALESCE(finish_reason, 'completed'),
		       winner_user_id::text, rematch_battle_id::text, finished_at
		FROM battles
		WHERE id::text = $1
	`, battleID).Scan(&mode, &isRanked, &isBot, &state, &reason, &winnerID, &rematchBattleID, &finishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !battle.IsTerminalState(state) {
		return nil, ErrBattleNotSettled
	}

	type pRow struct {
		userID, handle, avatarKey, heroName, heroMono string
		score, correctCount, correctMs, xpAwarded     int
		pointsCounted, rematchAccepted, rematchDecl   bool
		capReason                                     *string
		badgesEarned                                  []string
	}
	pRows, err := s.pool.Query(ctx, `
		SELECT bp.user_id::text, u.handle, u.avatar_key, h.name, h.monogram,
		       bp.score, bp.correct_count, bp.correct_response_ms, bp.xp_awarded,
		       bp.points_counted, bp.cap_reason, bp.badges_earned,
		       bp.rematch_accepted, bp.rematch_declined
		FROM battle_players bp
		JOIN users u ON u.id = bp.user_id
		JOIN heroes h ON h.id = bp.hero_id
		WHERE bp.battle_id::text = $1
	`, battleID)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()

	var players []pRow
	for pRows.Next() {
		var pr pRow
		if err := pRows.Scan(
			&pr.userID, &pr.handle, &pr.avatarKey, &pr.heroName, &pr.heroMono,
			&pr.score, &pr.correctCount, &pr.correctMs, &pr.xpAwarded,
			&pr.pointsCounted, &pr.capReason, &pr.badgesEarned,
			&pr.rematchAccepted, &pr.rematchDecl,
		); err != nil {
			return nil, err
		}
		players = append(players, pr)
	}
	if err := pRows.Err(); err != nil {
		return nil, err
	}

	meIdx := -1
	for i := range players {
		if players[i].userID == viewerUserID {
			meIdx = i
			break
		}
	}
	if meIdx < 0 || len(players) != 2 {
		return nil, ErrForbidden
	}
	me := players[meIdx]
	rival := players[1-meIdx]

	var ledgerPts int
	_ = s.pool.QueryRow(ctx, `
		SELECT COALESCE(points, 0) FROM score_ledger
		WHERE battle_id::text = $1 AND user_id::text = $2
	`, battleID, viewerUserID).Scan(&ledgerPts)

	rRows, err := s.pool.Query(ctx, `
		SELECT br.round_no, br.multiplier, q.category, q.film, q.is_test, q.prompt,
		       q.option_a, q.option_b, q.option_c, q.option_d, q.correct_option,
		       COALESCE(am.chosen_option, ''), COALESCE(am.is_correct, FALSE),
		       COALESCE(am.base_points, 0), COALESCE(am.speed_bonus, 0),
		       COALESCE(am.points_awarded, 0), COALESCE(am.response_ms, 0),
		       COALESCE(ao.chosen_option, '')
		FROM battle_rounds br
		JOIN questions q ON q.id = br.question_id
		LEFT JOIN battle_answers am ON am.battle_id = br.battle_id AND am.round_no = br.round_no AND am.user_id::text = $2
		LEFT JOIN battle_answers ao ON ao.battle_id = br.battle_id AND ao.round_no = br.round_no AND ao.user_id::text = $3
		WHERE br.battle_id::text = $1
		ORDER BY br.round_no ASC
	`, battleID, me.userID, rival.userID)
	if err != nil {
		return nil, err
	}
	defer rRows.Close()

	review := make([]AnswerReviewItem, 0, 5)
	roundSum := 0
	for rRows.Next() {
		var it AnswerReviewItem
		var oA, oB, oC, oD string
		if err := rRows.Scan(
			&it.Round, &it.Multiplier, &it.Category, &it.Film, &it.IsTest, &it.Prompt,
			&oA, &oB, &oC, &oD, &it.CorrectOption,
			&it.MyChoice, &it.IsCorrect, &it.BasePoints, &it.SpeedBonus, &it.PointsAwarded, &it.ResponseMs,
			&it.RivalChoice,
		); err != nil {
			return nil, err
		}
		it.Options = []ReviewOption{
			{Key: "A", Text: oA}, {Key: "B", Text: oB}, {Key: "C", Text: oC}, {Key: "D", Text: oD},
		}
		roundSum += it.PointsAwarded
		review = append(review, it)
	}
	if err := rRows.Err(); err != nil {
		return nil, err
	}

	var winnerHandle *string
	if winnerID != nil {
		wh := rival.handle
		if *winnerID == me.userID {
			wh = me.handle
		}
		winnerHandle = &wh
	}
	badges := me.badgesEarned
	if badges == nil {
		badges = []string{}
	}
	finTime := time.Time{}
	if finishedAt != nil {
		finTime = *finishedAt
	}

	return &BattleResultResponse{
		BattleID:        battleID,
		Mode:            mode,
		IsRanked:        isRanked,
		IsBot:           isBot,
		FinishReason:    reason,
		Outcome:         formatOutcome(me.userID, winnerID, reason),
		WinnerHandle:    winnerHandle,
		Me:              ResultPlayer{Handle: me.handle, AvatarKey: me.avatarKey, HeroName: me.heroName, HeroMonogram: me.heroMono, Score: me.score, CorrectCount: me.correctCount, CorrectResponseMs: me.correctMs, IsBot: false},
		Rival:           ResultPlayer{Handle: rival.handle, AvatarKey: rival.avatarKey, HeroName: rival.heroName, HeroMonogram: rival.heroMono, Score: rival.score, CorrectCount: rival.correctCount, CorrectResponseMs: rival.correctMs, IsBot: isBot},
		RoundSum:        roundSum,
		PointsAwarded:   ledgerPts,
		PointsCounted:   me.pointsCounted,
		CapReason:       me.capReason,
		XPAwarded:       me.xpAwarded,
		BadgesEarned:    badges,
		ShareImageURL:   "/api/v1/battles/" + battleID + "/share.png",
		RematchAccepted: me.rematchAccepted,
		RivalRematch:    rival.rematchAccepted,
		RematchDeclined: me.rematchDecl || rival.rematchDecl,
		RematchBattleID: rematchBattleID,
		FinishedAt:      finTime,
		AnswerReview:    review,
	}, nil
}

// GetShareCardData loads ONLY public display metadata for the 9:16 PNG card.
func (s *Service) GetShareCardData(ctx context.Context, battleID string) (*ShareCardData, error) {
	var state, reason string
	var isRanked, isBot bool
	var winnerID *string
	var aID, aHandle, aMono, aHero, bID, bHandle, bMono, bHero string
	var aScore, bScore int

	err := s.pool.QueryRow(ctx, `
		SELECT
			b.state, b.is_ranked, b.is_bot, COALESCE(b.finish_reason, 'completed'), b.winner_user_id::text,
			ua.id::text, ua.handle, ha.monogram, ha.name, bpa.score,
			ub.id::text, ub.handle, hb.monogram, hb.name, bpb.score
		FROM battles b
		JOIN battle_players bpa ON bpa.battle_id = b.id AND bpa.side = 'A'
		JOIN users ua ON ua.id = bpa.user_id
		JOIN heroes ha ON ha.id = bpa.hero_id
		JOIN battle_players bpb ON bpb.battle_id = b.id AND bpb.side = 'B'
		JOIN users ub ON ub.id = bpb.user_id
		JOIN heroes hb ON hb.id = bpb.hero_id
		WHERE b.id::text = $1
	`, battleID).Scan(&state, &isRanked, &isBot, &reason, &winnerID,
		&aID, &aHandle, &aMono, &aHero, &aScore,
		&bID, &bHandle, &bMono, &bHero, &bScore)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !battle.IsTerminalState(state) {
		return nil, ErrBattleNotSettled
	}

	modeBadge := "UNRANKED 1V1"
	if isBot {
		modeBadge = "BOT PRACTICE 0 PTS"
	} else if isRanked {
		modeBadge = "RANKED 1V1"
	}

	winnerText := "DRAW MATCH"
	winnerHandle := ""
	winnerHero := ""
	isDraw := winnerID == nil
	if winnerID != nil {
		if *winnerID == aID {
			winnerHandle, winnerHero = aHandle, aHero
			winnerText = "WIN: " + aHandle
		} else {
			winnerHandle, winnerHero = bHandle, bHero
			winnerText = "WIN: " + bHandle
		}
		if reason == "forfeit" {
			winnerText += " (F)"
		}
	}

	return &ShareCardData{
		AHandle: aHandle, AHeroMono: aMono, AHeroName: aHero, AScore: aScore,
		BHandle: bHandle, BHeroMono: bMono, BHeroName: bHero, BScore: bScore,
		WinnerText: winnerText, WinnerHandle: winnerHandle, WinnerHero: winnerHero,
		IsDraw: isDraw, ModeBadge: modeBadge,
	}, nil
}

func formatOutcome(meID string, winnerID *string, reason string) string {
	if winnerID == nil {
		return "DRAW"
	}
	if *winnerID == meID {
		if reason == "forfeit" {
			return "FORFEIT_WIN"
		}
		return "WIN"
	}
	if reason == "forfeit" {
		return "FORFEIT_LOSS"
	}
	return "LOSS"
}

func ParseLimit(raw string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return def
	}
	if n > 50 {
		return 50
	}
	return n
}