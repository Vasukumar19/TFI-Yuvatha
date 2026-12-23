package battle

import (
	"context"
	"errors"
	"time"

	"tfi-yuvatha/backend/internal/questions"
)

const (
	StateWaiting     = "waiting"
	StateCountdown   = "countdown"
	StateRoundActive = "round_active"
	StateRoundReveal = "round_reveal"
	StateInterval    = "interval"
	StateClimaxIntro = "climax_intro"
	StateCompleted   = "completed"
	StateForfeited   = "forfeited"
	StateCancelled   = "cancelled"

	ReasonCompleted = "completed"
	ReasonTieTime   = "tie_time"
	ReasonDraw      = "draw"
	ReasonForfeit   = "forfeit"
	ReasonCancelled = "cancelled"

	TotalRounds        = 5
	RoundDuration      = 15 * time.Second
	RoundDurationMs    = int64(15000)
	ReconnectWindow    = 15 * time.Second
	DefaultCountdown   = 3 * time.Second
	DefaultReveal      = 2 * time.Second
	DefaultInterval    = 5 * time.Second
	DefaultClimaxIntro = 3 * time.Second
	MaxMatchScore      = 750
)

var (
	ErrBattleNotFound    = errors.New("battle not found")
	ErrNotPlayer         = errors.New("user is not a player in this battle")
	ErrSamePlayer        = errors.New("a player cannot battle themselves")
	ErrWrongState        = errors.New("battle is not in the required state")
	ErrWrongRound        = errors.New("round does not match active round")
	ErrRoundClosed       = errors.New("round is not accepting answers")
	ErrLateAnswer        = errors.New("answer received after round timer expired")
	ErrAlreadyAnswered   = errors.New("player already answered this round")
	ErrInvalidOption     = errors.New("option must be A, B, C, or D")
	ErrAlreadyFinished   = errors.New("battle is already finished")
	ErrOpponentConnected = errors.New("opponent is still connected")
	ErrGraceNotExpired   = errors.New("opponent reconnect window has not expired yet")
)

type Config struct {
	CountdownDuration   time.Duration
	RoundDuration       time.Duration
	RevealDuration      time.Duration
	IntervalDuration    time.Duration
	ClimaxIntroDuration time.Duration
	ReconnectWindow     time.Duration
}

func DefaultConfig() Config {
	return Config{
		CountdownDuration:   DefaultCountdown,
		RoundDuration:       RoundDuration,
		RevealDuration:      DefaultReveal,
		IntervalDuration:    DefaultInterval,
		ClimaxIntroDuration: DefaultClimaxIntro,
		ReconnectWindow:     ReconnectWindow,
	}
}

type PlayerSpec struct {
	UserID      string
	HeroID      string
	AccountType string // "guest" | "saved"
}

type CreateBattleInput struct {
	Mode     string // "quiz_1v1" | "private_1v1" | "rematch" | "practice" | "bot"
	IsRanked bool
	IsBot    bool
	PlayerA  PlayerSpec
	PlayerB  PlayerSpec
}

type Battle struct {
	ID                string
	Mode              string
	IsRanked          bool
	IsBot             bool
	State             string
	CurrentRound      int
	TotalRounds       int
	RoundStartedAt    *time.Time
	RoundExpiresAt    *time.Time
	PhaseEndsAt       *time.Time
	WinnerUserID      *string
	ForfeitedByUserID *string
	FinishReason      *string
	SettledAt         *time.Time
	CreatedAt         time.Time
	FinishedAt        *time.Time
	RematchBattleID   *string
}

type Player struct {
	BattleID            string
	UserID              string
	Side                string // "A" | "B"
	HeroID              string // snapshotted at battle start
	AccountTypeSnapshot string
	Score               int
	CorrectCount        int
	CorrectResponseMs   int
	CurrentStreak       int
	DisconnectedAt      *time.Time
	GraceExpiresAt      *time.Time
	RematchAccepted     bool
	RematchDeclined     bool
}

type Round struct {
	BattleID   string
	RoundNo    int
	Question   questions.Question // server-only (contains CorrectOption)
	Multiplier int                // 1 for R1-R4, 2 for R5
	StartedAt  *time.Time
	ExpiresAt  *time.Time
	RevealedAt *time.Time
}

type Answer struct {
	BattleID      string
	RoundNo       int
	UserID        string
	ChosenOption  string
	IsCorrect     bool
	ResponseMs    int
	TimeLeftMs    int
	BasePoints    int
	SpeedBonus    int
	PointsAwarded int
	ReceivedAt    time.Time
}

// AnswerAck is returned immediately after a valid submission while waiting for
// the rival. It structurally CANNOT expose IsCorrect, PointsAwarded, or CorrectOption.
type AnswerAck struct {
	BattleID   string    `json:"battleId"`
	Round      int       `json:"round"`
	Accepted   bool      `json:"accepted"`
	ReceivedAt time.Time `json:"receivedAt"`
}

// PlayerRoundReveal is safe ONLY after a round closes.
type PlayerRoundReveal struct {
	UserID        string `json:"userId"`
	ChosenOption  string `json:"chosenOption"` // "" if timed out
	IsCorrect     bool   `json:"isCorrect"`
	ResponseMs    int    `json:"responseMs"`
	TimeLeftMs    int    `json:"timeLeftMs"`
	BasePoints    int    `json:"basePoints"`
	SpeedBonus    int    `json:"speedBonus"`
	Multiplier    int    `json:"multiplier"`
	PointsAwarded int    `json:"pointsAwarded"`
	NewTotalScore int    `json:"newTotalScore"`
	Streak        int    `json:"streak"`
	Streak3       bool   `json:"streak3"` // dialogue trigger only, ZERO bonus points
}

type RoundReveal struct {
	BattleID      string              `json:"battleId"`
	Round         int                 `json:"round"`
	CorrectOption string              `json:"correctOption"`
	SameChoice    bool                `json:"sameChoice"`
	Players       []PlayerRoundReveal `json:"players"`
	RevealedAt    time.Time           `json:"revealedAt"`
}

type PlayerResult struct {
	UserID            string `json:"userId"`
	Side              string `json:"side"`
	HeroID            string `json:"heroId"`
	Score             int    `json:"score"`
	CorrectCount      int    `json:"correctCount"`
	CorrectResponseMs int    `json:"correctResponseMs"`
}

type Result struct {
	BattleID          string         `json:"battleId"`
	State             string         `json:"state"`
	WinnerUserID      *string        `json:"winnerUserId"`
	ForfeitedByUserID *string        `json:"forfeitedByUserId"`
	FinishReason      string         `json:"finishReason"`
	Players           []PlayerResult `json:"players"`
	FinishedAt        time.Time      `json:"finishedAt"`
	SettledAt         time.Time      `json:"settledAt"`
}

// Snapshot is safe to send to a player at any moment.
// ActiveQuestion uses questions.QuestionPublic (never includes CorrectOption).
// LastReveal is populated ONLY for already-revealed rounds.
type Snapshot struct {
	BattleID                  string                    `json:"battleId"`
	State                     string                    `json:"state"`
	Round                     int                       `json:"round"`
	TotalRounds               int                       `json:"totalRounds"`
	Multiplier                int                       `json:"multiplier"`
	ActiveQuestion            *questions.QuestionPublic `json:"activeQuestion,omitempty"`
	RoundStartedAt            *time.Time                `json:"roundStartedAt,omitempty"`
	RoundExpiresAt            *time.Time                `json:"roundExpiresAt,omitempty"`
	PhaseEndsAt               *time.Time                `json:"phaseEndsAt,omitempty"`
	MyChoiceSubmitted         bool                      `json:"myChoiceSubmitted"`
	RivalAnswered             bool                      `json:"rivalAnswered"`
	OpponentDisconnectExpires *time.Time                `json:"opponentDisconnectExpires,omitempty"`
	Players                   []PlayerResult            `json:"players"`
	LastReveal                *RoundReveal              `json:"lastReveal,omitempty"`
	Result                    *Result                   `json:"result,omitempty"`
	ServerNow                 time.Time                 `json:"serverNow"`
}

// BattleState is the full mutable server-only record loaded inside a transaction.
type BattleState struct {
	Battle  Battle
	Players [2]Player
	Rounds  []Round
	Answers map[int]map[string]Answer // roundNo -> userID -> Answer
}

// TxHandle provides atomic read-modify-write access inside a single transaction.
type TxHandle interface {
	SaveBattle(ctx context.Context, b Battle) error
	SavePlayers(ctx context.Context, players [2]Player) error
	SaveRound(ctx context.Context, r Round) error
	InsertAnswer(ctx context.Context, a Answer) error
	// SettleBattle runs inside the SAME transaction as marking the battle settled.
	SettleBattle(ctx context.Context, result Result, st BattleState) error
}

// Store persists battle state durably (PgStore in prod, MemStore in unit tests).
type Store interface {
	CreateBattle(ctx context.Context, st BattleState, seenAt time.Time) error
	WithLockedBattle(ctx context.Context, battleID string, fn func(st *BattleState, tx TxHandle) error) error
	LoadBattle(ctx context.Context, battleID string) (*BattleState, error)
	ListActiveBattleIDs(ctx context.Context) ([]string, error)
}

// SettlementHook is called at most once when a battle transitions into a terminal state.
// Phase 4 plugs scoring.Service into this hook to write score_ledger rows.
type SettlementHook func(ctx context.Context, result Result, st BattleState) error

func IsTerminalState(state string) bool {
	return state == StateCompleted || state == "finished" || state == StateForfeited || state == StateCancelled
}

func (st *BattleState) PlayerIndex(userID string) int {
	for i := range st.Players {
		if st.Players[i].UserID == userID {
			return i
		}
	}
	return -1
}

func (st *BattleState) RoundByNo(roundNo int) *Round {
	for i := range st.Rounds {
		if st.Rounds[i].RoundNo == roundNo {
			return &st.Rounds[i]
		}
	}
	return nil
}