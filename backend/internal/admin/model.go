package admin

import (
	"errors"
	"slices"
	"time"
)

var (
	AllowedTalentRoles = []string{"HERO", "HEROINE", "VILLAIN", "DIRECTOR", "MUSIC", "COMEDIAN", "SUPPORTING"}
)

var (
	ErrAdminOnly       = errors.New("admin role required")
	ErrNotFound        = errors.New("not found")
	ErrValidation      = errors.New("validation failed")
	ErrConflict        = errors.New("duplicate or conflicting record")
	ErrConfirmRequired = errors.New("explicit confirmation required to overwrite existing records")
	ErrSafetyBlocked   = errors.New("content blocked by safety filter")
	ErrSelfSuspend     = errors.New("cannot suspend your own admin account")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }
func (e *ValidationError) Unwrap() error { return ErrValidation }

func has(list []string, v string) bool { return slices.Contains(list, v) }

type TalentItem struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Role          string    `json:"role"`
	CoinCost      int       `json:"coinCost"`
	Tier          int       `json:"tier"`
	Active        bool      `json:"active"`
	EditedByAdmin bool      `json:"editedByAdmin"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type MovieBuzzItem struct {
	ID                 string     `json:"id"`
	Title              string     `json:"title"`
	ReleaseLabel       string     `json:"releaseLabel"`
	LeadTag            *string    `json:"leadTag"`
	Pitch              *string    `json:"pitch"`
	SubmittedBy        string     `json:"submittedBy"`
	Status             string     `json:"status"`
	InterestedCount    int        `json:"interestedCount"`
	NotInterestedCount int        `json:"notInterestedCount"`
	NetScore           int        `json:"netScore"`
	MyVote             string     `json:"myVote"`
	CreatedAt          time.Time  `json:"createdAt"`
	ApprovedAt         *time.Time `json:"approvedAt"`
}

type FeedbackItem struct {
	ID          string    `json:"id"`
	UserHandle  string    `json:"userHandle"`
	AccountType string    `json:"accountType"`
	Category    string    `json:"category"`
	Message     string    `json:"message"`
	PagePath    *string   `json:"pagePath"`
	Status      string    `json:"status"`
	AdminNote   *string   `json:"adminNote"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type HeroAdminItem struct {
	ID           string  `json:"id"`
	Slug         string  `json:"slug"`
	Name         string  `json:"name"`
	Monogram     string  `json:"monogram"`
	Epithet      string  `json:"epithet"`
	DisplayOrder int     `json:"displayOrder"`
	AccentColor  string  `json:"accentColor"`
	OathLine     *string `json:"oathLine"`
	OathMovie    *string `json:"oathMovie"`
	ChantLine    *string `json:"chantLine"`
	ChantMovie   *string `json:"chantMovie"`
	Active       bool    `json:"active"`
}

type QuestionCategoryItem struct {
	Code         string `json:"code"`
	Label        string `json:"label"`
	DisplayOrder int    `json:"displayOrder"`
	Active       bool   `json:"active"`
}

type QuestionAdminItem struct {
	ID                 string    `json:"id"`
	ExternalID         *string   `json:"externalId"`
	Prompt             string    `json:"prompt"`
	OptionA            string    `json:"optionA"`
	OptionB            string    `json:"optionB"`
	OptionC            string    `json:"optionC"`
	OptionD            string    `json:"optionD"`
	CorrectOption      string    `json:"correctOption"`
	Film               string    `json:"film"`
	Category           string    `json:"category"`
	Subcategory        *string   `json:"subcategory"`
	QuizFormat         *string   `json:"quizFormat"`
	Difficulty         int       `json:"difficulty"`
	DifficultyLabel    *string   `json:"difficultyLabel"`
	Explanation        *string   `json:"explanation"`
	SourceLink         string    `json:"sourceLink"`
	SourceType         *string   `json:"sourceType"`
	VerificationStatus *string   `json:"verificationStatus"`
	IsTest             bool      `json:"isTest"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"createdAt"`
}

type StudioCommentAdmin struct {
	ID        string    `json:"id"`
	ChipKey   string    `json:"chipKey"`
	Handle    string    `json:"handle"`
	Hidden    bool      `json:"hidden"`
	CreatedAt time.Time `json:"createdAt"`
}

type StudioCreationAdmin struct {
	ID            string               `json:"id"`
	Type          string               `json:"type"`
	Title         string               `json:"title"`
	Visibility    string               `json:"visibility"`
	Status        string               `json:"status"`
	CreatorHandle string               `json:"creatorHandle"`
	VoteCount     int                  `json:"voteCount"`
	ReportCount   int                  `json:"reportCount"`
	Detail        map[string]any       `json:"detail"`
	Comments      []StudioCommentAdmin `json:"comments"`
	CreatedAt     time.Time            `json:"createdAt"`
}

type UserAdminItem struct {
	ID           string    `json:"id"`
	Handle       string    `json:"handle"`
	AccountType  string    `json:"accountType"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	XP           int       `json:"xp"`
	BattlePoints int       `json:"battlePoints"`
	StudioPoints int       `json:"studioPoints"`
	HeroName     string    `json:"heroName"`
	CreatedAt    time.Time `json:"createdAt"`
}

type DialogueAdminItem struct {
	Key         string    `json:"key"`
	Text        string    `json:"text"`
	Movie       *string   `json:"movie"`
	Description string    `json:"description"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type AuditLogItem struct {
	ID          string    `json:"id"`
	AdminHandle string    `json:"adminHandle"`
	Action      string    `json:"action"`
	EntityType  string    `json:"entityType"`
	EntityID    string    `json:"entityId"`
	OldValue    any       `json:"oldValue"`
	NewValue    any       `json:"newValue"`
	Reason      *string   `json:"reason"`
	CreatedAt   time.Time `json:"createdAt"`
}

type ImportError struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type ImportReport struct {
	Added   int           `json:"added"`
	Updated int           `json:"updated"`
	Skipped int           `json:"skipped"`
	Errors  []ImportError `json:"errors"`
}