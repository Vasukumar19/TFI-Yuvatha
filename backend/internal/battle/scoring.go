package battle

import (
	"time"

	"tfi-yuvatha/backend/internal/questions"
)

type GradeResult struct {
	IsCorrect     bool
	ResponseMs    int
	TimeLeftMs    int
	BasePoints    int
	SpeedBonus    int
	PointsAwarded int
}

// GradeAnswer computes authoritative round scoring strictly on the server:
//   - Wrong or timeout = 0
//   - Correct = (100 + floor(25 * time_left_ms / 10000)) * multiplier
//   - Round 5 has multiplier = 2 (max 250; max match score = 750)
func GradeAnswer(chosen, correct string, startedAt, expiresAt, receivedAt time.Time, multiplier int) (GradeResult, error) {
	if !questions.IsValidOption(chosen) {
		return GradeResult{}, ErrInvalidOption
	}
	if receivedAt.After(expiresAt) {
		return GradeResult{}, ErrLateAnswer
	}

	windowMs := expiresAt.Sub(startedAt).Milliseconds()
	if windowMs <= 0 {
		windowMs = RoundDurationMs
	}
	respMs := receivedAt.Sub(startedAt).Milliseconds()
	if respMs < 0 {
		respMs = 0
	}
	if respMs > windowMs {
		respMs = windowMs
	}
	timeLeftMs := expiresAt.Sub(receivedAt).Milliseconds()
	if timeLeftMs < 0 {
		timeLeftMs = 0
	}
	if timeLeftMs > windowMs {
		timeLeftMs = windowMs
	}

	if chosen != correct {
		return GradeResult{
			IsCorrect:     false,
			ResponseMs:    int(respMs),
			TimeLeftMs:    int(timeLeftMs),
			BasePoints:    0,
			SpeedBonus:    0,
			PointsAwarded: 0,
		}, nil
	}

	base := 100
	speedBonus := int((25 * timeLeftMs) / RoundDurationMs)
	if speedBonus < 0 {
		speedBonus = 0
	}
	if speedBonus > 25 {
		speedBonus = 25
	}
	if multiplier != 2 {
		multiplier = 1
	}

	return GradeResult{
		IsCorrect:     true,
		ResponseMs:    int(respMs),
		TimeLeftMs:    int(timeLeftMs),
		BasePoints:    base,
		SpeedBonus:    speedBonus,
		PointsAwarded: (base + speedBonus) * multiplier,
	}, nil
}

// DetermineWinner applies score first, then lower total correct response time, then draw.
func DetermineWinner(a, b Player) (winnerID *string, reason string) {
	if a.Score > b.Score {
		id := a.UserID
		return &id, ReasonCompleted
	}
	if b.Score > a.Score {
		id := b.UserID
		return &id, ReasonCompleted
	}
	// Equal score -> lower total response time on correct answers wins.
	if a.CorrectResponseMs < b.CorrectResponseMs {
		id := a.UserID
		return &id, ReasonTieTime
	}
	if b.CorrectResponseMs < a.CorrectResponseMs {
		id := b.UserID
		return &id, ReasonTieTime
	}
	return nil, ReasonDraw
}