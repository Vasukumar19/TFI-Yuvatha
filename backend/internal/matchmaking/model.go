package matchmaking

import (
	"errors"
	"time"
)

const (
	ModeQuiz1v1    = "quiz_1v1"
	ModeDraft1v1   = "draft_1v1"
	QueueTimeout   = 30 * time.Second
	LongWaitAfter  = 10 * time.Second
	InviteTTL      = 10 * time.Minute
	InviteCodeLen  = 8
	InviteAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // 32 unambiguous chars (no 0/O/1/I)
)

var (
	ErrAlreadyQueued   = errors.New("already in matchmaking queue")
	ErrNotQueued       = errors.New("not currently in matchmaking queue")
	ErrInvalidMode     = errors.New("unsupported matchmaking mode")
	ErrInvalidCode     = errors.New("invite code must be 8 characters")
	ErrInviteNotFound  = errors.New("invite not found")
	ErrInviteExpired   = errors.New("invite has expired")
	ErrInviteUsed      = errors.New("invite has already been used")
	ErrInviteCancelled = errors.New("invite has been cancelled")
	ErrSelfInvite      = errors.New("cannot accept your own invite")
	ErrNotInviteHost   = errors.New("only the invite host can cancel it")
)

type QueueEntry struct {
	UserID     string
	HeroID     string
	Mode       string
	TicketCode string
	JoinedAt   time.Time
}

type Ticket struct {
	TicketCode string    `json:"ticketCode"`
	Mode       string    `json:"mode"`
	UserID     string    `json:"userId"`
	HeroID     string    `json:"heroId"`
	JoinedAt   time.Time `json:"joinedAt"`
	TimeoutSec int       `json:"timeoutSec"`
}

type MatchPair struct {
	Mode      string
	PlayerA   QueueEntry
	PlayerB   QueueEntry
	SameHero  bool
	MatchedAt time.Time
}

type Invite struct {
	ID             string     `json:"id"`
	Code           string     `json:"code"`
	Mode           string     `json:"mode"`
	HostUserID     string     `json:"hostUserId"`
	HostHeroID     string     `json:"hostHeroId"`
	TargetUserID   *string    `json:"targetUserId,omitempty"`
	SourceBattleID *string    `json:"sourceBattleId,omitempty"`
	Status         string     `json:"status"` // pending | accepted | cancelled | expired
	BattleID       *string    `json:"battleId,omitempty"`
	ExpiresAt      time.Time  `json:"expiresAt"`
	CreatedAt      time.Time  `json:"createdAt"`
}

func IsValidMode(mode string) bool {
	return mode == ModeQuiz1v1 || mode == ModeDraft1v1
}