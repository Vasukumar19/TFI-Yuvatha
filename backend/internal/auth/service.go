package auth

import (
	"context"
	"regexp"
	"strings"
	"time"

	"tfi-yuvatha/backend/internal/moderation"
)

var handleRegex = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)

// Service orchestrates guest creation, Google linking/login, and session checks.
type Service struct {
	repo                  Repository
	filter                *moderation.Filter
	limiter               RateLimiter
	google                GoogleVerifier
	guestRateLimitPerHour int
	now                   func() time.Time
}

func NewService(
	repo Repository,
	filter *moderation.Filter,
	limiter RateLimiter,
	google GoogleVerifier,
	guestRateLimitPerHour int,
) *Service {
	if guestRateLimitPerHour <= 0 {
		guestRateLimitPerHour = 20
	}
	return &Service{
		repo:                  repo,
		filter:                filter,
		limiter:               limiter,
		google:                google,
		guestRateLimitPerHour: guestRateLimitPerHour,
		now:                   func() time.Time { return time.Now().UTC() },
	}
}

func ValidateHandle(handle string, filter *moderation.Filter) (string, error) {
	trimmed := strings.TrimSpace(handle)
	if !handleRegex.MatchString(trimmed) {
		return "", ErrInvalidHandle
	}
	if moderation.IsReservedHandle(trimmed) {
		return "", ErrHandleBlocked
	}
	if filter != nil {
		if res := filter.Check(trimmed); !res.Allowed {
			return "", ErrHandleBlocked
		}
	}
	return trimmed, nil
}

func (s *Service) CreateGuest(ctx context.Context, handle, heroID, clientIP, userAgent string) (*User, string, error) {
	if s.limiter != nil {
		allowed, err := s.limiter.Allow(ctx, "rl:guest:"+clientIP, s.guestRateLimitPerHour, time.Hour)
		if err != nil {
			return nil, "", err
		}
		if !allowed {
			return nil, "", ErrRateLimited
		}
	}

	cleanHandle, err := ValidateHandle(handle, s.filter)
	if err != nil {
		return nil, "", err
	}

	heroID = strings.TrimSpace(heroID)
	if heroID == "" {
		return nil, "", ErrInvalidHero
	}
	exists, err := s.repo.HeroExists(ctx, heroID)
	if err != nil {
		return nil, "", err
	}
	if !exists {
		return nil, "", ErrInvalidHero
	}

	rawToken, hash, err := GenerateSessionToken()
	if err != nil {
		return nil, "", err
	}
	now := s.now()
	user, err := s.repo.CreateGuestUserAndSession(ctx, cleanHandle, heroID, hash, userAgent, now.Add(SessionTTL), now)
	if err != nil {
		return nil, "", err
	}
	return user, rawToken, nil
}

func (s *Service) Authenticate(ctx context.Context, rawToken string) (*User, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, ErrUnauthorized
	}
	u, _, err := s.repo.GetUserBySessionHash(ctx, HashSessionToken(rawToken), s.now())
	if err != nil {
		return nil, err
	}
	if u.Status != StatusActive {
		return nil, ErrUserSuspended
	}
	return u, nil
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}
	return s.repo.RevokeSession(ctx, HashSessionToken(rawToken), s.now())
}

func (s *Service) LinkGoogle(ctx context.Context, userID, idToken string) (*User, error) {
	if s.google == nil {
		return nil, ErrGoogleNotConfigured
	}
	ident, err := s.google.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, err
	}
	return s.repo.LinkGoogleAccount(ctx, userID, *ident)
}

func (s *Service) RegisterGoogle(ctx context.Context, idToken, handle, heroID, clientIP, userAgent string) (*User, string, error) {
	if s.google == nil {
		return nil, "", ErrGoogleNotConfigured
	}
	if s.limiter != nil {
		allowed, err := s.limiter.Allow(ctx, "rl:gregister:"+clientIP, s.guestRateLimitPerHour, time.Hour)
		if err != nil {
			return nil, "", err
		}
		if !allowed {
			return nil, "", ErrRateLimited
		}
	}
	ident, err := s.google.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, "", err
	}
	cleanHandle, err := ValidateHandle(handle, s.filter)
	if err != nil {
		return nil, "", err
	}
	heroID = strings.TrimSpace(heroID)
	if heroID == "" {
		return nil, "", ErrInvalidHero
	}
	exists, err := s.repo.HeroExists(ctx, heroID)
	if err != nil {
		return nil, "", err
	}
	if !exists {
		return nil, "", ErrInvalidHero
	}
	rawToken, hash, err := GenerateSessionToken()
	if err != nil {
		return nil, "", err
	}
	now := s.now()
	user, err := s.repo.CreateSavedUserAndSession(ctx, cleanHandle, heroID, *ident, hash, userAgent, now.Add(SessionTTL), now)
	if err != nil {
		return nil, "", err
	}
	return user, rawToken, nil
}

func (s *Service) LoginGoogle(ctx context.Context, idToken, userAgent string) (*User, string, error) {
	if s.google == nil {
		return nil, "", ErrGoogleNotConfigured
	}
	ident, err := s.google.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, "", err
	}
	rawToken, hash, err := GenerateSessionToken()
	if err != nil {
		return nil, "", err
	}
	now := s.now()
	user, err := s.repo.CreateSessionForGoogleSub(ctx, ident.Subject, hash, userAgent, now.Add(SessionTTL), now)
	if err != nil {
		return nil, "", err
	}
	return user, rawToken, nil
}