package scoring

import (
	"fmt"
	"sort"
	"time"

	"tfi-yuvatha/backend/internal/battle"
)

const (
	MaxDailyRankedBattles    = 10
	MaxDailyMatchesPerRival  = 3
	DialogueKingTargetStreak = 10
	FDFSTargetStreak         = 7

	BadgeIntervalBang = "interval_bang"
	BadgeDialogueKing = "dialogue_king"
	BadgeFDFS         = "first_day_first_show"

	CapBot      = "bot"
	CapUnranked = "unranked"
	CapGuest    = "guest"
	CapDaily    = "daily_cap"
	CapOpponent = "opponent_cap"
)

func IdempotencyKey(battleID, userID string) string {
	return fmt.Sprintf("battle:%s:user:%s", battleID, userID)
}

// ComputeXP follows GAME_RULES.md: 20 per finished ranked battle + 10 win + 2 per correct answer.
func ComputeXP(isWinner bool, correctCount int) int {
	xp := 20 + (2 * correctCount)
	if isWinner {
		xp += 10
	}
	return xp
}

// EvaluateRound3Score returns a player's cumulative score after rounds 1..3.
func EvaluateRound3Score(st battle.BattleState, userID string) int {
	total := 0
	for r := 1; r <= 3; r++ {
		if am := st.Answers[r]; am != nil {
			if ans, ok := am[userID]; ok && ans.IsCorrect {
				total += ans.PointsAwarded
			}
		}
	}
	return total
}

// CountAnswered returns how many rounds (1..5) the user submitted an answer for.
func CountAnswered(st battle.BattleState, userID string) int {
	n := 0
	for _, am := range st.Answers {
		if _, ok := am[userID]; ok {
			n++
		}
	}
	return n
}

// EvaluateDialogueStreak advances the user's consecutive DIALOGUES-category correct streak
// across rounds 1..5 in order. Unlocks Dialogue King on reaching 10.
func EvaluateDialogueStreak(startStreak int, st battle.BattleState, userID string) (endStreak int, unlocked bool) {
	rounds := make([]battle.Round, len(st.Rounds))
	copy(rounds, st.Rounds)
	sort.Slice(rounds, func(i, j int) bool { return rounds[i].RoundNo < rounds[j].RoundNo })

	streak := startStreak
	for _, r := range rounds {
		if r.Question.Category != "DIALOGUES" {
			continue
		}
		am := st.Answers[r.RoundNo]
		if am == nil {
			streak = 0
			continue
		}
		ans, ok := am[userID]
		if ok && ans.IsCorrect {
			streak++
			if streak >= DialogueKingTargetStreak {
				unlocked = true
			}
		} else {
			streak = 0
		}
	}
	return streak, unlocked
}

// ComputeDailyStreak updates the First Day First Show streak strictly by 06:00 IST date.
func ComputeDailyStreak(prevDate *string, prevStreak int, todayDate string) (newStreak int, alreadyCounted bool) {
	if prevDate != nil && *prevDate == todayDate {
		return prevStreak, true
	}
	if prevDate == nil || *prevDate == "" {
		return 1, false
	}
	prevParsed, err1 := time.Parse("2006-01-02", *prevDate)
	todayParsed, err2 := time.Parse("2006-01-02", todayDate)
	if err1 != nil || err2 != nil {
		return 1, false
	}
	if prevParsed.AddDate(0, 0, 1).Equal(todayParsed) {
		return prevStreak + 1, false
	}
	return 1, false
}