package rankings

import (
	"errors"
	"time"
)

const KnowledgeMinAnswers = 200

var (
	ErrNotFound         = errors.New("not found")
	ErrForbidden        = errors.New("you are not allowed to view this resource")
	ErrBattleNotSettled = errors.New("battle has not finished yet")
	ErrInvalidTab       = errors.New("invalid rankings tab")
	ErrDailyCompleted   = errors.New("daily round already completed for today")
	ErrInvalidOption    = errors.New("option must be A, B, C, or D")
	ErrBadQuestionIndex = errors.New("question index does not match current step")
)

type HomeResponse struct {
	OnlineCount   int               `json:"onlineCount"`
	FanbaseWar    FanbaseWarSummary `json:"fanbaseWar"`
	Top3Heroes    []HeroRankItem    `json:"top3Heroes"`
	RecentBattles []RecentBattle    `json:"recentBattles"`
	TopFans       []PlayerRankItem  `json:"topFans"`
	Daily         DailyStatus       `json:"daily"`
	ServerNow     time.Time         `json:"serverNow"`
}

type FanbaseWarSummary struct {
	WeekStart      string        `json:"weekStart"`
	IsEmpty        bool          `json:"isEmpty"`
	IsPersonalized bool          `json:"isPersonalized"`
	RivalSource    string        `json:"rivalSource,omitempty"`
	TotalPoints    int           `json:"totalPoints"`
	HeroA          *HeroRankItem `json:"heroA"`
	HeroB          *HeroRankItem `json:"heroB"`
}

type HeroRankItem struct {
	Rank            int     `json:"rank"`
	HeroID          string  `json:"heroId"`
	Slug            string  `json:"slug"`
	Name            string  `json:"name"`
	Monogram        string  `json:"monogram"`
	Epithet         string  `json:"epithet"`
	DisplayOrder    int     `json:"displayOrder"`
	ChantLine       *string `json:"chantLine,omitempty"`
	ChantMovie      *string `json:"chantMovie,omitempty"`
	Points          int     `json:"points"`
	AnsweredCount   int     `json:"answeredCount"`
	CorrectCount    int     `json:"correctCount"`
	AccuracyPct     *int    `json:"accuracyPct"` // null when Knowledge gate (< 200 answers) not met
	Qualified       bool    `json:"qualified"`
	RequiredAnswers int     `json:"requiredAnswers"`
}

type PlayerRankItem struct {
	Rank         int    `json:"rank"`
	Handle       string `json:"handle"`
	AvatarKey    string `json:"avatarKey"`
	HeroName     string `json:"heroName"`
	HeroMonogram string `json:"heroMonogram"`
	Points       int    `json:"points"`
	XP           int    `json:"xp"`
	Level        int    `json:"level"`
}

type RecentBattle struct {
	BattleID   string    `json:"battleId"`
	Mode       string    `json:"mode"`
	IsRanked   bool      `json:"isRanked"`
	Reason     string    `json:"reason"`
	AHandle    string    `json:"aHandle"`
	AHeroMono  string    `json:"aHeroMonogram"`
	AScore     int       `json:"aScore"`
	BHandle    string    `json:"bHandle"`
	BHeroMono  string    `json:"bHeroMonogram"`
	BScore     int       `json:"bScore"`
	WinnerSide string    `json:"winnerSide"` // "A" | "B" | "DRAW"
	FinishedAt time.Time `json:"finishedAt"`
}

type RankingsResponse struct {
	Tab        string           `json:"tab"`
	PeriodKey  string           `json:"periodKey"`
	IsEmpty    bool             `json:"isEmpty"`
	ComingSoon bool             `json:"comingSoon,omitempty"`
	Heroes     []HeroRankItem   `json:"heroes,omitempty"`
	Players    []PlayerRankItem `json:"players,omitempty"`
	ServerNow  time.Time        `json:"serverNow"`
}

type HistoryStub struct {
	BattleID       string    `json:"battleId"`
	Mode           string    `json:"mode"`
	IsRanked       bool      `json:"isRanked"`
	IsBot          bool      `json:"isBot"`
	OpponentHandle string    `json:"opponentHandle"`
	OpponentHero   string    `json:"opponentHero"`
	MyHero         string    `json:"myHero"`
	MyScore        int       `json:"myScore"`
	OpponentScore  int       `json:"opponentScore"`
	Outcome        string    `json:"outcome"` // "WIN" | "LOSS" | "DRAW" | "FORFEIT_WIN" | "FORFEIT_LOSS"
	PointsCounted  bool      `json:"pointsCounted"`
	CapReason      *string   `json:"capReason"`
	XPAwarded      int       `json:"xpAwarded"`
	FinishedAt     time.Time `json:"finishedAt"`
}

type HistoryResponse struct {
	Items      []HistoryStub `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}

type ReviewOption struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type AnswerReviewItem struct {
	Round         int            `json:"round"`
	Category      string         `json:"category"`
	Film          string         `json:"film"`
	IsTest        bool           `json:"isTest"`
	Prompt        string         `json:"prompt"`
	Options       []ReviewOption `json:"options"`
	CorrectOption string         `json:"correctOption"`
	Multiplier    int            `json:"multiplier"`
	MyChoice      string         `json:"myChoice"`
	RivalChoice   string         `json:"rivalChoice"`
	IsCorrect     bool           `json:"isCorrect"`
	BasePoints    int            `json:"basePoints"`
	SpeedBonus    int            `json:"speedBonus"`
	PointsAwarded int            `json:"pointsAwarded"`
	ResponseMs    int            `json:"responseMs"`
}

type ResultPlayer struct {
	Handle            string `json:"handle"`
	AvatarKey         string `json:"avatarKey"`
	HeroName          string `json:"heroName"`
	HeroMonogram      string `json:"heroMonogram"`
	Score             int    `json:"score"`
	CorrectCount      int    `json:"correctCount"`
	CorrectResponseMs int    `json:"correctResponseMs"`
	IsBot             bool   `json:"isBot"`
}

type BattleResultResponse struct {
	BattleID         string             `json:"battleId"`
	Mode             string             `json:"mode"`
	IsRanked         bool               `json:"isRanked"`
	IsBot            bool               `json:"isBot"`
	FinishReason     string             `json:"finishReason"`
	Outcome          string             `json:"outcome"` // "WIN" | "LOSS" | "DRAW" | "FORFEIT_WIN" | "FORFEIT_LOSS"
	WinnerHandle     *string            `json:"winnerHandle"`
	Me               ResultPlayer       `json:"me"`
	Rival            ResultPlayer       `json:"rival"`
	RoundSum         int                `json:"roundSum"`
	PointsAwarded    int                `json:"pointsAwarded"`
	PointsCounted    bool               `json:"pointsCounted"`
	CapReason        *string            `json:"capReason"`
	XPAwarded        int                `json:"xpAwarded"`
	BadgesEarned     []string           `json:"badgesEarned"`
	ShareImageURL    string             `json:"shareImageUrl"`
	RematchAccepted  bool               `json:"rematchAccepted"`
	RivalRematch     bool               `json:"rivalRematchAccepted"`
	RematchDeclined  bool               `json:"rematchDeclined"`
	RematchBattleID  *string            `json:"rematchBattleId"`
	FinishedAt       time.Time          `json:"finishedAt"`
	AnswerReview     []AnswerReviewItem `json:"answerReview"`
}

type DailyStatus struct {
	ISTDate     string    `json:"istDate"`
	NextResetAt time.Time `json:"nextResetAt"`
	AttemptID   *string   `json:"attemptId,omitempty"`
	Status      string    `json:"status"` // "not_started" | "active" | "completed"
	Completed   bool      `json:"completed"`
	CurrentIdx  int       `json:"currentIndex"`
	Correct     int       `json:"correctCount"`
	Streak      int       `json:"streak"`
	BadgeEarned bool      `json:"badgeEarned"`
}

type DailyQuestionPublic struct {
	Index    int            `json:"index"`
	Category string         `json:"category"`
	Prompt   string         `json:"prompt"`
	Options  []ReviewOption `json:"options"`
	IsTest   bool           `json:"isTest"`
}

type DailyAnswerRecord struct {
	Index         int    `json:"index"`
	ChosenOption  string `json:"chosenOption"`
	CorrectOption string `json:"correctOption"`
	IsCorrect     bool   `json:"isCorrect"`
	Film          string `json:"film"`
}

type DailySessionResponse struct {
	AttemptID     string               `json:"attemptId"`
	ISTDate       string               `json:"istDate"`
	Status        string               `json:"status"`
	CurrentIndex  int                  `json:"currentIndex"`
	Total         int                  `json:"total"`
	CorrectCount  int                  `json:"correctCount"`
	Streak        int                  `json:"streak"`
	BadgeUnlocked bool                 `json:"badgeUnlocked"`
	ZeroPoints    bool                 `json:"zeroPoints"`
	Question      *DailyQuestionPublic `json:"question,omitempty"`
	Answers       []DailyAnswerRecord  `json:"answers"`
}