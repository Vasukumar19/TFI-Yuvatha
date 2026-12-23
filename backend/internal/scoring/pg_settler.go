package scoring

import (
	"context"
	"sort"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/battle"
)

// SettleBattleTx writes append-only score_ledger rows, XP, streaks, badges, and
// battle_players settlement metadata INSIDE the same PostgreSQL transaction that
// marks the battle completed/forfeited. Any failure rolls back the entire battle settlement.
func SettleBattleTx(ctx context.Context, tx pgx.Tx, res battle.Result, st battle.BattleState) error {
	now := res.SettledAt.UTC()
	if now.IsZero() {
		now = res.FinishedAt.UTC()
	}
	istDay := ISTDayString(now)
	istWeek := ISTWeekStartString(now)

	// Lock and update in sorted user_id order to avoid AB/BA deadlocks.
	order := []int{0, 1}
	sort.Slice(order, func(i, j int) bool {
		return st.Players[order[i]].UserID < st.Players[order[j]].UserID
	})

	r3Scores := [2]int{
		EvaluateRound3Score(st, st.Players[0].UserID),
		EvaluateRound3Score(st, st.Players[1].UserID),
	}

	for _, idx := range order {
		p := st.Players[idx]
		opp := st.Players[1-idx]
		isWinner := res.WinnerUserID != nil && *res.WinnerUserID == p.UserID
		isLoser := res.WinnerUserID != nil && *res.WinnerUserID != p.UserID

		var capReason *string
		setCap := func(r string) { capReason = &r }

		switch {
		case st.Battle.IsBot:
			setCap(CapBot)
		case !st.Battle.IsRanked:
			setCap(CapUnranked)
		case p.AccountTypeSnapshot != "saved":
			setCap(CapGuest)
		default:
			var dailyCount int
			if err := tx.QueryRow(ctx, `
				SELECT COUNT(*)
				FROM score_ledger
				WHERE user_id::text = $1
				  AND source_type = 'ranked_battle'
				  AND counts_for_war = TRUE
				  AND ist_day = $2::date
			`, p.UserID, istDay).Scan(&dailyCount); err != nil {
				return err
			}
			if dailyCount >= MaxDailyRankedBattles {
				setCap(CapDaily)
			} else {
				var oppCount int
				if err := tx.QueryRow(ctx, `
					SELECT COUNT(*)
					FROM score_ledger sl
					JOIN battle_players bp2 ON bp2.battle_id = sl.battle_id AND bp2.user_id::text = $3
					WHERE sl.user_id::text = $1
					  AND sl.source_type = 'ranked_battle'
					  AND sl.counts_for_war = TRUE
					  AND sl.ist_day = $2::date
				`, p.UserID, istDay, opp.UserID).Scan(&oppCount); err != nil {
					return err
				}
				if oppCount >= MaxDailyMatchesPerRival {
					setCap(CapOpponent)
				}
			}
		}

		xpAwarded := 0
		pointsCounted := false
		badgesEarned := []string{}

		if capReason == nil {
			answered := CountAnswered(st, p.UserID)
			key := IdempotencyKey(st.Battle.ID, p.UserID)
			if _, err := tx.Exec(ctx, `
				INSERT INTO score_ledger (
					idempotency_key, user_id, hero_id, battle_id, source_type,
					points, correct_count, answered_count,
					counts_for_war, counts_for_knowledge, counts_for_player_rank, counts_for_studio_rank,
					ist_week_start, ist_day, created_at
				) VALUES (
					$1, $2::uuid, $3::uuid, $4::uuid, 'ranked_battle',
					$5, $6, $7,
					TRUE, TRUE, TRUE, FALSE,
					$8::date, $9::date, $10
				)
			`, key, p.UserID, p.HeroID, st.Battle.ID, p.Score, p.CorrectCount, answered, istWeek, istDay, now); err != nil {
				return err
			}

			var curDialogueStreak int
			if err := tx.QueryRow(ctx, `
				SELECT dialogue_correct_streak FROM users WHERE id::text = $1 FOR UPDATE
			`, p.UserID).Scan(&curDialogueStreak); err != nil {
				return err
			}
			newDialogueStreak, unlockDialogue := EvaluateDialogueStreak(curDialogueStreak, st, p.UserID)
			unlockIntervalBang := isWinner && res.FinishReason != battle.ReasonForfeit && r3Scores[idx] < r3Scores[1-idx]

			xpAwarded = ComputeXP(isWinner, p.CorrectCount)
			pointsCounted = true

			if _, err := tx.Exec(ctx, `
				UPDATE users SET
					xp = xp + $2,
					dialogue_correct_streak = $3,
					last_played_at = $4,
					loss_streak = CASE
						WHEN $5 THEN 0
						WHEN $6 THEN loss_streak + 1
						ELSE loss_streak
					END,
					updated_at = $4
				WHERE id::text = $1
			`, p.UserID, xpAwarded, newDialogueStreak, now, isWinner, isLoser); err != nil {
				return err
			}

			if unlockIntervalBang {
				if inserted, err := awardBadgeTx(ctx, tx, p.UserID, BadgeIntervalBang); err != nil {
					return err
				} else if inserted {
					badgesEarned = append(badgesEarned, BadgeIntervalBang)
				}
			}
			if unlockDialogue {
				if inserted, err := awardBadgeTx(ctx, tx, p.UserID, BadgeDialogueKing); err != nil {
					return err
				} else if inserted {
					badgesEarned = append(badgesEarned, BadgeDialogueKing)
				}
			}
		}

		if _, err := tx.Exec(ctx, `
			UPDATE battle_players SET
				xp_awarded = $3,
				points_counted = $4,
				cap_reason = $5,
				badges_earned = $6
			WHERE battle_id::text = $1 AND user_id::text = $2
		`, st.Battle.ID, p.UserID, xpAwarded, pointsCounted, capReason, badgesEarned); err != nil {
			return err
		}
	}
	return nil
}

func awardBadgeTx(ctx context.Context, tx pgx.Tx, userID, badgeCode string) (bool, error) {
	tag, err := tx.Exec(ctx, `
		INSERT INTO user_badges (user_id, badge_code)
		VALUES ($1::uuid, $2)
		ON CONFLICT (user_id, badge_code) DO NOTHING
	`, userID, badgeCode)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}