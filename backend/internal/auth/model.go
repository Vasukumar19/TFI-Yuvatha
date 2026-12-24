package auth

import (
	"context"
	"errors"
	"time"
)

const (
	AccountTypeGuest  = "guest"
	AccountTypeSaved  = "saved"
	RoleUser          = "user"
	StatusActive      = "active"
	StatusSuspended   = "suspended"
	SessionCookieName = "tfi_session"
	SessionTTL        = 30 * 24 * time.Hour
)

var (
	ErrInvalidHandle       = errors.New("handle must be 3-20 characters using letters, numbers, or underscore")
	ErrHandleBlocked       = errors.New("handle contains blocked content")
	ErrHandleTaken         = errors.New("handle is already taken")
	ErrInvalidHero         = errors.New("selected hero does not exist")
	ErrRateLimited         = errors.New("too many requests")
	ErrUnauthorized        = errors.New("authentication required")
	ErrUserSuspended       = errors.New("account is suspended")
	ErrGoogleNotConfigured = errors.New("google sign-in is not configured")
	ErrGoogleTokenInvalid  = errors.New("invalid google token")
	ErrGoogleAlreadyLinked = errors.New("google account is already linked to another user")
	ErrAlreadySaved        = errors.New("account is already linked to google")
	ErrAccountNotFound     = errors.New("no saved account found for this google login")
)

type User struct {
	ID             string     `json:"id"`
	Handle         string     `json:"handle"`
	AvatarKey      string     `json:"avatarKey"`
	SelectedHeroID string     `json:"selectedHeroId"`
	HeroChangedAt  *time.Time `json:"heroChangedAt"`
	AccountType    string     `json:"accountType"`
	Role           string     `json:"role"`
	Status         string     `json:"status"`
	XP             int        `json:"xp"`
	DailyStreak    int        `json:"dailyStreak"`
	LossStreak     int        `json:"lossStreak"`
	CreatedAt      time.Time  `json:"createdAt"`
}

type GoogleIdentity struct {
	Subject string
	Email   string
}

type Repository interface {
	HeroExists(ctx context.Context, heroID string) (bool, error)
	CreateGuestUserAndSession(ctx context.Context, handle, heroID string, tokenHash []byte, userAgent string, expiresAt time.Time, now time.Time) (*User, error)
	CreateSavedUserAndSession(ctx context.Context, handle, heroID string, ident GoogleIdentity, tokenHash []byte, userAgent string, expiresAt time.Time, now time.Time) (*User, error)
	GetUserBySessionHash(ctx context.Context, tokenHash []byte, now time.Time) (*User, string, error)
	RevokeSession(ctx context.Context, tokenHash []byte, now time.Time) error
	LinkGoogleAccount(ctx context.Context, userID string, ident GoogleIdentity) (*User, error)
	CreateSessionForGoogleSub(ctx context.Context, subject string, tokenHash []byte, userAgent string, expiresAt, now time.Time) (*User, error)
}

type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

type GoogleVerifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (*GoogleIdentity, error)
}