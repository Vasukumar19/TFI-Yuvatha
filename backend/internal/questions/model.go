package questions

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	AllowedOptions        = []string{"A", "B", "C", "D"}
	categoryCodeRe        = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,40}$`)
	ErrNotEnoughQuestions = errors.New("not enough active questions in database")
	ErrInvalidCSV         = errors.New("invalid questions CSV")
)

const NoRepeatWindow = 30 * 24 * time.Hour

// Question is the server-only question representation.
// NEVER serialize this struct directly to a player before a round closes.
type Question struct {
	ID                 string
	ExternalID         string
	Prompt             string
	OptionA            string
	OptionB            string
	OptionC            string
	OptionD            string
	CorrectOption      string
	Film               string
	Category           string
	Subcategory        string
	QuizFormat         string
	Difficulty         int
	DifficultyLabel    string
	Explanation        string
	SourceLink         string
	SourceType         string
	VerificationStatus string
	CopyrightNote      string
	IsTest             bool
	Status             string
}

// PublicOption is a player-safe option item (no correctness field).
type PublicOption struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// QuestionPublic is strictly safe to send while a round is active.
// It structurally cannot leak CorrectOption or Explanation.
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

// IsValidCategory validates a dynamic category code stored in question_categories.
func IsValidCategory(cat string) bool {
	return categoryCodeRe.MatchString(strings.ToUpper(strings.TrimSpace(cat)))
}

// FormatCategoryLabel derives a readable display label from an uppercase category code.
func FormatCategoryLabel(code string) string {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(code)), "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

type Repository interface {
	UpsertQuestions(ctx context.Context, items []Question) (insertedOrUpdated int, err error)
	SelectForBattle(ctx context.Context, playerAID, playerBID string, count int, now time.Time) ([]Question, error)
}