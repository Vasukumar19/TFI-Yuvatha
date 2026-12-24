package admin

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
)

var (
	AllowedFeedbackCategories = []string{"bug", "idea", "question_fix", "other"}
	AllowedFeedbackStatuses   = []string{"new", "read", "done", "dismissed"}
)

func (s *Service) SubmitFeedback(ctx context.Context, u *auth.User, category, message, pagePath string) (*FeedbackItem, error) {
	cat := strings.ToLower(strings.TrimSpace(category))
	if !slices.Contains(AllowedFeedbackCategories, cat) {
		return nil, &ValidationError{Message: "Category must be bug, idea, question_fix, or other."}
	}
	msg := strings.TrimSpace(message)
	n := utf8.RuneCountInString(msg)
	if n < 3 || n > 400 {
		return nil, &ValidationError{Message: "Message must be 3-400 characters."}
	}
	if s.filter != nil {
		if res := s.filter.Check(msg); !res.Allowed {
			return nil, ErrSafetyBlocked
		}
	}
	var pathPtr *string
	pp := strings.TrimSpace(pagePath)
	if pp != "" && strings.HasPrefix(pp, "/") {
		if utf8.RuneCountInString(pp) > 120 {
			pp = string([]rune(pp)[:120])
		}
		pathPtr = &pp
	}

	var it FeedbackItem
	err := s.pool.QueryRow(ctx, `
		INSERT INTO user_feedback (user_id, category, message, page_path)
		VALUES ($1::uuid, $2, $3, $4)
		RETURNING id::text, category, message, page_path, status, admin_note, created_at, updated_at
	`, u.ID, cat, msg, pathPtr).Scan(
		&it.ID, &it.Category, &it.Message, &it.PagePath, &it.Status, &it.AdminNote, &it.CreatedAt, &it.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	it.UserHandle = u.Handle
	it.AccountType = u.AccountType
	return &it, nil
}

func (s *Service) ListFeedback(ctx context.Context, statusFilter string, limit int) ([]FeedbackItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	st := strings.ToLower(strings.TrimSpace(statusFilter))
	if st != "" && !slices.Contains(AllowedFeedbackStatuses, st) {
		return nil, &ValidationError{Message: "Invalid feedback status filter."}
	}
	rows, err := s.pool.Query(ctx, `
		SELECT
			f.id::text,
			COALESCE(u.handle, 'Deleted user'),
			COALESCE(u.account_type, 'deleted'),
			f.category,
			f.message,
			f.page_path,
			f.status,
			f.admin_note,
			f.created_at,
			f.updated_at
		FROM user_feedback f
		LEFT JOIN users u ON u.id = f.user_id
		WHERE ($1 = '' OR f.status = $1)
		ORDER BY f.created_at DESC
		LIMIT $2
	`, st, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []FeedbackItem{}
	for rows.Next() {
		var it FeedbackItem
		if err := rows.Scan(
			&it.ID, &it.UserHandle, &it.AccountType, &it.Category, &it.Message,
			&it.PagePath, &it.Status, &it.AdminNote, &it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Service) UpdateFeedback(ctx context.Context, adm *auth.User, id, status string, adminNote *string) (*FeedbackItem, error) {
	st := strings.ToLower(strings.TrimSpace(status))
	if !slices.Contains(AllowedFeedbackStatuses, st) {
		return nil, &ValidationError{Message: "Status must be new, read, done, or dismissed."}
	}
	var notePtr *string
	if adminNote != nil {
		nt := strings.TrimSpace(*adminNote)
		if utf8.RuneCountInString(nt) > 300 {
			return nil, &ValidationError{Message: "Admin note max 300 characters."}
		}
		if nt != "" {
			notePtr = &nt
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldStatus string
	var oldNote *string
	err = tx.QueryRow(ctx, `
		SELECT status, admin_note FROM user_feedback WHERE id::text = $1 FOR UPDATE
	`, id).Scan(&oldStatus, &oldNote)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var it FeedbackItem
	err = tx.QueryRow(ctx, `
		UPDATE user_feedback
		SET status = $2,
		    admin_note = CASE WHEN $3 THEN $4 ELSE admin_note END,
		    updated_at = NOW()
		WHERE id::text = $1
		RETURNING id::text, category, message, page_path, status, admin_note, created_at, updated_at
	`, id, st, adminNote != nil, notePtr).Scan(
		&it.ID, &it.Category, &it.Message, &it.PagePath, &it.Status, &it.AdminNote, &it.CreatedAt, &it.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	_ = tx.QueryRow(ctx, `
		SELECT COALESCE(u.handle, 'Deleted user'), COALESCE(u.account_type, 'deleted')
		FROM user_feedback f
		LEFT JOIN users u ON u.id = f.user_id
		WHERE f.id::text = $1
	`, id).Scan(&it.UserHandle, &it.AccountType)

	reason := ""
	if notePtr != nil {
		reason = *notePtr
	}
	if err := writeAuditTx(ctx, tx, adm, "feedback_update", "feedback", id,
		map[string]any{"status": oldStatus, "adminNote": oldNote},
		map[string]any{"status": it.Status, "adminNote": it.AdminNote},
		reason,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &it, nil
}