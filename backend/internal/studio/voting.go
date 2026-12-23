package studio

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
)

type VoteInput struct {
	TargetType string `json:"targetType"` // "creation" | "dialogue_pair" | "flop_fix"
	TargetID   string `json:"targetId"`
	Choice     string `json:"choice"`
}

func (s *Service) CastVote(ctx context.Context, u *auth.User, creationID string, in VoteInput) (*VoteResult, error) {
	tt := strings.ToLower(strings.TrimSpace(in.TargetType))
	if tt == "" {
		tt = "creation"
	}
	tid := strings.TrimSpace(in.TargetID)
	if tid == "" {
		tid = creationID
	}
	choice := strings.ToUpper(strings.TrimSpace(in.Choice))

	if err := s.settleIfExpired(ctx, creationID); err != nil {
		return nil, err
	}

	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var cType, cCreator, cVis, cStatus string
	var opensAt, closesAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT type, creator_id::text, visibility, status, opens_at, closes_at
		FROM studio_creations WHERE id = $1::uuid FOR UPDATE
	`, creationID).Scan(&cType, &cCreator, &cVis, &cStatus, &opensAt, &closesAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if cVis == VisFriends && cCreator != u.ID {
		allowed, _ := AreFriends(ctx, tx, u.ID, cCreator)
		if !allowed && cType == TypeFanbaseDraft {
			var pb *string
			_ = tx.QueryRow(ctx, `SELECT player_b_id::text FROM draft_rooms WHERE creation_id = $1::uuid`, creationID).Scan(&pb)
			if pb != nil && *pb != "" {
				allowed = *pb == u.ID
				if !allowed {
					allowed, _ = AreFriends(ctx, tx, u.ID, *pb)
				}
			}
		}
		if !allowed && cType == TypeReleaseClash {
			var opp *string
			_ = tx.QueryRow(ctx, `SELECT opponent_user_id::text FROM release_clashes WHERE creation_id = $1::uuid`, creationID).Scan(&opp)
			if opp != nil && *opp != "" {
				allowed = *opp == u.ID
				if !allowed {
					allowed, _ = AreFriends(ctx, tx, u.ID, *opp)
				}
			}
		}
		if !allowed {
			return nil, ErrFriendsOnly
		}
	}

	if cStatus == StatusAwaitingOpponent {
		return nil, ErrConsentRequired
	}
	if cStatus == StatusClosed || (closesAt != nil && !now.Before(*closesAt)) {
		return nil, ErrVotingClosed
	}
	if cStatus != StatusPublished {
		return nil, ErrNotPublished
	}
	if opensAt != nil && now.Before(*opensAt) {
		return nil, ErrWindowNotOpen
	}

	var awardAuthorID string
	switch tt {
	case "creation":
		tid = creationID
		if cCreator == u.ID {
			return nil, ErrSelfVote
		}
		awardAuthorID = cCreator
		switch cType {
		case TypeFanCourt:
			var la, lb *string
			_ = tx.QueryRow(ctx, `SELECT side_a_lawyer_id::text, side_b_lawyer_id::text FROM fan_court_cases WHERE creation_id = $1::uuid`, creationID).Scan(&la, &lb)
			if (la != nil && *la == u.ID) || (lb != nil && *lb == u.ID) {
				return nil, ErrSelfVote
			}
			if choice != "SIDE_A" && choice != "SIDE_B" {
				return nil, &ValidationError{Field: "choice", Message: "Choice must be SIDE_A or SIDE_B."}
			}
			if choice == "SIDE_B" && lb != nil && *lb != "" {
				awardAuthorID = *lb
			}
		case TypeMultiverse:
			var opt3 *string
			if err := tx.QueryRow(ctx, `SELECT option_3 FROM multiverse_polls WHERE creation_id = $1::uuid`, creationID).Scan(&opt3); err != nil {
				return nil, err
			}
			if choice == "OPT_3" && (opt3 == nil || strings.TrimSpace(*opt3) == "") {
				return nil, &ValidationError{Field: "choice", Message: "Option 3 does not exist on this poll."}
			}
			if choice != "OPT_1" && choice != "OPT_2" && choice != "OPT_3" {
				return nil, &ValidationError{Field: "choice", Message: "Choice must be OPT_1, OPT_2, or OPT_3."}
			}
		case TypeFanbaseDraft:
			var pA, pB string
			if err := tx.QueryRow(ctx, `SELECT player_a_id::text, player_b_id::text FROM draft_rooms WHERE creation_id = $1::uuid`, creationID).Scan(&pA, &pB); err != nil {
				return nil, err
			}
			if u.ID == pA || u.ID == pB {
				return nil, ErrSelfVote
			}
			if choice != "FILM_A" && choice != "FILM_B" {
				return nil, &ValidationError{Field: "choice", Message: "Choice must be FILM_A or FILM_B."}
			}
			awardAuthorID = pA
			if choice == "FILM_B" {
				awardAuthorID = pB
			}
		case TypeReleaseClash:
			var oppID *string
			var oppStatus string
			if err := tx.QueryRow(ctx, `SELECT opponent_user_id::text, opponent_status FROM release_clashes WHERE creation_id = $1::uuid`, creationID).Scan(&oppID, &oppStatus); err != nil {
				return nil, err
			}
			if oppStatus != "accepted" {
				return nil, ErrConsentRequired
			}
			if oppID != nil && *oppID == u.ID {
				return nil, ErrSelfVote
			}
			if choice != "FILM_A" && choice != "FILM_B" {
				return nil, &ValidationError{Field: "choice", Message: "Choice must be FILM_A or FILM_B."}
			}
			awardAuthorID = cCreator
			if choice == "FILM_B" && oppID != nil && *oppID != "" {
				awardAuthorID = *oppID
			}
		default:
			return nil, &ValidationError{Field: "targetType", Message: "This creation type does not accept direct votes."}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO community_votes (target_type, target_id, user_id, choice, created_at)
			VALUES ('creation', $1::uuid, $2::uuid, $3, $4)
		`, tid, u.ID, choice, now); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrAlreadyVoted
			}
			return nil, err
		}
		_, _ = tx.Exec(ctx, `UPDATE studio_creations SET vote_count = vote_count + 1 WHERE id = $1::uuid`, creationID)

	case "dialogue_pair":
		if choice != "A" && choice != "B" {
			return nil, &ValidationError{Field: "choice", Message: "Choice must be A or B."}
		}
		var eaID, ebID, aa, ab, sa, sb string
		if err := tx.QueryRow(ctx, `
			SELECT ea.id::text, eb.id::text, ea.author_id::text, eb.author_id::text, ea.status, eb.status
			FROM dialogue_pairs dp
			JOIN dialogue_entries ea ON ea.id = dp.entry_a_id
			JOIN dialogue_entries eb ON eb.id = dp.entry_b_id
			WHERE dp.id = $1::uuid AND dp.situation_id = $2::uuid
		`, tid, creationID).Scan(&eaID, &ebID, &aa, &ab, &sa, &sb); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		if sa != StatusPublished || sb != StatusPublished {
			return nil, ErrNotPublished
		}
		if u.ID == aa || u.ID == ab {
			return nil, ErrSelfVote
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO community_votes (target_type, target_id, user_id, choice, created_at)
			VALUES ('dialogue_pair', $1::uuid, $2::uuid, $3, $4)
		`, tid, u.ID, choice, now); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrAlreadyVoted
			}
			return nil, err
		}
		chosenEntry := eaID
		awardAuthorID = aa
		if choice == "B" {
			chosenEntry = ebID
			awardAuthorID = ab
		}
		_, _ = tx.Exec(ctx, `UPDATE dialogue_entries SET vote_count = vote_count + 1 WHERE id = $1::uuid`, chosenEntry)
		_, _ = tx.Exec(ctx, `UPDATE studio_creations SET vote_count = vote_count + 1 WHERE id = $1::uuid`, creationID)

	case "flop_fix":
		if choice != "HIT" && choice != "AVG" && choice != "FLOP" {
			return nil, &ValidationError{Field: "choice", Message: "Choice must be HIT, AVG, or FLOP."}
		}
		var authorID, fStatus string
		if err := tx.QueryRow(ctx, `
			SELECT author_id::text, status FROM flop_doctor_fixes
			WHERE id = $1::uuid AND case_id = $2::uuid
		`, tid, creationID).Scan(&authorID, &fStatus); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		if fStatus != StatusPublished {
			return nil, ErrNotPublished
		}
		if authorID == u.ID {
			return nil, ErrSelfVote
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO community_votes (target_type, target_id, user_id, choice, created_at)
			VALUES ('flop_fix', $1::uuid, $2::uuid, $3, $4)
		`, tid, u.ID, choice, now); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrAlreadyVoted
			}
			return nil, err
		}
		awardAuthorID = authorID
		switch choice {
		case "HIT":
			_, _ = tx.Exec(ctx, `UPDATE flop_doctor_fixes SET hit_count = hit_count + 1 WHERE id = $1::uuid`, tid)
		case "AVG":
			_, _ = tx.Exec(ctx, `UPDATE flop_doctor_fixes SET avg_count = avg_count + 1 WHERE id = $1::uuid`, tid)
		case "FLOP":
			_, _ = tx.Exec(ctx, `UPDATE flop_doctor_fixes SET flop_count = flop_count + 1 WHERE id = $1::uuid`, tid)
		}
		_, _ = tx.Exec(ctx, `UPDATE studio_creations SET vote_count = vote_count + 1 WHERE id = $1::uuid`, creationID)

	default:
		return nil, &ValidationError{Field: "targetType", Message: "Unsupported vote target type."}
	}

	if _, err := awardVoteReceivedPointsTx(ctx, tx, awardAuthorID, creationID, tt, tid, u.ID, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	res := &VoteResult{TargetType: tt, TargetID: tid, Choice: choice}
	if cv, err := s.GetCreation(ctx, creationID, u, false); err == nil {
		res.Creation = cv
		if tt == "dialogue_pair" && cv.Dialogue != nil {
			res.Pair = cv.Dialogue.Pair
		}
		if tt == "flop_fix" && cv.FlopDoctor != nil {
			for i := range cv.FlopDoctor.Fixes {
				if cv.FlopDoctor.Fixes[i].ID == tid {
					fx := cv.FlopDoctor.Fixes[i]
					res.Fix = &fx
					break
				}
			}
		}
	}
	return res, nil
}

func (s *Service) AddComment(ctx context.Context, u *auth.User, creationID, chipKey string) (*CommentView, error) {
	chipKey = strings.TrimSpace(chipKey)
	if !contains(AllowedChips, chipKey) {
		return nil, &ValidationError{Field: "chipKey", Message: "Only the 5 fixed Tenglish chips are allowed."}
	}
	var cType, creatorID, vis, status string
	if err := s.pool.QueryRow(ctx, `
		SELECT type, creator_id::text, visibility, status FROM studio_creations WHERE id = $1::uuid
	`, creationID).Scan(&cType, &creatorID, &vis, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	ok, _ := s.canViewCreation(ctx, creationID, cType, creatorID, vis, status, u)
	if !ok {
		return nil, ErrFriendsOnly
	}
	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var cm CommentView
	if err := tx.QueryRow(ctx, `
		INSERT INTO one_tap_comments (creation_id, user_id, chip_key, created_at)
		VALUES ($1::uuid, $2::uuid, $3, $4)
		RETURNING id::text, chip_key, created_at
	`, creationID, u.ID, chipKey, now).Scan(&cm.ID, &cm.ChipKey, &cm.CreatedAt); err != nil {
		return nil, err
	}
	_, _ = tx.Exec(ctx, `UPDATE studio_creations SET comment_count = comment_count + 1 WHERE id = $1::uuid`, creationID)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &cm, nil
}

type ReportInput struct {
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
	Reason     string `json:"reason"`
	Notes      string `json:"notes"`
}

func (s *Service) SubmitReport(ctx context.Context, u *auth.User, in ReportInput) (*ReportResult, error) {
	tt := strings.ToLower(strings.TrimSpace(in.TargetType))
	if tt != "creation" && tt != "dialogue_entry" && tt != "flop_fix" {
		return nil, &ValidationError{Field: "targetType", Message: "Invalid report target type."}
	}
	reason := strings.ToLower(strings.TrimSpace(in.Reason))
	if !contains(AllowedReportReasons, reason) {
		return nil, &ValidationError{Field: "reason", Message: "Invalid report reason."}
	}
	notes := strings.TrimSpace(in.Notes)
	if err := s.checkFields(map[string]string{"notes": notes}); err != nil {
		return nil, err
	}
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}
	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var ownerID, targetStatus string
	switch tt {
	case "creation":
		err = tx.QueryRow(ctx, `SELECT creator_id::text, status FROM studio_creations WHERE id = $1::uuid FOR UPDATE`, in.TargetID).Scan(&ownerID, &targetStatus)
	case "dialogue_entry":
		err = tx.QueryRow(ctx, `SELECT author_id::text, status FROM dialogue_entries WHERE id = $1::uuid FOR UPDATE`, in.TargetID).Scan(&ownerID, &targetStatus)
	case "flop_fix":
		err = tx.QueryRow(ctx, `SELECT author_id::text, status FROM flop_doctor_fixes WHERE id = $1::uuid FOR UPDATE`, in.TargetID).Scan(&ownerID, &targetStatus)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if ownerID == u.ID {
		return nil, ErrSelfAction
	}

	var reportID string
	err = tx.QueryRow(ctx, `
		INSERT INTO moderation_reports (reporter_id, target_type, target_id, reason, notes, status, created_at)
		VALUES ($1::uuid, $2, $3::uuid, $4, $5, 'open', $6)
		RETURNING id::text
	`, u.ID, tt, in.TargetID, reason, notesPtr, now).Scan(&reportID)
	if isUniqueViolation(err) {
		return nil, ErrAlreadyReported
	}
	if err != nil {
		return nil, err
	}

	var savedOpen int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(DISTINCT mr.reporter_id)
		FROM moderation_reports mr
		JOIN users ru ON ru.id = mr.reporter_id
		WHERE mr.target_type = $1 AND mr.target_id = $2::uuid
		  AND mr.status = 'open'
		  AND ru.account_type = 'saved' AND ru.status = 'active'
	`, tt, in.TargetID).Scan(&savedOpen); err != nil {
		return nil, err
	}

	autoHidden := false
	newStatus := targetStatus
	if tt == "creation" {
		_, _ = tx.Exec(ctx, `UPDATE studio_creations SET report_count = report_count + 1 WHERE id = $1::uuid`, in.TargetID)
	}
	if savedOpen >= AutoHideReportCount && targetStatus == StatusPublished {
		autoHidden = true
		newStatus = StatusHiddenByReports
		switch tt {
		case "creation":
			_, _ = tx.Exec(ctx, `UPDATE studio_creations SET status = 'hidden_by_reports' WHERE id = $1::uuid`, in.TargetID)
		case "dialogue_entry":
			_, _ = tx.Exec(ctx, `UPDATE dialogue_entries SET status = 'hidden_by_reports' WHERE id = $1::uuid`, in.TargetID)
		case "flop_fix":
			_, _ = tx.Exec(ctx, `UPDATE flop_doctor_fixes SET status = 'hidden_by_reports' WHERE id = $1::uuid`, in.TargetID)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &ReportResult{ReportID: reportID, SavedOpenReports: savedOpen, AutoHidden: autoHidden, TargetStatus: newStatus}, nil
}