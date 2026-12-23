package studio

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
)

func (s *Service) GetModerationQueue(ctx context.Context, admin *auth.User) ([]ModerationItem, error) {
	if !isAdminRole(admin) {
		return nil, ErrAdminRequired
	}
	items := make([]ModerationItem, 0)

	cRows, err := s.pool.Query(ctx, `
		SELECT
			sc.id::text, sc.type, sc.title, u.handle, u.account_type, sc.visibility, sc.status, sc.report_count, sc.created_at,
			COALESCE((
				SELECT COUNT(DISTINCT mr.reporter_id)
				FROM moderation_reports mr JOIN users ru ON ru.id = mr.reporter_id
				WHERE mr.target_type = 'creation' AND mr.target_id = sc.id AND mr.status = 'open' AND ru.account_type = 'saved'
			), 0) AS saved_reports,
			COALESCE((
				SELECT ARRAY_AGG(DISTINCT mr.reason) FROM moderation_reports mr
				WHERE mr.target_type = 'creation' AND mr.target_id = sc.id AND mr.status = 'open'
			), ARRAY[]::text[]) AS reasons
		FROM studio_creations sc
		JOIN users u ON u.id = sc.creator_id
		WHERE sc.status IN ('in_review', 'hidden_by_reports')
		ORDER BY sc.created_at ASC
		LIMIT 100
	`)
	if err != nil {
		return nil, err
	}
	for cRows.Next() {
		var it ModerationItem
		it.TargetType = "creation"
		if err := cRows.Scan(&it.TargetID, &it.Mode, &it.Title, &it.CreatorHandle, &it.AccountType, &it.Visibility, &it.Status, &it.ReportCount, &it.CreatedAt, &it.SavedReports, &it.Reasons); err == nil {
			it.CreationID = it.TargetID
			it.Content = it.Title
			items = append(items, it)
		}
	}
	cRows.Close()

	dRows, err := s.pool.Query(ctx, `
		SELECT
			de.id::text, de.situation_id::text, sc.title, de.punch_text, u.handle, u.account_type, sc.visibility, de.status, de.created_at,
			COALESCE((
				SELECT COUNT(DISTINCT mr.reporter_id)
				FROM moderation_reports mr JOIN users ru ON ru.id = mr.reporter_id
				WHERE mr.target_type = 'dialogue_entry' AND mr.target_id = de.id AND mr.status = 'open' AND ru.account_type = 'saved'
			), 0) AS saved_reports,
			COALESCE((
				SELECT ARRAY_AGG(DISTINCT mr.reason) FROM moderation_reports mr
				WHERE mr.target_type = 'dialogue_entry' AND mr.target_id = de.id AND mr.status = 'open'
			), ARRAY[]::text[]) AS reasons
		FROM dialogue_entries de
		JOIN studio_creations sc ON sc.id = de.situation_id
		JOIN users u ON u.id = de.author_id
		WHERE de.status IN ('in_review', 'hidden_by_reports')
		ORDER BY de.created_at ASC
		LIMIT 100
	`)
	if err == nil {
		for dRows.Next() {
			var it ModerationItem
			it.TargetType = "dialogue_entry"
			it.Mode = TypeDialogueSituation
			if err := dRows.Scan(&it.TargetID, &it.CreationID, &it.Title, &it.Content, &it.CreatorHandle, &it.AccountType, &it.Visibility, &it.Status, &it.CreatedAt, &it.SavedReports, &it.Reasons); err == nil {
				it.ReportCount = it.SavedReports
				items = append(items, it)
			}
		}
		dRows.Close()
	}

	fRows, err := s.pool.Query(ctx, `
		SELECT
			ff.id::text, ff.case_id::text, sc.title, ff.fix_text, u.handle, u.account_type, sc.visibility, ff.status, ff.created_at,
			COALESCE((
				SELECT COUNT(DISTINCT mr.reporter_id)
				FROM moderation_reports mr JOIN users ru ON ru.id = mr.reporter_id
				WHERE mr.target_type = 'flop_fix' AND mr.target_id = ff.id AND mr.status = 'open' AND ru.account_type = 'saved'
			), 0) AS saved_reports,
			COALESCE((
				SELECT ARRAY_AGG(DISTINCT mr.reason) FROM moderation_reports mr
				WHERE mr.target_type = 'flop_fix' AND mr.target_id = ff.id AND mr.status = 'open'
			), ARRAY[]::text[]) AS reasons
		FROM flop_doctor_fixes ff
		JOIN studio_creations sc ON sc.id = ff.case_id
		JOIN users u ON u.id = ff.author_id
		WHERE ff.status IN ('in_review', 'hidden_by_reports')
		ORDER BY ff.created_at ASC
		LIMIT 100
	`)
	if err == nil {
		for fRows.Next() {
			var it ModerationItem
			it.TargetType = "flop_fix"
			it.Mode = TypeFlopDoctor
			if err := fRows.Scan(&it.TargetID, &it.CreationID, &it.Title, &it.Content, &it.CreatorHandle, &it.AccountType, &it.Visibility, &it.Status, &it.CreatedAt, &it.SavedReports, &it.Reasons); err == nil {
				it.ReportCount = it.SavedReports
				items = append(items, it)
			}
		}
		fRows.Close()
	}

	return items, nil
}

func (s *Service) DecideModeration(ctx context.Context, admin *auth.User, targetType, targetID, decision, reason string) (string, error) {
	if !isAdminRole(admin) {
		return "", ErrAdminRequired
	}
	tt := strings.ToLower(strings.TrimSpace(targetType))
	if tt == "" {
		tt = "creation"
	}
	if tt != "creation" && tt != "dialogue_entry" && tt != "flop_fix" {
		return "", &ValidationError{Field: "targetType", Message: "Invalid target type."}
	}
	dec := strings.ToLower(strings.TrimSpace(decision))
	if dec != "approve" && dec != "restore" && dec != "reject" && dec != "hide" {
		return "", &ValidationError{Field: "decision", Message: "Decision must be approve, restore, reject, or hide."}
	}

	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var newStatus string
	switch tt {
	case "creation":
		var cType, creatorID, prevStatus string
		var opensAt *time.Time
		if err := tx.QueryRow(ctx, `
			SELECT type, creator_id::text, status, opens_at
			FROM studio_creations WHERE id = $1::uuid FOR UPDATE
		`, targetID).Scan(&cType, &creatorID, &prevStatus, &opensAt); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", ErrNotFound
			}
			return "", err
		}
		switch dec {
		case "approve", "restore":
			newStatus = StatusPublished
			var setOpens, setCloses *time.Time
			if cType == TypeFanCourt && opensAt == nil {
				var hasSideB bool
				_ = tx.QueryRow(ctx, `SELECT side_b_argument IS NOT NULL FROM fan_court_cases WHERE creation_id = $1::uuid`, targetID).Scan(&hasSideB)
				if hasSideB {
					op := now
					cl := now.Add(FanCourtDuration)
					setOpens = &op
					setCloses = &cl
				}
			}
			if cType == TypeReleaseClash {
				var oppStatus string
				_ = tx.QueryRow(ctx, `SELECT opponent_status FROM release_clashes WHERE creation_id = $1::uuid`, targetID).Scan(&oppStatus)
				if oppStatus != "accepted" {
					return "", ErrConsentRequired
				}
				if opensAt == nil {
					op, cl, _ := ReleaseClashWindow(now)
					setOpens = &op
					setCloses = &cl
				}
			}
			_, err = tx.Exec(ctx, `
				UPDATE studio_creations
				SET status = 'published',
				    published_at = COALESCE(published_at, $2),
				    opens_at = COALESCE(opens_at, $3),
				    closes_at = COALESCE(closes_at, $4)
				WHERE id = $1::uuid
			`, targetID, now, setOpens, setCloses)
			if err != nil {
				return "", err
			}
			if prevStatus == StatusInReview {
				if _, err := awardCreationPointsTx(ctx, tx, creatorID, targetID, now); err != nil {
					return "", err
				}
			}
			_, _ = tx.Exec(ctx, `
				UPDATE moderation_reports SET status = 'dismissed', resolved_by = $2::uuid, resolved_at = $3
				WHERE target_type = 'creation' AND target_id = $1::uuid AND status = 'open'
			`, targetID, admin.ID, now)
		case "reject":
			newStatus = StatusRejected
			_, err = tx.Exec(ctx, `UPDATE studio_creations SET status = 'rejected' WHERE id = $1::uuid`, targetID)
			_, _ = tx.Exec(ctx, `
				UPDATE moderation_reports SET status = 'actioned', resolved_by = $2::uuid, resolved_at = $3
				WHERE target_type = 'creation' AND target_id = $1::uuid AND status = 'open'
			`, targetID, admin.ID, now)
		case "hide":
			newStatus = StatusHiddenByReports
			_, err = tx.Exec(ctx, `UPDATE studio_creations SET status = 'hidden_by_reports' WHERE id = $1::uuid`, targetID)
		}
		if err != nil {
			return "", err
		}

	case "dialogue_entry":
		var sitID string
		if err := tx.QueryRow(ctx, `SELECT situation_id::text FROM dialogue_entries WHERE id = $1::uuid FOR UPDATE`, targetID).Scan(&sitID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", ErrNotFound
			}
			return "", err
		}
		switch dec {
		case "approve", "restore":
			newStatus = StatusPublished
			_, err = tx.Exec(ctx, `UPDATE dialogue_entries SET status = 'published' WHERE id = $1::uuid`, targetID)
			if err == nil {
				_ = autoPairEntriesTx(ctx, tx, sitID, now)
			}
			_, _ = tx.Exec(ctx, `
				UPDATE moderation_reports SET status = 'dismissed', resolved_by = $2::uuid, resolved_at = $3
				WHERE target_type = 'dialogue_entry' AND target_id = $1::uuid AND status = 'open'
			`, targetID, admin.ID, now)
		case "reject":
			newStatus = StatusRejected
			_, err = tx.Exec(ctx, `UPDATE dialogue_entries SET status = 'rejected' WHERE id = $1::uuid`, targetID)
			_, _ = tx.Exec(ctx, `
				UPDATE moderation_reports SET status = 'actioned', resolved_by = $2::uuid, resolved_at = $3
				WHERE target_type = 'dialogue_entry' AND target_id = $1::uuid AND status = 'open'
			`, targetID, admin.ID, now)
		case "hide":
			newStatus = StatusHiddenByReports
			_, err = tx.Exec(ctx, `UPDATE dialogue_entries SET status = 'hidden_by_reports' WHERE id = $1::uuid`, targetID)
		}
		if err != nil {
			return "", err
		}

	case "flop_fix":
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM flop_doctor_fixes WHERE id = $1::uuid)`, targetID).Scan(&exists); err != nil || !exists {
			return "", ErrNotFound
		}
		switch dec {
		case "approve", "restore":
			newStatus = StatusPublished
			_, err = tx.Exec(ctx, `UPDATE flop_doctor_fixes SET status = 'published' WHERE id = $1::uuid`, targetID)
			_, _ = tx.Exec(ctx, `
				UPDATE moderation_reports SET status = 'dismissed', resolved_by = $2::uuid, resolved_at = $3
				WHERE target_type = 'flop_fix' AND target_id = $1::uuid AND status = 'open'
			`, targetID, admin.ID, now)
		case "reject":
			newStatus = StatusRejected
			_, err = tx.Exec(ctx, `UPDATE flop_doctor_fixes SET status = 'rejected' WHERE id = $1::uuid`, targetID)
			_, _ = tx.Exec(ctx, `
				UPDATE moderation_reports SET status = 'actioned', resolved_by = $2::uuid, resolved_at = $3
				WHERE target_type = 'flop_fix' AND target_id = $1::uuid AND status = 'open'
			`, targetID, admin.ID, now)
		case "hide":
			newStatus = StatusHiddenByReports
			_, err = tx.Exec(ctx, `UPDATE flop_doctor_fixes SET status = 'hidden_by_reports' WHERE id = $1::uuid`, targetID)
		}
		if err != nil {
			return "", err
		}
	}

	var reasonPtr *string
	if strings.TrimSpace(reason) != "" {
		r := strings.TrimSpace(reason)
		reasonPtr = &r
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO moderation_actions (admin_id, target_type, target_id, decision, reason, created_at)
		VALUES ($1::uuid, $2, $3::uuid, $4, $5, $6)
	`, admin.ID, tt, targetID, dec, reasonPtr, now); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return newStatus, nil
}