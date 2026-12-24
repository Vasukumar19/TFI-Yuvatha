package realtime

import (
	"encoding/json"
	"time"

	"tfi-yuvatha/backend/internal/questions"
)

const (
	ErrUnauthenticated  = "UNAUTHENTICATED"
	ErrForbidden        = "FORBIDDEN"
	ErrRateLimited      = "RATE_LIMITED"
	ErrInvalidPayload   = "INVALID_PAYLOAD"
	ErrRoundClosed      = "ROUND_CLOSED"
	ErrAlreadyAnswered  = "ALREADY_ANSWERED"
	ErrGraceNotExpired  = "GRACE_NOT_EXPIRED"
	ErrNotYourTurn      = "NOT_YOUR_TURN"
	ErrInternal         = "INTERNAL_ERROR"
	ErrSessionReplaced  = "SESSION_REPLACED"
	ErrAlreadyQueued    = "ALREADY_QUEUED"
	ErrBattleNotFound   = "BATTLE_NOT_FOUND"
	ErrOpponentOnline   = "OPPONENT_CONNECTED"
	ErrRematchDeclined  = "REMATCH_DECLINED"
	ErrRematchDisallowed = "REMATCH_NOT_ALLOWED"
	ErrSafetyBlocked     = "SAFETY_BLOCKED"
	ErrWrongState        = "WRONG_STATE"
)

var validStickers = map[string]bool{
	"SHOCKED":   true,
	"WHISTLE":   true,
	"CRYING":    true,
	"SLOW_CLAP": true,
	"POPCORN":   true,
	"SLEEPING":  true,
}

func IsValidSticker(s string) bool {
	return validStickers[s]
}

type Envelope struct {
	Type    string          `json:"type"`
	EventID string          `json:"eventId,omitempty"`
	RoomID  string          `json:"roomId,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
	TS      string          `json:"ts"`
}

type PlayerCard struct {
	UserID      string `json:"userId,omitempty"`
	Handle      string `json:"handle"`
	HeroID      string `json:"heroId,omitempty"`
	HeroName    string `json:"heroName"`
	Monogram    string `json:"monogram"`
	Epithet     string `json:"epithet"`
	AvatarKey   string `json:"avatarKey"`
	AccountType string `json:"accountType"`
	Level       int    `json:"level"`
	IsBot       bool   `json:"isBot"`
}

type ScorePair struct {
	Me    int `json:"me"`
	Rival int `json:"rival"`
}

type RoundAward struct {
	Base       int  `json:"base"`
	SpeedBonus int  `json:"speedBonus"`
	Multiplier int  `json:"multiplier"`
	Total      int  `json:"total"`
	IsCorrect  bool `json:"isCorrect"`
	ResponseMs int  `json:"responseMs"`
}

type RoundStripItem struct {
	Round  int    `json:"round"`
	Points int    `json:"points"`
	Status string `json:"status"` // "correct" | "wrong" | "timeout"
}

type RematchView struct {
	MeAccepted    bool    `json:"meAccepted"`
	RivalAccepted bool    `json:"rivalAccepted"`
	Declined      bool    `json:"declined"`
	NewBattleID   *string `json:"newBattleId,omitempty"`
}

type SnapshotPayload struct {
	BattleID                  string                    `json:"battleId"`
	Mode                      string                    `json:"mode"`
	IsRanked                  bool                      `json:"isRanked"`
	IsBot                     bool                      `json:"isBot"`
	State                     string                    `json:"state"`
	Round                     int                       `json:"round"`
	TotalRounds               int                       `json:"totalRounds"`
	Multiplier                int                       `json:"multiplier"`
	Me                        PlayerCard                `json:"me"`
	Opponent                  PlayerCard                `json:"opponent"`
	Scores                    ScorePair                 `json:"scores"`
	Question                  *questions.QuestionPublic `json:"question,omitempty"`
	RoundStartedAt            *time.Time                `json:"roundStartedAt,omitempty"`
	RoundExpiresAt            *time.Time                `json:"roundExpiresAt,omitempty"`
	PhaseEndsAt               *time.Time                `json:"phaseEndsAt,omitempty"`
	MyChoice                  string                    `json:"myChoice,omitempty"`
	MyChoiceSubmitted         bool                      `json:"myChoiceSubmitted"`
	RivalAnswered             bool                      `json:"rivalAnswered"`
	OpponentDisconnectGraceEnd *time.Time               `json:"opponentDisconnectGraceEnd,omitempty"`
	LastReveal                *RoundRevealPayload       `json:"lastReveal,omitempty"`
	RoundStrip                []RoundStripItem          `json:"roundStrip"`
	Result                    *FinishedPayload          `json:"result,omitempty"`
	Rematch                   *RematchView              `json:"rematch,omitempty"`
	ServerNow                 time.Time                 `json:"serverNow"`
}

type RoundRevealPayload struct {
	Round         int    `json:"round"`
	CorrectOption string `json:"correctOption"`
	Choices       struct {
		Me    string `json:"me"`
		Rival string `json:"rival"`
	} `json:"choices"`
	SameChoice bool      `json:"sameChoice"`
	Scores     ScorePair `json:"scores"`
	RoundAward struct {
		Me    RoundAward `json:"me"`
		Rival RoundAward `json:"rival"`
	} `json:"roundAward"`
	Streak3   bool      `json:"streak3"`
	ServerNow time.Time `json:"serverNow"`
}

type FinishedPayload struct {
	Reason            string    `json:"reason"`
	WinnerHandle      *string   `json:"winnerHandle"`
	IsWinner          bool      `json:"isWinner"`
	IsDraw            bool      `json:"isDraw"`
	ForfeitedByHandle *string   `json:"forfeitedByHandle,omitempty"`
	IsRanked          bool      `json:"isRanked"`
	IsBot             bool      `json:"isBot"`
	Scores            ScorePair `json:"scores"`
	CorrectCount      ScorePair `json:"correctCount"`
	CorrectResponseMs ScorePair `json:"correctResponseMs"`
	RoundStrip        []RoundStripItem `json:"roundStrip"`
	ServerNow         time.Time `json:"serverNow"`
}

type QueueJoinPayload struct {
	Mode string `json:"mode"`
}

type AnswerPayload struct {
	Round  int    `json:"round"`
	Option string `json:"option"`
}

type ChatPayload struct {
	Text string `json:"text"`
}

type StickerPayload struct {
	StickerID string `json:"stickerId"`
}

type RematchActionPayload struct {
	Action string `json:"action"` // request | accept | decline
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}