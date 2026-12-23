package studio

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/scoring"
)

func loadSavedUserHero(ctx context.Context, tx pgx.Tx, userID string) (heroID string, isSaved bool, err error) {
	var acct string
	var h *string
	err = tx.QueryRow(ctx, `
		SELECT account_type, selected_hero_id::text
		FROM users
		WHERE id = $1::uuid AND status = 'active'
	`, userID).Scan(&acct, &h)
	if err != nil {
		return "", false, err
	}
	if acct != "saved" || h == nil || *h == "" {
		return "", false, nil
	}
	return *h, true, nil
}

// awardCreationPointsTx awards +10 for an approved public or Friends-only creation.
// Max 3 rewarded creations per day (00:00 IST). Saved accounts only. Never counts in Fanbase War.
func awardCreationPointsTx(ctx context.Context, tx pgx.Tx, userID, creationID string, now time.Time) (bool, error) {
	heroID, ok, err := loadSavedUserHero(ctx, tx, userID)
	if err != nil || !ok {
		return false, err
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('studio_create:' || $1))`, userID); err != nil {
		return false, err
	}
	istDay := scoring.ISTDayString(now)
	istWeek := scoring.ISTWeekStartString(now)
	var todayCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM score_ledger
		WHERE user_id = $1::uuid
		  AND source_type = 'studio_award'
		  AND ist_day = $2::date
		  AND idempotency_key LIKE 'studio:create:%'
	`, userID, istDay).Scan(&todayCount); err != nil {
		return false, err
	}
	if todayCount >= MaxDailyCreationAwards {
		return false, nil
	}
	key := "studio:create:" + creationID
	tag, err := tx.Exec(ctx, `
		INSERT INTO score_ledger (
			idempotency_key, user_id, hero_id, creation_id, source_type, points,
			correct_count, answered_count,
			counts_for_war, counts_for_knowledge, counts_for_player_rank, counts_for_studio_rank,
			ist_week_start, ist_day, created_at
		) VALUES (
			$1, $2::uuid, $3::uuid, $4::uuid, 'studio_award', $5,
			0, 0,
			FALSE, FALSE, FALSE, TRUE,
			$6::date, $7::date, $8
		)
		ON CONFLICT (idempotency_key) DO NOTHING
	`, key, userID, heroID, creationID, CreationAwardPoints, istWeek, istDay, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// awardVoteReceivedPointsTx awards +2 per vote received, max 100 pts per target/creation.
// Saved accounts only. Voting itself awards 0 points. Never counts in Fanbase War.
func awardVoteReceivedPointsTx(ctx context.Context, tx pgx.Tx, authorID, creationID, targetType, targetID, voterID string, now time.Time) (bool, error) {
	if authorID == "" || authorID == voterID {
		return false, nil
	}
	heroID, ok, err := loadSavedUserHero(ctx, tx, authorID)
	if err != nil || !ok {
		return false, err
	}
	capScope := creationID
	if targetType == "flop_fix" || targetType == "dialogue_pair" {
		capScope = targetType + ":" + targetID
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('studio_vote:' || $1))`, capScope); err != nil {
		return false, err
	}
	var currentSum int
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(points), 0) FROM score_ledger
		WHERE source_type = 'studio_award'
		  AND creation_id = $1::uuid
		  AND idempotency_key LIKE 'studio:vote:%'
	`, creationID).Scan(&currentSum); err != nil {
		return false, err
	}
	if currentSum >= MaxVoteAwardPerCreation {
		return false, nil
	}
	pts := VoteAwardPoints
	if currentSum+pts > MaxVoteAwardPerCreation {
		pts = MaxVoteAwardPerCreation - currentSum
	}
	istDay := scoring.ISTDayString(now)
	istWeek := scoring.ISTWeekStartString(now)
	key := fmt.Sprintf("studio:vote:%s:%s:%s", targetType, targetID, voterID)
	tag, err := tx.Exec(ctx, `
		INSERT INTO score_ledger (
			idempotency_key, user_id, hero_id, creation_id, source_type, points,
			correct_count, answered_count,
			counts_for_war, counts_for_knowledge, counts_for_player_rank, counts_for_studio_rank,
			ist_week_start, ist_day, created_at
		) VALUES (
			$1, $2::uuid, $3::uuid, $4::uuid, 'studio_award', $5,
			0, 0,
			FALSE, FALSE, FALSE, TRUE,
			$6::date, $7::date, $8
		)
		ON CONFLICT (idempotency_key) DO NOTHING
	`, key, authorID, heroID, creationID, pts, istWeek, istDay, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// awardWinnerPointsTx awards +50 once when a creation closes with >= 10 total votes.
// Saved accounts only. Never counts in Fanbase War.
func awardWinnerPointsTx(ctx context.Context, tx pgx.Tx, winnerID, creationID string, totalVotes int, now time.Time) (bool, error) {
	if winnerID == "" || totalVotes < WinnerMinVotes {
		return false, nil
	}
	heroID, ok, err := loadSavedUserHero(ctx, tx, winnerID)
	if err != nil || !ok {
		return false, err
	}
	istDay := scoring.ISTDayString(now)
	istWeek := scoring.ISTWeekStartString(now)
	key := "studio:win:" + creationID
	tag, err := tx.Exec(ctx, `
		INSERT INTO score_ledger (
			idempotency_key, user_id, hero_id, creation_id, source_type, points,
			correct_count, answered_count,
			counts_for_war, counts_for_knowledge, counts_for_player_rank, counts_for_studio_rank,
			ist_week_start, ist_day, created_at
		) VALUES (
			$1, $2::uuid, $3::uuid, $4::uuid, 'studio_award', $5,
			0, 0,
			FALSE, FALSE, FALSE, TRUE,
			$6::date, $7::date, $8
		)
		ON CONFLICT (idempotency_key) DO NOTHING
	`, key, winnerID, heroID, creationID, WinnerBonusPoints, istWeek, istDay, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}