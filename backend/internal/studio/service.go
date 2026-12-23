package studio

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/moderation"
)

type Service struct {
	pool          *pgxpool.Pool
	filter        *moderation.Filter
	clock         battle.Clock
	draftNotifier func(roomID string)
}

func NewService(pool *pgxpool.Pool, filter *moderation.Filter, clock battle.Clock) *Service {
	if filter == nil {
		filter = moderation.DefaultFilter()
	}
	if clock == nil {
		clock = battle.RealClock{}
	}
	return &Service{pool: pool, filter: filter, clock: clock}
}

func (s *Service) SetDraftNotifier(fn func(roomID string)) {
	s.draftNotifier = fn
}

func isAdminRole(u *auth.User) bool {
	return u != nil && u.Role == "admin"
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func checkVisibilityForCreate(u *auth.User, vis string) (string, error) {
	vis = strings.ToLower(strings.TrimSpace(vis))
	if vis == "" {
		vis = VisFriends
	}
	if vis != VisFriends && vis != VisEveryone {
		return "", &ValidationError{Field: "visibility", Message: "Visibility must be friends or everyone."}
	}
	if vis == VisEveryone && u.AccountType != auth.AccountTypeSaved {
		return "", ErrSavedAccountOnly
	}
	return vis, nil
}

func (s *Service) checkFields(fields map[string]string) error {
	if field, res := s.filter.CheckFields(fields); !res.Allowed {
		return &SafetyError{Field: field, Category: res.Category}
	}
	return nil
}

func trimAndCheckLen(val, field string, minLen, maxLen int) (string, error) {
	v := strings.TrimSpace(val)
	n := utf8.RuneCountInString(v)
	if n < minLen || n > maxLen {
		return "", &ValidationError{Field: field, Message: field + " length out of range."}
	}
	return v, nil
}

func (s *Service) canViewCreation(ctx context.Context, creationID, cType, creatorID, visibility, status string, viewer *auth.User) (bool, error) {
	if isAdminRole(viewer) {
		return true, nil
	}
	viewerID := ""
	if viewer != nil {
		viewerID = viewer.ID
	}
	if viewerID != "" && viewerID == creatorID {
		return true, nil
	}
	var coOwnerID string
	if viewerID != "" {
		switch cType {
		case TypeFanCourt:
			var lb *string
			_ = s.pool.QueryRow(ctx, `SELECT side_b_lawyer_id::text FROM fan_court_cases WHERE creation_id = $1::uuid`, creationID).Scan(&lb)
			if lb != nil {
				coOwnerID = *lb
			}
		case TypeFanbaseDraft:
			var pb *string
			_ = s.pool.QueryRow(ctx, `SELECT player_b_id::text FROM draft_rooms WHERE creation_id = $1::uuid`, creationID).Scan(&pb)
			if pb != nil {
				coOwnerID = *pb
			}
		case TypeReleaseClash:
			var opp *string
			_ = s.pool.QueryRow(ctx, `SELECT opponent_user_id::text FROM release_clashes WHERE creation_id = $1::uuid`, creationID).Scan(&opp)
			if opp != nil {
				coOwnerID = *opp
			}
		}
		if coOwnerID != "" && viewerID == coOwnerID {
			return true, nil
		}
	}
	if status != StatusPublished && status != StatusClosed && status != StatusAwaitingOpponent {
		return false, nil
	}
	if visibility == VisFriends || status == StatusAwaitingOpponent {
		if viewerID == "" {
			return false, nil
		}
		if ok, _ := AreFriends(ctx, s.pool, viewerID, creatorID); ok {
			return true, nil
		}
		if coOwnerID != "" {
			return AreFriends(ctx, s.pool, viewerID, coOwnerID)
		}
		return false, nil
	}
	return true, nil
}

func (s *Service) SettleIfExpired(ctx context.Context, creationID string) error {
	return s.settleIfExpired(ctx, creationID)
}

func (s *Service) settleIfExpired(ctx context.Context, creationID string) error {
	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var cType, status, creatorID string
	var closesAt, settledAt *time.Time
	var totalVotes int
	err = tx.QueryRow(ctx, `
		SELECT type, status, creator_id::text, closes_at, winner_settled_at, vote_count
		FROM studio_creations
		WHERE id = $1::uuid
		FOR UPDATE
	`, creationID).Scan(&cType, &status, &creatorID, &closesAt, &settledAt, &totalVotes)
	if err != nil || closesAt == nil || now.Before(*closesAt) {
		return nil
	}
	if status != StatusPublished && status != StatusClosed {
		return nil
	}
	if status == StatusClosed && settledAt != nil {
		return nil
	}

	if _, err := tx.Exec(ctx, `
		UPDATE studio_creations
		SET status = 'closed', winner_settled_at = COALESCE(winner_settled_at, $2)
		WHERE id = $1::uuid
	`, creationID, now); err != nil {
		return err
	}

	switch cType {
	case TypeFanCourt:
		var aVotes, bVotes int
		_ = tx.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE choice = 'SIDE_A'),
				COUNT(*) FILTER (WHERE choice = 'SIDE_B')
			FROM community_votes
			WHERE target_type = 'creation' AND target_id = $1::uuid
		`, creationID).Scan(&aVotes, &bVotes)
		total := aVotes + bVotes
		verdict := "TIE"
		var sideALawyer, sideBLawyer *string
		_ = tx.QueryRow(ctx, `
			SELECT side_a_lawyer_id::text, side_b_lawyer_id::text FROM fan_court_cases WHERE creation_id = $1::uuid
		`, creationID).Scan(&sideALawyer, &sideBLawyer)
		winnerID := ""
		if aVotes > bVotes {
			verdict = "SIDE_A"
			winnerID = creatorID
			if sideALawyer != nil {
				winnerID = *sideALawyer
			}
		} else if bVotes > aVotes {
			verdict = "SIDE_B"
			winnerID = creatorID
			if sideBLawyer != nil {
				winnerID = *sideBLawyer
			}
		}
		_, _ = tx.Exec(ctx, `UPDATE fan_court_cases SET verdict = $2 WHERE creation_id = $1::uuid`, creationID, verdict)
		if settledAt == nil && winnerID != "" && total >= WinnerMinVotes {
			if _, err := awardWinnerPointsTx(ctx, tx, winnerID, creationID, total, now); err != nil {
				return err
			}
		}

	case TypeMultiverse:
		if settledAt == nil && totalVotes >= WinnerMinVotes {
			if _, err := awardWinnerPointsTx(ctx, tx, creatorID, creationID, totalVotes, now); err != nil {
				return err
			}
		}

	case TypeFanbaseDraft:
		var aVotes, bVotes int
		_ = tx.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE choice = 'FILM_A'),
				COUNT(*) FILTER (WHERE choice = 'FILM_B')
			FROM community_votes
			WHERE target_type = 'creation' AND target_id = $1::uuid
		`, creationID).Scan(&aVotes, &bVotes)
		total := aVotes + bVotes
		var pA, pB string
		_ = tx.QueryRow(ctx, `SELECT player_a_id::text, player_b_id::text FROM draft_rooms WHERE creation_id = $1::uuid`, creationID).Scan(&pA, &pB)
		winnerSide, winnerID := "T", ""
		if aVotes > bVotes {
			winnerSide, winnerID = "A", pA
		} else if bVotes > aVotes {
			winnerSide, winnerID = "B", pB
		}
		_, _ = tx.Exec(ctx, `UPDATE draft_rooms SET state = 'closed', winner_side = $2, updated_at = $3 WHERE creation_id = $1::uuid`, creationID, winnerSide, now)
		if settledAt == nil && winnerID != "" && total >= WinnerMinVotes {
			if _, err := awardWinnerPointsTx(ctx, tx, winnerID, creationID, total, now); err != nil {
				return err
			}
		}

	case TypeReleaseClash:
		var aVotes, bVotes int
		_ = tx.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE choice = 'FILM_A'),
				COUNT(*) FILTER (WHERE choice = 'FILM_B')
			FROM community_votes
			WHERE target_type = 'creation' AND target_id = $1::uuid
		`, creationID).Scan(&aVotes, &bVotes)
		total := aVotes + bVotes
		var ownerB *string
		_ = tx.QueryRow(ctx, `SELECT opponent_user_id::text FROM release_clashes WHERE creation_id = $1::uuid`, creationID).Scan(&ownerB)
		winnerSide, winnerID := "T", ""
		if aVotes > bVotes {
			winnerSide, winnerID = "A", creatorID
		} else if bVotes > aVotes {
			winnerSide = "B"
			if ownerB != nil {
				winnerID = *ownerB
			}
		}
		_, _ = tx.Exec(ctx, `UPDATE release_clashes SET winner_side = $2 WHERE creation_id = $1::uuid`, creationID, winnerSide)
		if settledAt == nil && winnerID != "" && total >= WinnerMinVotes {
			if _, err := awardWinnerPointsTx(ctx, tx, winnerID, creationID, total, now); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

func (s *Service) GetStudioHome(ctx context.Context, viewer *auth.User) (*StudioHomeResponse, error) {
	now := s.clock.Now().UTC()
	opensAt, closesAt, active := ReleaseClashWindow(now)
	var totalPub int
	_ = s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM studio_creations
		WHERE status IN ('published', 'closed') AND visibility = 'everyone'
	`).Scan(&totalPub)

	resp := &StudioHomeResponse{
		TotalCreations:     totalPub,
		MyCreations:        []CreationView{},
		ActiveClashWindow:  active,
		ClashWindowOpensAt: &opensAt,
		ClashWindowCloses:  &closesAt,
		IsAdmin:            isAdminRole(viewer),
		ServerNow:          now,
	}
	if viewer == nil {
		return resp, nil
	}

	_ = s.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(points), 0)
		FROM score_ledger
		WHERE user_id = $1::uuid AND counts_for_studio_rank = TRUE
	`, viewer.ID).Scan(&resp.StudioPoints)

	resp.FriendsCount = countFriends(ctx, s.pool, viewer.ID)

	if isAdminRole(viewer) {
		var p1, p2, p3 int
		_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM studio_creations WHERE status IN ('in_review', 'hidden_by_reports')`).Scan(&p1)
		_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM dialogue_entries WHERE status IN ('in_review', 'hidden_by_reports')`).Scan(&p2)
		_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM flop_doctor_fixes WHERE status IN ('in_review', 'hidden_by_reports')`).Scan(&p3)
		resp.PendingReviewCount = p1 + p2 + p3
	}

	mine, err := s.ListCreations(ctx, viewer, "", "mine")
	if err != nil {
		return nil, err
	}
	resp.MyCreations = mine
	return resp, nil
}

func (s *Service) ListCreations(ctx context.Context, viewer *auth.User, modeType, scope string) ([]CreationView, error) {
	modeType = strings.ToLower(strings.TrimSpace(modeType))
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		scope = "public"
	}
	if modeType != "" && !contains(AllowedModes, modeType) {
		return nil, &ValidationError{Field: "type", Message: "Unsupported studio mode."}
	}

	var rows pgx.Rows
	var err error
	viewerID := ""
	if viewer != nil {
		viewerID = viewer.ID
	}

	switch scope {
	case "mine":
		if viewerID == "" {
			return []CreationView{}, nil
		}
		rows, err = s.pool.Query(ctx, `
			SELECT id::text FROM studio_creations
			WHERE (
				creator_id = $1::uuid
				OR id IN (SELECT creation_id FROM fan_court_cases WHERE side_b_lawyer_id = $1::uuid)
				OR id IN (SELECT creation_id FROM draft_rooms WHERE creation_id IS NOT NULL AND player_b_id = $1::uuid)
				OR id IN (SELECT creation_id FROM release_clashes WHERE opponent_user_id = $1::uuid)
			)
			  AND ($2 = '' OR type = $2)
			ORDER BY created_at DESC LIMIT 50
		`, viewerID, modeType)
	case "friends":
		if viewerID == "" {
			return []CreationView{}, nil
		}
		rows, err = s.pool.Query(ctx, `
			SELECT sc.id::text FROM studio_creations sc
			WHERE sc.visibility = 'friends'
			  AND sc.status IN ('published', 'closed', 'awaiting_opponent')
			  AND ($2 = '' OR sc.type = $2)
			  AND (
				sc.creator_id = $1::uuid
				OR EXISTS (
					SELECT 1 FROM friendships f
					WHERE f.status = 'accepted'
					  AND f.user_low_id = LEAST($1::uuid, sc.creator_id)
					  AND f.user_high_id = GREATEST($1::uuid, sc.creator_id)
				)
				OR EXISTS (
					SELECT 1 FROM draft_rooms dr
					WHERE dr.creation_id = sc.id AND dr.player_b_id IS NOT NULL
					  AND (dr.player_b_id = $1::uuid OR EXISTS (
						SELECT 1 FROM friendships f
						WHERE f.status = 'accepted'
						  AND f.user_low_id = LEAST($1::uuid, dr.player_b_id)
						  AND f.user_high_id = GREATEST($1::uuid, dr.player_b_id)
					  ))
				)
				OR EXISTS (
					SELECT 1 FROM release_clashes rc
					WHERE rc.creation_id = sc.id AND rc.opponent_user_id IS NOT NULL
					  AND (rc.opponent_user_id = $1::uuid OR EXISTS (
						SELECT 1 FROM friendships f
						WHERE f.status = 'accepted'
						  AND f.user_low_id = LEAST($1::uuid, rc.opponent_user_id)
						  AND f.user_high_id = GREATEST($1::uuid, rc.opponent_user_id)
					  ))
				)
			  )
			ORDER BY sc.created_at DESC LIMIT 50
		`, viewerID, modeType)
	default:
		rows, err = s.pool.Query(ctx, `
			SELECT id::text FROM studio_creations
			WHERE visibility = 'everyone' AND status IN ('published', 'closed')
			  AND ($1 = '' OR type = $1)
			ORDER BY created_at DESC LIMIT 50
		`, modeType)
	}
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if scanErr := rows.Scan(&id); scanErr == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()

	out := make([]CreationView, 0, len(ids))
	for _, id := range ids {
		v, err := s.GetCreation(ctx, id, viewer, scope == "mine")
		if err == nil && v != nil {
			out = append(out, *v)
		}
	}
	return out, nil
}