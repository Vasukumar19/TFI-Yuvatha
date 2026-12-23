package users

import (
	"context"
	"errors"
	"time"
)

const HeroChangeCooldown = 7 * 24 * time.Hour

var (
	ErrNotFound           = errors.New("user not found")
	ErrHeroCooldown       = errors.New("you can change hero once every 7 days")
	ErrInvalidHero        = errors.New("selected hero does not exist")
	ErrInvalidAvatar      = errors.New("invalid avatar key")
	ErrHandleTaken        = errors.New("handle is already taken")
	AllowedAvatarKeySlice = []string{
		"popcorn_watcher", "whistling_fan", "shocked_uncle",
		"crying_fan", "slow_clap_aunty", "sleeping_rival",
	}
)

type HeroSummary struct {
	ID           string  `json:"id"`
	Slug         string  `json:"slug"`
	Name         string  `json:"name"`
	Monogram     string  `json:"monogram"`
	Epithet      string  `json:"epithet"`
	DisplayOrder int     `json:"displayOrder"`
	OathLine     *string `json:"oathLine"`
	OathMovie    *string `json:"oathMovie"`
}

type Stats struct {
	Battles     int `json:"battles"`
	Wins        int `json:"wins"`
	AccuracyPct int `json:"accuracyPct"`
	Points      int `json:"points"`
}

type Badge struct {
	Code     string     `json:"code"`
	Label    string     `json:"label"`
	Icon     string     `json:"icon"`
	Earned   bool       `json:"earned"`
	EarnedAt *time.Time `json:"earnedAt"`
}

type HistoryStub struct {
	BattleID      string `json:"battleId"`
	Opponent      string `json:"opponentHandle"`
	OpponentHero  string `json:"opponentHero"`
	MyScore       int    `json:"myScore"`
	OpponentScore int    `json:"opponentScore"`
	Outcome       string `json:"outcome"`
}

type Profile struct {
	ID                      string        `json:"id"`
	Handle                  string        `json:"handle"`
	AvatarKey               string        `json:"avatarKey"`
	AccountType             string        `json:"accountType"`
	Role                    string        `json:"role"`
	CountsForPublicRankings bool          `json:"countsForPublicRankings"`
	CanPublishPublic        bool          `json:"canPublishPublic"`
	SelectedHero            *HeroSummary  `json:"selectedHero"`
	HeroChangedAt           *time.Time    `json:"heroChangedAt"`
	HeroChangeAvailableAt   *time.Time    `json:"heroChangeAvailableAt"`
	CanChangeHero           bool          `json:"canChangeHero"`
	XP                      int           `json:"xp"`
	Level                   int           `json:"level"`
	LoyaltyTier             string        `json:"loyaltyTier"`
	DailyStreak             int           `json:"dailyStreak"`
	Stats                   Stats         `json:"stats"`
	Badges                  []Badge       `json:"badges"`
	RecentBattles           []HistoryStub `json:"recentBattles"`
}

type Repository interface {
	GetProfile(ctx context.Context, userID string, now time.Time) (*Profile, error)
	UpdateProfile(ctx context.Context, userID string, handle *string, avatarKey *string) error
	ChangeHero(ctx context.Context, userID, heroID string, now time.Time) (availableAt *time.Time, err error)
	DeleteAccount(ctx context.Context, userID string) error
}