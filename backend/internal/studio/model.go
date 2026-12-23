package studio

import (
	"errors"
	"slices"
	"time"
)

const (
	TypeFanCourt          = "fan_court"
	TypeDialogueSituation = "dialogue_situation"
	TypeFlopDoctor        = "flop_doctor"
	TypeMultiverse        = "multiverse"
	TypeDreamCast         = "dream_cast"
	TypeFanbaseDraft      = "fanbase_draft"
	TypeReleaseClash      = "release_clash"

	VisFriends  = "friends"
	VisEveryone = "everyone"

	StatusDraft            = "draft"
	StatusAwaitingOpponent = "awaiting_opponent"
	StatusInReview         = "in_review"
	StatusPublished        = "published"
	StatusRejected         = "rejected"
	StatusHiddenByReports  = "hidden_by_reports"
	StatusClosed           = "closed"

	MaxDailyCreationAwards      = 3
	CreationAwardPoints         = 10
	VoteAwardPoints             = 2
	MaxVoteAwardPerCreation     = 100
	WinnerBonusPoints           = 50
	WinnerMinVotes              = 10
	AutoHideReportCount         = 3
	FanCourtDuration            = 48 * time.Hour
	FriendInviteDuration        = 24 * time.Hour
	DreamCastMaxCoins           = 100
	DreamCastMaxGenreTags       = 3
	DraftPickDuration           = 20 * time.Second
	DraftInviteDuration         = 10 * time.Minute
	DraftVotingDuration         = 48 * time.Hour
	ReleaseClashFriendsDuration = 48 * time.Hour
)

var (
	AllowedChips           = []string{"fdfs", "producer_pareshan", "trailer_when", "ticket_save", "budget_who"}
	AllowedFlopParts       = []string{"SECOND_HALF", "CLIMAX", "VILLAIN", "SONGS"}
	AllowedMultiverseRoles = []string{"HERO", "VILLAIN", "HEROINE", "DIRECTOR"}
	AllowedReportReasons   = []string{"abuse", "personal_life", "family", "caste_region", "spam", "other"}
	AllowedModes           = []string{
		TypeFanCourt, TypeDialogueSituation, TypeFlopDoctor, TypeMultiverse,
		TypeDreamCast, TypeFanbaseDraft, TypeReleaseClash,
	}
	RequiredDreamCastSlots = []string{"HERO", "HEROINE", "VILLAIN", "DIRECTOR", "MUSIC"}
	OptionalDreamCastSlots = []string{"COMEDIAN", "SUPPORTING_1", "SUPPORTING_2"}
)

var (
	ErrNotFound            = errors.New("not found")
	ErrForbidden           = errors.New("you do not have access to this item")
	ErrSavedAccountOnly    = errors.New("link your Google account to publish to Everyone")
	ErrSelfVote            = errors.New("you cannot vote on your own creation")
	ErrAlreadyVoted        = errors.New("you have already voted on this item")
	ErrAlreadyReported     = errors.New("you have already reported this item")
	ErrVotingClosed        = errors.New("voting is closed for this item")
	ErrWindowNotOpen       = errors.New("voting window has not opened yet")
	ErrNotPublished        = errors.New("item is not open for voting yet")
	ErrDuplicateEntry      = errors.New("you already submitted a punchline for this situation")
	ErrInvalidState        = errors.New("invalid state for this action")
	ErrInviteExpired       = errors.New("invite link has expired")
	ErrInviteUsed          = errors.New("invite link has already been used")
	ErrSelfAction          = errors.New("you cannot perform this action on yourself")
	ErrAdminRequired       = errors.New("admin or moderator role required")
	ErrSafetyBlocked       = errors.New("content blocked by safety filter")
	ErrValidation          = errors.New("validation failed")
	ErrFriendsOnly         = errors.New("this creation is visible to friends only")
	ErrOverBudget          = errors.New("dream cast exceeds 100 coin budget")
	ErrDuplicateTalentName = errors.New("same talent name cannot appear twice")
	ErrNotYourTurn         = errors.New("it is not your turn to pick")
	ErrCardTaken           = errors.New("that talent has already been picked")
	ErrTurnExpired         = errors.New("draft turn has moved on")
	ErrConsentRequired     = errors.New("opponent must approve the clash first")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }
func (e *ValidationError) Unwrap() error { return ErrValidation }

type SafetyError struct {
	Field    string
	Category string
}

func (e *SafetyError) Error() string {
	return "blocked topic (" + e.Category + ") in " + e.Field
}
func (e *SafetyError) Unwrap() error { return ErrSafetyBlocked }

func contains(list []string, v string) bool { return slices.Contains(list, v) }

type CommentView struct {
	ID        string    `json:"id"`
	ChipKey   string    `json:"chipKey"`
	CreatedAt time.Time `json:"createdAt"`
}

type FanCourtView struct {
	CaseNumber      int64   `json:"caseNumber"`
	Question        string  `json:"question"`
	SideALabel      string  `json:"sideALabel"`
	SideBLabel      string  `json:"sideBLabel"`
	SideAArgument   *string `json:"sideAArgument"`
	SideBArgument   *string `json:"sideBArgument"`
	HasSideBInvite  bool    `json:"hasSideBInvite"`
	SideBInviteCode *string `json:"sideBInviteCode,omitempty"`
	SideALawyer     *string `json:"sideALawyer,omitempty"`
	SideBLawyer     *string `json:"sideBLawyer,omitempty"`
	SideAVotes      *int    `json:"sideAVotes,omitempty"`
	SideBVotes      *int    `json:"sideBVotes,omitempty"`
	SideAPct        *int    `json:"sideAPct,omitempty"`
	SideBPct        *int    `json:"sideBPct,omitempty"`
	Verdict         *string `json:"verdict,omitempty"`
}

type MultiverseOptionView struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Votes *int   `json:"votes,omitempty"`
	Pct   *int   `json:"pct,omitempty"`
}

type MultiverseView struct {
	FilmPrompt  string                 `json:"filmPrompt"`
	RoleToSwap  string                 `json:"roleToSwap"`
	DefenseLine *string                `json:"defenseLine"`
	Options     []MultiverseOptionView `json:"options"`
	Agreed      *bool                  `json:"agreed,omitempty"`
}

type DialogueEntryView struct {
	ID           string  `json:"id"`
	PunchText    string  `json:"punchText"`
	Status       string  `json:"status"`
	IsMine       bool    `json:"isMine"`
	AuthorHandle *string `json:"authorHandle,omitempty"`
	VoteCount    *int    `json:"voteCount,omitempty"`
}

type DialoguePairView struct {
	PairID   string            `json:"pairId"`
	EntryA   DialogueEntryView `json:"entryA"`
	EntryB   DialogueEntryView `json:"entryB"`
	HasVoted bool              `json:"hasVoted"`
	MyVote   *string           `json:"myVote,omitempty"`
	AVotes   *int              `json:"aVotes,omitempty"`
	BVotes   *int              `json:"bVotes,omitempty"`
	Blind    bool              `json:"blind"`
	CanVote  bool              `json:"canVote"`
}

type DialogueView struct {
	PromptText string             `json:"promptText"`
	MyEntry    *DialogueEntryView `json:"myEntry,omitempty"`
	EntryCount int                `json:"entryCount"`
	Pair       *DialoguePairView  `json:"pair,omitempty"`
}

type FlopFixView struct {
	ID           string  `json:"id"`
	Part         string  `json:"part"`
	FixText      string  `json:"fixText"`
	Status       string  `json:"status"`
	IsMine       bool    `json:"isMine"`
	HasVoted     bool    `json:"hasVoted"`
	MyVote       *string `json:"myVote,omitempty"`
	Blind        bool    `json:"blind"`
	CanVote      bool    `json:"canVote"`
	AuthorHandle *string `json:"authorHandle,omitempty"`
	HitCount     *int    `json:"hitCount,omitempty"`
	AvgCount     *int    `json:"avgCount,omitempty"`
	FlopCount    *int    `json:"flopCount,omitempty"`
}

type FlopDoctorView struct {
	FilmTitle   string        `json:"filmTitle"`
	ProblemText string        `json:"problemText"`
	Fixes       []FlopFixView `json:"fixes"`
}

type DreamCastPickView struct {
	SlotKey  string `json:"slotKey"`
	Role     string `json:"role"`
	TalentID string `json:"talentId"`
	Name     string `json:"name"`
	CoinCost int    `json:"coinCost"`
	Tier     int    `json:"tier"`
}

type DreamCastView struct {
	FilmTitle  string              `json:"filmTitle"`
	TotalCoins int                 `json:"totalCoins"`
	MaxCoins   int                 `json:"maxCoins"`
	GenreTags  []string            `json:"genreTags"`
	Picks      []DreamCastPickView `json:"picks"`
}

type DraftPickView struct {
	PickOrder  int       `json:"pickOrder"`
	Side       string    `json:"side"` // "A" | "B"
	Role       string    `json:"role"`
	TalentID   string    `json:"talentId"`
	Name       string    `json:"name"`
	CoinCost   int       `json:"coinCost"`
	Tier       int       `json:"tier"`
	AutoPicked bool      `json:"autoPicked"`
	PickedAt   time.Time `json:"pickedAt"`
}

type DraftRoomView struct {
	ID              string          `json:"id"`
	CreationID      *string         `json:"creationId,omitempty"`
	State           string          `json:"state"`
	TurnIndex       int             `json:"turnIndex"`
	TotalPicks      int             `json:"totalPicks"`
	ActiveSide      string          `json:"activeSide"`
	ActiveRole      string          `json:"activeRole"`
	IsMyTurn        bool            `json:"isMyTurn"`
	TurnExpiresAt   *time.Time      `json:"turnExpiresAt,omitempty"`
	InviteCode      *string         `json:"inviteCode,omitempty"`
	InviteExpiresAt *time.Time      `json:"inviteExpiresAt,omitempty"`
	FilmATitle      string          `json:"filmATitle"`
	FilmBTitle      string          `json:"filmBTitle"`
	HasOpponent     bool            `json:"hasOpponent"`
	IsPlayerA       bool            `json:"isPlayerA"`
	IsPlayerB       bool            `json:"isPlayerB"`
	PlayerAUserID   string          `json:"-"`
	PlayerBUserID   string          `json:"-"`
	PlayerAHandle   string          `json:"playerAHandle,omitempty"`
	PlayerBHandle   string          `json:"playerBHandle,omitempty"`
	Picks           []DraftPickView `json:"picks"`
	WinnerSide      *string         `json:"winnerSide,omitempty"`
	ServerNow       time.Time       `json:"serverNow"`
}

type DraftPickResult struct {
	RoomID       string
	PlayerAID    string
	PlayerBID    string
	Pick         DraftPickView
	NextTurnIdx  int
	NextSide     string
	NextRole     string
	NextUserID   string
	TurnExpires  *time.Time
	Ready        bool
	CreationID   *string
	FilmATitle   string
	FilmBTitle   string
	ServerNow    time.Time
}

type DraftVoteView struct {
	RoomID       string          `json:"roomId"`
	FilmATitle   string          `json:"filmATitle"`
	FilmBTitle   string          `json:"filmBTitle"`
	FilmAPicks   []DraftPickView `json:"filmAPicks"`
	FilmBPicks   []DraftPickView `json:"filmBPicks"`
	FilmAOwner   *string         `json:"filmAOwner,omitempty"`
	FilmBOwner   *string         `json:"filmBOwner,omitempty"`
	FilmAVotes   *int            `json:"filmAVotes,omitempty"`
	FilmBVotes   *int            `json:"filmBVotes,omitempty"`
	FilmAPct     *int            `json:"filmAPct,omitempty"`
	FilmBPct     *int            `json:"filmBPct,omitempty"`
	WinnerSide   *string         `json:"winnerSide,omitempty"`
}

type ReleaseClashView struct {
	FilmAID        string              `json:"filmAId"`
	FilmBID        string              `json:"filmBId"`
	FilmATitle     string              `json:"filmATitle"`
	FilmBTitle     string              `json:"filmBTitle"`
	FilmACoins     int                 `json:"filmACoins"`
	FilmBCoins     int                 `json:"filmBCoins"`
	FilmATags      []string            `json:"filmATags"`
	FilmBTags      []string            `json:"filmBTags"`
	FilmAPicks     []DreamCastPickView `json:"filmAPicks"`
	FilmBPicks     []DreamCastPickView `json:"filmBPicks"`
	OpponentStatus string              `json:"opponentStatus"`
	IsOpponent     bool                `json:"isOpponent"`
	IsFeatured     bool                `json:"isFeatured"`
	WindowState    string              `json:"windowState"` // pending_consent|declined|in_review|scheduled|open|closed
	FilmAOwner     *string             `json:"filmAOwner,omitempty"`
	FilmBOwner     *string             `json:"filmBOwner,omitempty"`
	FilmAVotes     *int                `json:"filmAVotes,omitempty"`
	FilmBVotes     *int                `json:"filmBVotes,omitempty"`
	FilmAPct       *int                `json:"filmAPct,omitempty"`
	FilmBPct       *int                `json:"filmBPct,omitempty"`
	WinnerSide     *string             `json:"winnerSide,omitempty"`
}

type ClashCandidateItem struct {
	CreationID  string              `json:"creationId"`
	FilmTitle   string              `json:"filmTitle"`
	TotalCoins  int                 `json:"totalCoins"`
	GenreTags   []string            `json:"genreTags"`
	OwnerHandle string              `json:"ownerHandle"`
	Visibility  string              `json:"visibility"`
	IsMine      bool                `json:"isMine"`
	Picks       []DreamCastPickView `json:"picks"`
}

// CreationView enforces blind voting: CreatorHandle, VoteCount, and mode tallies
// are omitted (nil) until the viewer votes or the item is closed (or owned in mine view).
type CreationView struct {
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Title         string            `json:"title"`
	Visibility    string            `json:"visibility"`
	Status        string            `json:"status"`
	IsMine        bool              `json:"isMine"`
	Blind         bool              `json:"blind"`
	HasVoted      bool              `json:"hasVoted"`
	MyVote        *string           `json:"myVote,omitempty"`
	CanVote       bool              `json:"canVote"`
	CreatorHandle *string           `json:"creatorHandle,omitempty"`
	VoteCount     *int              `json:"voteCount,omitempty"`
	CommentCount  int               `json:"commentCount"`
	Comments      []CommentView     `json:"comments,omitempty"`
	OpensAt       *time.Time        `json:"opensAt,omitempty"`
	ClosesAt      *time.Time        `json:"closesAt,omitempty"`
	PublishedAt   *time.Time        `json:"publishedAt,omitempty"`
	CreatedAt     time.Time         `json:"createdAt"`
	FanCourt      *FanCourtView     `json:"fanCourt,omitempty"`
	Multiverse    *MultiverseView   `json:"multiverse,omitempty"`
	Dialogue      *DialogueView     `json:"dialogue,omitempty"`
	FlopDoctor    *FlopDoctorView   `json:"flopDoctor,omitempty"`
	DreamCast     *DreamCastView    `json:"dreamCast,omitempty"`
	Draft         *DraftVoteView    `json:"draft,omitempty"`
	ReleaseClash  *ReleaseClashView `json:"releaseClash,omitempty"`
}

type StudioHomeResponse struct {
	TotalCreations     int            `json:"totalCreations"`
	MyCreations        []CreationView `json:"myCreations"`
	StudioPoints       int            `json:"studioPoints"`
	ActiveClashWindow  bool           `json:"activeClashWindow"`
	ClashWindowOpensAt *time.Time     `json:"clashWindowOpensAt,omitempty"`
	ClashWindowCloses  *time.Time     `json:"clashWindowClosesAt,omitempty"`
	IsAdmin            bool           `json:"isAdmin"`
	PendingReviewCount int            `json:"pendingReviewCount,omitempty"`
	FriendsCount       int            `json:"friendsCount"`
	ServerNow          time.Time      `json:"serverNow"`
}

type VoteResult struct {
	TargetType string            `json:"targetType"`
	TargetID   string            `json:"targetId"`
	Choice     string            `json:"choice"`
	Creation   *CreationView     `json:"creation,omitempty"`
	Pair       *DialoguePairView `json:"pair,omitempty"`
	Fix        *FlopFixView      `json:"fix,omitempty"`
}

type ReportResult struct {
	ReportID         string `json:"reportId"`
	SavedOpenReports int    `json:"savedOpenReports"`
	AutoHidden       bool   `json:"autoHidden"`
	TargetStatus     string `json:"targetStatus"`
}

type FriendEntry struct {
	UserID       string `json:"userId"`
	Handle       string `json:"handle"`
	AvatarKey    string `json:"avatarKey"`
	HeroName     string `json:"heroName"`
	HeroMonogram string `json:"heroMonogram"`
	AccountType  string `json:"accountType"`
	Status       string `json:"status"`
	Direction    string `json:"direction,omitempty"` // "incoming" | "outgoing" | "accepted"
}

type FriendInviteView struct {
	Code       string    `json:"code"`
	Path       string    `json:"path"`
	Status     string    `json:"status"`
	HostHandle string    `json:"hostHandle"`
	HostHero   string    `json:"hostHero"`
	ExpiresAt  time.Time `json:"expiresAt"`
}

type ModerationItem struct {
	TargetType    string    `json:"targetType"` // "creation" | "dialogue_entry" | "flop_fix"
	TargetID      string    `json:"targetId"`
	CreationID    string    `json:"creationId"`
	Mode          string    `json:"mode"`
	Title         string    `json:"title"`
	Content       string    `json:"content"`
	CreatorHandle string    `json:"creatorHandle"`
	AccountType   string    `json:"accountType"`
	Visibility    string    `json:"visibility"`
	Status        string    `json:"status"`
	ReportCount   int       `json:"reportCount"`
	SavedReports  int       `json:"savedReports"`
	Reasons       []string  `json:"reasons"`
	CreatedAt     time.Time `json:"createdAt"`
}