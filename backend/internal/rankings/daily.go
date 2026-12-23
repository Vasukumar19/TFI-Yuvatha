package rankings

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/questions"
	"tfi-yuvatha/backend/internal/scoring"
)

const DailyTotalQuestions = 5

func (s *Service) GetDailyStatus(ctx context.Context, userID string) (*DailyStatus, error) {
	now := s.clock.Now().UTC()
	today := scoring.DailyShowDate(now)
	ds := &DailyStatus{
		ISTDate:     today,
		NextResetAt: scoring.DailyShowNextReset(now),
		Status:      "not_started",
	}

	var streak int
	var hasBadge bool
	_ = s.pool.QueryRow(ctx, `
		SELECT u.daily_streak,
		       EXISTS (SELECT 1 FROM user_badges ub WHERE ub.user_id = u.id AND ub.badge_code = $2)
		FROM users u WHERE u.id::text = $1
	`, userID, scoring.BadgeFDFS).Scan(&streak, &hasBadge)
	ds.Streak = streak
	ds.BadgeEarned = hasBadge

	var attemptID, status string
	var curIdx, correct int
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, status, current_index, correct_count
		FROM daily_attempts
		WHERE user_id::text = $1 AND daily_ist_date = $2::date
	`, userID, today).Scan(&attemptID, &status, &curIdx, &correct)
	if err == nil {
		ds.AttemptID = &attemptID
		ds.Status = status
		ds.Completed = status == "completed"
		ds.CurrentIdx = curIdx
		ds.Correct = correct
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return ds, nil
}

// StartDaily creates or resumes today's (06:00 IST) 5-question solo round.
// Awards ZERO points and ZERO XP — streak and badge only.
func (s *Service) StartDaily(ctx context.Context, userID string) (*DailySessionResponse, error) {
	now := s.clock.Now().UTC()
	today := scoring.DailyShowDate(now)

	// Return existing attempt if already started/completed today.
	var existingID string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text FROM daily_attempts
		WHERE user_id::text = $1 AND daily_ist_date = $2::date
	`, userID, today).Scan(&existingID)
	if err == nil {
		return s.loadDailySession(ctx, existingID, userID, false)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	qs, err := s.qRepo.SelectForBattle(ctx, userID, "", DailyTotalQuestions, now)
	if err != nil {
		return nil, err
	}
	qIDs := make([]string, len(qs))
	for i, q := range qs {
		qIDs[i] = q.ID
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var attemptID string
	err = tx.QueryRow(ctx, `
		INSERT INTO daily_attempts (user_id, daily_ist_date, status, question_ids, current_index, correct_count, answers_json)
		VALUES ($1::uuid, $2::date, 'active', $3::uuid[], 0, 0, '[]'::jsonb)
		ON CONFLICT (user_id, daily_ist_date) DO NOTHING
		RETURNING id::text
	`, userID, today, qIDs).Scan(&attemptID)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = tx.Rollback(ctx)
		if err2 := s.pool.QueryRow(ctx, `
			SELECT id::text FROM daily_attempts
			WHERE user_id::text = $1 AND daily_ist_date = $2::date
		`, userID, today).Scan(&attemptID); err2 != nil {
			return nil, err2
		}
		return s.loadDailySession(ctx, attemptID, userID, false)
	}
	if err != nil {
		return nil, err
	}
	for _, qid := range qIDs {
		_, _ = tx.Exec(ctx, `
			INSERT INTO player_question_history (user_id, question_id, seen_at)
			VALUES ($1::uuid, $2::uuid, $3)
			ON CONFLICT (user_id, question_id) DO UPDATE SET seen_at = GREATEST(player_question_history.seen_at, EXCLUDED.seen_at)
		`, userID, qid, now)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.loadDailySession(ctx, attemptID, userID, false)
}

func (s *Service) AnswerDaily(ctx context.Context, attemptID, userID string, qIndex int, option string) (*DailySessionResponse, error) {
	option = strings.ToUpper(strings.TrimSpace(option))
	if !questions.IsValidOption(option) {
		return nil, ErrInvalidOption
	}
	now := s.clock.Now().UTC()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var ownerID, istDate, status string
	var qIDs []string
	var curIdx, correct int
	var rawAnswers []byte

	err = tx.QueryRow(ctx, `
		SELECT user_id::text, daily_ist_date::text, status, question_ids::text[], current_index, correct_count, answers_json
		FROM daily_attempts
		WHERE id::text = $1 FOR UPDATE
	`, attemptID).Scan(&ownerID, &istDate, &status, &qIDs, &curIdx, &correct, &rawAnswers)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if ownerID != userID {
		return nil, ErrForbidden
	}
	if status == "completed" {
		return nil, ErrDailyCompleted
	}
	if qIndex != curIdx || curIdx >= len(qIDs) {
		return nil, ErrBadQuestionIndex
	}

	var correctOpt, film string
	if err := tx.QueryRow(ctx, `
		SELECT correct_option, film FROM questions WHERE id::text = $1
	`, qIDs[curIdx]).Scan(&correctOpt, &film); err != nil {
		return nil, err
	}

	isRight := option == correctOpt
	if isRight {
		correct++
	}
	var answers []DailyAnswerRecord
	_ = json.Unmarshal(rawAnswers, &answers)
	answers = append(answers, DailyAnswerRecord{
		Index:         curIdx,
		ChosenOption:  option,
		CorrectOption: correctOpt,
		IsCorrect:     isRight,
		Film:          film,
	})
	encAnswers, _ := json.Marshal(answers)

	nextIdx := curIdx + 1
	newStatus := "active"
	var completedAt any
	badgeUnlocked := false
	if nextIdx >= len(qIDs) {
		newStatus = "completed"
		completedAt = now
		// Update streak & badge atomically — ZERO score_ledger rows, ZERO XP!
		var prevDate *string
		var prevStreak int
		if err := tx.QueryRow(ctx, `
			SELECT last_daily_ist_date::text, daily_streak FROM users WHERE id::text = $1 FOR UPDATE
		`, userID).Scan(&prevDate, &prevStreak); err != nil {
			return nil, err
		}
		newStreak, already := scoring.ComputeDailyStreak(prevDate, prevStreak, istDate)
		if !already {
			if _, err := tx.Exec(ctx, `
				UPDATE users SET daily_streak = $2, last_daily_ist_date = $3::date, updated_at = $4
				WHERE id::text = $1
			`, userID, newStreak, istDate, now); err != nil {
				return nil, err
			}
		}
		if newStreak >= scoring.FDFSTargetStreak {
			tag, err := tx.Exec(ctx, `
				INSERT INTO user_badges (user_id, badge_code)
				VALUES ($1::uuid, $2)
				ON CONFLICT (user_id, badge_code) DO NOTHING
			`, userID, scoring.BadgeFDFS)
			if err != nil {
				return nil, err
			}
			badgeUnlocked = tag.RowsAffected() == 1
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE daily_attempts SET
			status = $2,
			current_index = $3,
			correct_count = $4,
			answers_json = $5,
			completed_at = COALESCE(completed_at, $6)
		WHERE id::text = $1
	`, attemptID, newStatus, nextIdx, correct, encAnswers, completedAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.loadDailySession(ctx, attemptID, userID, badgeUnlocked)
}

func (s *Service) loadDailySession(ctx context.Context, attemptID, userID string, badgeUnlocked bool) (*DailySessionResponse, error) {
	var ownerID, istDate, status string
	var qIDs []string
	var curIdx, correct int
	var rawAnswers []byte

	err := s.pool.QueryRow(ctx, `
		SELECT user_id::text, daily_ist_date::text, status, question_ids::text[], current_index, correct_count, answers_json
		FROM daily_attempts
		WHERE id::text = $1
	`, attemptID).Scan(&ownerID, &istDate, &status, &qIDs, &curIdx, &correct, &rawAnswers)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if ownerID != userID {
		return nil, ErrForbidden
	}

	var answers []DailyAnswerRecord
	_ = json.Unmarshal(rawAnswers, &answers)
	if answers == nil {
		answers = []DailyAnswerRecord{}
	}

	var streak int
	_ = s.pool.QueryRow(ctx, `SELECT daily_streak FROM users WHERE id::text = $1`, userID).Scan(&streak)

	resp := &DailySessionResponse{
		AttemptID:     attemptID,
		ISTDate:       istDate,
		Status:        status,
		CurrentIndex:  curIdx,
		Total:         len(qIDs),
		CorrectCount:  correct,
		Streak:        streak,
		BadgeUnlocked: badgeUnlocked,
		ZeroPoints:    true,
		Answers:       answers,
	}

	// Only return the active question WITHOUT correctOption!
	if status == "active" && curIdx < len(qIDs) {
		var cat, prompt, oA, oB, oC, oD string
		var isTest bool
		if err := s.pool.QueryRow(ctx, `
			SELECT category, prompt, option_a, option_b, option_c, option_d, is_test
			FROM questions WHERE id::text = $1
		`, qIDs[curIdx]).Scan(&cat, &prompt, &oA, &oB, &oC, &oD, &isTest); err == nil {
			resp.Question = &DailyQuestionPublic{
				Index:    curIdx,
				Category: cat,
				Prompt:   prompt,
				Options: []ReviewOption{
					{Key: "A", Text: oA}, {Key: "B", Text: oB}, {Key: "C", Text: oC}, {Key: "D", Text: oD},
				},
				IsTest: isTest,
			}
		}
	}
	return resp, nil
}