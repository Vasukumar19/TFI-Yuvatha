package questions

import (
	"context"
	"errors"
	"slices"
	"time"
)

var (
	AllowedCategories     = []string{"SONGS", "DIALOGUES", "DIRECTORS", "BOX_OFFICE"}
	AllowedOptions        = []string{"A", "B", "C", "D"}
	ErrNotEnoughQuestions = errors.New("not enough active questions in database")
	ErrInvalidCSV         = errors.New("invalid questions CSV")
)

const NoRepeatWindow = 30 * 24 * time.Hour

// Question is the server-only question representation.
// NEVER serialize this struct directly to a player before a round closes.
type Question struct {
	ID            string
	Prompt        string
	OptionA       string
	OptionB       string
	OptionC       string
	OptionD       string
	CorrectOption string
	Film          string
	Category      string
	Difficulty    int
	SourceLink    string
	IsTest        bool
}

// PublicOption is a player-safe option item (no correctness field).
type PublicOption struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// QuestionPublic is strictly safe to send while a round is active.
// It structurally cannot leak CorrectOption.
type QuestionPublic struct {
	ID       string         `json:"id"`
	Category string         `json:"category"`
	Prompt   string         `json:"prompt"`
	Options  []PublicOption `json:"options"`
	IsTest   bool           `json:"isTest"`
}

func (q Question) Public() QuestionPublic {
	return QuestionPublic{
		ID:       q.ID,
		Category: q.Category,
		Prompt:   q.Prompt,
		Options: []PublicOption{
			{Key: "A", Text: q.OptionA},
			{Key: "B", Text: q.OptionB},
			{Key: "C", Text: q.OptionC},
			{Key: "D", Text: q.OptionD},
		},
		IsTest: q.IsTest,
	}
}

func IsValidOption(opt string) bool {
	return slices.Contains(AllowedOptions, opt)
}

func IsValidCategory(cat string) bool {
	return slices.Contains(AllowedCategories, cat)
}

type Repository interface {
	UpsertQuestions(ctx context.Context, items []Question) (insertedOrUpdated int, err error)
	SelectForBattle(ctx context.Context, playerAID, playerBID string, count int, now time.Time) ([]Question, error)
}