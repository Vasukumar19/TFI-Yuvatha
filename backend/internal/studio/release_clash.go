package studio

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/scoring"
)

// ReleaseClashWindow computes the public Friday 18:00 IST to Sunday 23:59:59.999 IST window
// (closes strictly at Monday 00:00:00 IST).
func ReleaseClashWindow(now time.Time) (opensAt time.Time, closesAt time.Time, active bool) {
	in := now.In(scoring.IST)
	wd := in.Weekday()

	if (wd == time.Friday && in.Hour() >= 18) || wd == time.Saturday || wd == time.Sunday {
		daysBack := int(wd - time.Friday)
		fri := time.Date(in.Year(), in.Month(), in.Day()-daysBack, 18, 0, 0, 0, scoring.IST)
		mon := time.Date(fri.Year(), fri.Month(), fri.Day()+3, 0, 0, 0, 0, scoring.IST)
		return fri.UTC(), mon.UTC(), true
	}

	var daysAhead int
	switch wd {
	case time.Friday:
		daysAhead = 0
	case time.Monday:
		daysAhead = 4
	case time.Tuesday:
		daysAhead = 3
	case time.Wednesday:
		daysAhead = 2
	case time.Thursday:
		daysAhead = 1
	}
	fri := time.Date(in.Year(), in.Month(), in.Day()+daysAhead, 18, 0, 0, 0, scoring.IST)
	mon := time.Date(fri.Year(), fri.Month(), fri.Day()+3, 0, 0, 0, 0, scoring.IST)
	return fri.UTC(), mon.UTC(), false
}

type CreateReleaseClashInput struct {
	FilmAID    string `json:"filmAId"`
	FilmBID    string `json:"filmBId"`
	Visibility string `json:"visibility"`
}

func (s *Service) CreateReleaseClash(ctx context.Context, u *auth.User, in CreateReleaseClashInput) (*CreationView, error) {
	vis, err := checkVisibilityForCreate(u, in.Visibility)
	if err != nil {
		return nil, err
	}
	filmA := strings.TrimSpace(in.FilmAID)
	filmB := strings.TrimSpace(in.FilmBID)
	if filmA == "" || filmB == "" {
		return nil, &ValidationError{Field: "films", Message: "Select both Dream Cast films."}
	}
	if filmA == filmB {
		return nil, &ValidationError{Field: "filmBId", Message: "Pick a rival film different from yours."}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var ownerA, statusA, titleA string
	err = tx.QueryRow(ctx, `
		SELECT sc.creator_id::text, sc.status, dc.film_title
		FROM studio_creations sc
		JOIN dream_casts dc ON dc.creation_id = sc.id
		WHERE sc.id = $1::uuid AND sc.type = 'dream_cast'
	`, filmA).Scan(&ownerA, &statusA, &titleA)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &ValidationError{Field: "filmAId", Message: "Your Dream Cast film was not found."}
	}
	if err != nil {
		return nil, err
	}
	if ownerA != u.ID {
		return nil, ErrForbidden
	}
	if statusA == StatusRejected || statusA == StatusHiddenByReports {
		return nil, ErrInvalidState
	}

	var ownerB, visB, statusB, titleB string
	err = tx.QueryRow(ctx, `
		SELECT sc.creator_id::text, sc.visibility, sc.status, dc.film_title
		FROM studio_creations sc
		JOIN dream_casts dc ON dc.creation_id = sc.id
		WHERE sc.id = $1::uuid AND sc.type = 'dream_cast'
	`, filmB).Scan(&ownerB, &visB, &statusB, &titleB)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &ValidationError{Field: "filmBId", Message: "Opponent Dream Cast film was not found."}
	}
	if err != nil {
		return nil, err
	}
	if ownerB == u.ID {
		return nil, ErrSelfAction
	}
	if statusB != StatusPublished && statusB != StatusClosed {
		return nil, ErrInvalidState
	}
	if visB == VisFriends {
		friend, _ := AreFriends(ctx, tx, u.ID, ownerB)
		if !friend {
			return nil, ErrFriendsOnly
		}
	}

	title := titleA + " vs " + titleB
	if err := s.checkFields(map[string]string{"title": title}); err != nil {
		return nil, err
	}

	now := s.clock.Now().UTC()
	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO studio_creations (
			type, creator_id, title, visibility, status, created_at
		) VALUES ('release_clash', $1::uuid, $2, $3, 'awaiting_opponent', $4)
		RETURNING id::text
	`, u.ID, title, vis, now).Scan(&id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO release_clashes (
			creation_id, film_a_id, film_b_id, opponent_user_id, is_featured, opponent_status
		) VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, FALSE, 'pending')
	`, id, filmA, filmB, ownerB); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCreation(ctx, id, u, true)
}

func (s *Service) RespondReleaseClash(ctx context.Context, u *auth.User, creationID, action string) (*CreationView, error) {
	act := strings.ToLower(strings.TrimSpace(action))
	if act != "accept" && act != "decline" {
		return nil, &ValidationError{Field: "action", Message: "Action must be accept or decline."}
	}

	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var creatorID, vis, status, oppStatus string
	var oppUserID *string
	err = tx.QueryRow(ctx, `
		SELECT sc.creator_id::text, sc.visibility, sc.status, rc.opponent_user_id::text, rc.opponent_status
		FROM studio_creations sc
		JOIN release_clashes rc ON rc.creation_id = sc.id
		WHERE sc.id = $1::uuid AND sc.type = 'release_clash'
		FOR UPDATE
	`, creationID).Scan(&creatorID, &vis, &status, &oppUserID, &oppStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if oppUserID == nil || *oppUserID != u.ID {
		return nil, ErrForbidden
	}
	if oppStatus != "pending" || status != StatusAwaitingOpponent {
		return nil, ErrInvalidState
	}

	if act == "decline" {
		if _, err := tx.Exec(ctx, `
			UPDATE release_clashes SET opponent_status = 'declined', responded_at = $2 WHERE creation_id = $1::uuid
		`, creationID, now); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE studio_creations SET status = 'rejected' WHERE id = $1::uuid
		`, creationID); err != nil {
			return nil, err
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE release_clashes SET opponent_status = 'accepted', responded_at = $2 WHERE creation_id = $1::uuid
		`, creationID, now); err != nil {
			return nil, err
		}
		if vis == VisFriends {
			opens := now
			closes := now.Add(ReleaseClashFriendsDuration)
			if _, err := tx.Exec(ctx, `
				UPDATE studio_creations
				SET status = 'published', opens_at = $2, closes_at = $3, published_at = $2
				WHERE id = $1::uuid
			`, creationID, opens, closes); err != nil {
				return nil, err
			}
			if _, err := awardCreationPointsTx(ctx, tx, creatorID, creationID, now); err != nil {
				return nil, err
			}
		} else {
			if _, err := tx.Exec(ctx, `
				UPDATE studio_creations SET status = 'in_review' WHERE id = $1::uuid
			`, creationID); err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCreation(ctx, creationID, u, true)
}

func (s *Service) loadReleaseClash(ctx context.Context, creationID, status string, opensAt, closesAt *time.Time, viewer *auth.User, reveal bool, canVote *bool) (*ReleaseClashView, error) {
	var rc ReleaseClashView
	var oppID *string
	var ownerAID, ownerBID, ownerAHandle, ownerBHandle string
	err := s.pool.QueryRow(ctx, `
		SELECT
			rc.film_a_id::text, rc.film_b_id::text,
			rc.opponent_user_id::text, rc.opponent_status, rc.is_featured, rc.winner_side,
			da.film_title, da.total_coins, COALESCE(da.genre_tags, ARRAY[]::text[]),
			db.film_title, db.total_coins, COALESCE(db.genre_tags, ARRAY[]::text[]),
			sa.creator_id::text, ua.handle,
			sb.creator_id::text, ub.handle
		FROM release_clashes rc
		JOIN dream_casts da ON da.creation_id = rc.film_a_id
		JOIN studio_creations sa ON sa.id = da.creation_id
		JOIN users ua ON ua.id = sa.creator_id
		JOIN dream_casts db ON db.creation_id = rc.film_b_id
		JOIN studio_creations sb ON sb.id = db.creation_id
		JOIN users ub ON ub.id = sb.creator_id
		WHERE rc.creation_id = $1::uuid
	`, creationID).Scan(
		&rc.FilmAID, &rc.FilmBID,
		&oppID, &rc.OpponentStatus, &rc.IsFeatured, &rc.WinnerSide,
		&rc.FilmATitle, &rc.FilmACoins, &rc.FilmATags,
		&rc.FilmBTitle, &rc.FilmBCoins, &rc.FilmBTags,
		&ownerAID, &ownerAHandle,
		&ownerBID, &ownerBHandle,
	)
	if err != nil {
		return nil, err
	}
	if rc.FilmATags == nil {
		rc.FilmATags = []string{}
	}
	if rc.FilmBTags == nil {
		rc.FilmBTags = []string{}
	}
	rc.FilmAPicks, _ = s.loadDreamCastPicks(ctx, rc.FilmAID)
	rc.FilmBPicks, _ = s.loadDreamCastPicks(ctx, rc.FilmBID)
	if rc.FilmAPicks == nil {
		rc.FilmAPicks = []DreamCastPickView{}
	}
	if rc.FilmBPicks == nil {
		rc.FilmBPicks = []DreamCastPickView{}
	}

	viewerID := ""
	if viewer != nil {
		viewerID = viewer.ID
	}
	rc.IsOpponent = viewerID != "" && oppID != nil && *oppID == viewerID
	if viewerID != "" && (viewerID == ownerAID || viewerID == ownerBID) {
		*canVote = false
	}

	now := s.clock.Now().UTC()
	switch {
	case rc.OpponentStatus == "declined":
		rc.WindowState = "declined"
		*canVote = false
	case rc.OpponentStatus == "pending" || status == StatusAwaitingOpponent:
		rc.WindowState = "pending_consent"
		*canVote = false
	case status == StatusInReview:
		rc.WindowState = "in_review"
		*canVote = false
	case status == StatusClosed || (closesAt != nil && !now.Before(*closesAt)):
		rc.WindowState = "closed"
		*canVote = false
	case opensAt != nil && now.Before(*opensAt):
		rc.WindowState = "scheduled"
		*canVote = false
	case status == StatusPublished:
		rc.WindowState = "open"
	default:
		rc.WindowState = status
		*canVote = false
	}

	if reveal {
		oa, ob := ownerAHandle, ownerBHandle
		rc.FilmAOwner = &oa
		rc.FilmBOwner = &ob
		var aVotes, bVotes int
		_ = s.pool.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE choice = 'FILM_A'),
				COUNT(*) FILTER (WHERE choice = 'FILM_B')
			FROM community_votes
			WHERE target_type = 'creation' AND target_id = $1::uuid
		`, creationID).Scan(&aVotes, &bVotes)
		total := aVotes + bVotes
		aPct, bPct := 0, 0
		if total > 0 {
			aPct = (aVotes * 100) / total
			bPct = 100 - aPct
		}
		rc.FilmAVotes = &aVotes
		rc.FilmBVotes = &bVotes
		rc.FilmAPct = &aPct
		rc.FilmBPct = &bPct
	} else {
		rc.WinnerSide = nil
	}
	return &rc, nil
}