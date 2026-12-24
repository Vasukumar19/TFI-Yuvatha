package admin

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tfi-yuvatha/backend/internal/auth"
)

var (
	AllowedBuzzStatuses = []string{"pending", "approved", "hidden", "rejected"}
	AllowedBuzzVotes    = []string{"interested", "not_interested", "none"}
)

func normalizeBuzzTitle(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(s))), " ")
}

func (s *Service) checkBuzzText(vals ...string) error {
	if s.filter == nil {
		return nil
	}
	for _, v := range vals {
		t := strings.TrimSpace(v)
		if t == "" {
			continue
		}
		if res := s.filter.Check(t); !res.Allowed {
			return ErrSafetyBlocked
		}
	}
	return nil
}

func (s *Service) ListMovieBuzz(ctx context.Context, viewerID, sortMode string, includeAll bool) ([]MovieBuzzItem, error) {
	orderClause := "(m.interested_count - m.not_interested_count) DESC, m.interested_count DESC, m.created_at DESC"
	if strings.ToLower(strings.TrimSpace(sortMode)) == "newest" {
		orderClause = "COALESCE(m.approved_at, m.created_at) DESC, m.created_at DESC"
	}
	statusFilter := "WHERE m.status = 'approved'"
	if includeAll {
		statusFilter = ""
	}
	rows, err := s.pool.Query(ctx, `
		SELECT
			m.id::text, m.title, m.release_label, m.lead_tag, m.pitch,
			COALESCE(u.handle, 'TFI Fan'), m.status, m.interested_count, m.not_interested_count,
			(m.interested_count - m.not_interested_count) AS net_score,
			COALESCE(v.vote, '') AS my_vote, m.created_at, m.approved_at
		FROM movie_buzz m
		LEFT JOIN users u ON u.id = m.submitted_by
		LEFT JOIN movie_buzz_votes v ON v.movie_id = m.id AND v.user_id::text = $1
		`+statusFilter+`
		ORDER BY `+orderClause+`
		LIMIT 100
	`, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []MovieBuzzItem{}
	for rows.Next() {
		var it MovieBuzzItem
		if err := rows.Scan(
			&it.ID, &it.Title, &it.ReleaseLabel, &it.LeadTag, &it.Pitch,
			&it.SubmittedBy, &it.Status, &it.InterestedCount, &it.NotInterestedCount,
			&it.NetScore, &it.MyVote, &it.CreatedAt, &it.ApprovedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// GetMovieBuzz fetches a single approved Movie Buzz item for share links and OG previews.
func (s *Service) GetMovieBuzz(ctx context.Context, viewerID, movieID string) (*MovieBuzzItem, error) {
	id := strings.TrimSpace(movieID)
	if id == "" || len(id) > 64 {
		return nil, ErrNotFound
	}
	var it MovieBuzzItem
	err := s.pool.QueryRow(ctx, `
		SELECT
			m.id::text, m.title, m.release_label, m.lead_tag, m.pitch,
			COALESCE(u.handle, 'TFI Fan'), m.status, m.interested_count, m.not_interested_count,
			(m.interested_count - m.not_interested_count) AS net_score,
			COALESCE(v.vote, '') AS my_vote, m.created_at, m.approved_at
		FROM movie_buzz m
		LEFT JOIN users u ON u.id = m.submitted_by
		LEFT JOIN movie_buzz_votes v ON v.movie_id = m.id AND v.user_id::text = $1
		WHERE m.id::text = $2 AND m.status = 'approved'
	`, viewerID, id).Scan(
		&it.ID, &it.Title, &it.ReleaseLabel, &it.LeadTag, &it.Pitch,
		&it.SubmittedBy, &it.Status, &it.InterestedCount, &it.NotInterestedCount,
		&it.NetScore, &it.MyVote, &it.CreatedAt, &it.ApprovedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &it, nil
}

type SubmitBuzzInput struct {
	Title        string
	ReleaseLabel string
	LeadTag      string
	Pitch        string
}

func (s *Service) SubmitMovieBuzz(ctx context.Context, u *auth.User, in SubmitBuzzInput) (*MovieBuzzItem, error) {
	title := strings.TrimSpace(in.Title)
	rel := strings.TrimSpace(in.ReleaseLabel)
	lead := strings.TrimSpace(in.LeadTag)
	pitch := strings.TrimSpace(in.Pitch)

	if n := utf8.RuneCountInString(title); n < 2 || n > 60 {
		return nil, &ValidationError{Message: "Movie title must be 2-60 characters."}
	}
	if n := utf8.RuneCountInString(rel); n < 1 || n > 30 {
		return nil, &ValidationError{Message: "Release window must be 1-30 characters (e.g. Summer 2027 or TBA)."}
	}
	if utf8.RuneCountInString(lead) > 50 {
		return nil, &ValidationError{Message: "Cast / director tag max 50 characters."}
	}
	if utf8.RuneCountInString(pitch) > 140 {
		return nil, &ValidationError{Message: "Pitch max 140 characters."}
	}
	lp := strings.ToLower(pitch)
	if strings.Contains(lp, "http://") || strings.Contains(lp, "https://") || strings.Contains(lp, "www.") {
		return nil, &ValidationError{Message: "Links are not allowed in movie buzz pitches."}
	}
	if err := s.checkBuzzText(title, rel, lead, pitch); err != nil {
		return nil, err
	}

	var leadPtr, pitchPtr *string
	if lead != "" {
		leadPtr = &lead
	}
	if pitch != "" {
		pitchPtr = &pitch
	}
	status := "pending"
	if u.Role == "admin" {
		status = "approved"
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var it MovieBuzzItem
	err = tx.QueryRow(ctx, `
		INSERT INTO movie_buzz (title, title_norm, release_label, lead_tag, pitch, submitted_by, status, approved_at)
		VALUES ($1, $2, $3, $4, $5, $6::uuid, $7, CASE WHEN $7 = 'approved' THEN NOW() ELSE NULL END)
		RETURNING id::text, title, release_label, lead_tag, pitch, status, interested_count, not_interested_count, (interested_count - not_interested_count), created_at, approved_at
	`, title, normalizeBuzzTitle(title), rel, leadPtr, pitchPtr, u.ID, status).Scan(
		&it.ID, &it.Title, &it.ReleaseLabel, &it.LeadTag, &it.Pitch, &it.Status,
		&it.InterestedCount, &it.NotInterestedCount, &it.NetScore, &it.CreatedAt, &it.ApprovedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	it.SubmittedBy = u.Handle
	if u.Role == "admin" {
		if err := writeAuditTx(ctx, tx, u, "buzz_create", "movie_buzz", it.ID, nil, map[string]any{"title": it.Title, "status": it.Status}, ""); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &it, nil
}

func (s *Service) VoteMovieBuzz(ctx context.Context, u *auth.User, movieID, vote string) (*MovieBuzzItem, error) {
	v := strings.ToLower(strings.TrimSpace(vote))
	if !slices.Contains(AllowedBuzzVotes, v) {
		return nil, &ValidationError{Message: "Vote must be interested, not_interested, or none."}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM movie_buzz WHERE id::text = $1 FOR UPDATE`, movieID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if status != "approved" {
		return nil, ErrNotFound
	}
	if v == "none" {
		_, err = tx.Exec(ctx, `DELETE FROM movie_buzz_votes WHERE movie_id::text = $1 AND user_id = $2::uuid`, movieID, u.ID)
	} else {
		_, err = tx.Exec(ctx, `
			INSERT INTO movie_buzz_votes (movie_id, user_id, vote, updated_at)
			VALUES ($1::uuid, $2::uuid, $3, NOW())
			ON CONFLICT (movie_id, user_id)
			DO UPDATE SET vote = EXCLUDED.vote, updated_at = NOW()
		`, movieID, u.ID, v)
	}
	if err != nil {
		return nil, err
	}

	var it MovieBuzzItem
	err = tx.QueryRow(ctx, `
		UPDATE movie_buzz m
		SET interested_count     = (SELECT COUNT(*)::int FROM movie_buzz_votes WHERE movie_id = m.id AND vote = 'interested'),
		    not_interested_count = (SELECT COUNT(*)::int FROM movie_buzz_votes WHERE movie_id = m.id AND vote = 'not_interested'),
		    updated_at           = NOW()
		WHERE m.id::text = $1
		RETURNING m.id::text, m.title, m.release_label, m.lead_tag, m.pitch, m.status,
		          m.interested_count, m.not_interested_count,
		          (m.interested_count - m.not_interested_count), m.created_at, m.approved_at
	`, movieID).Scan(
		&it.ID, &it.Title, &it.ReleaseLabel, &it.LeadTag, &it.Pitch, &it.Status,
		&it.InterestedCount, &it.NotInterestedCount, &it.NetScore, &it.CreatedAt, &it.ApprovedAt,
	)
	if err != nil {
		return nil, err
	}
	if v != "none" {
		it.MyVote = v
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &it, nil
}

func (s *Service) AdminUpdateMovieBuzzStatus(ctx context.Context, adm *auth.User, movieID, status, reason string) (*MovieBuzzItem, error) {
	st := strings.ToLower(strings.TrimSpace(status))
	if !slices.Contains(AllowedBuzzStatuses, st) {
		return nil, &ValidationError{Message: "Status must be pending, approved, hidden, or rejected."}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldStatus, oldTitle string
	if err := tx.QueryRow(ctx, `SELECT status, title FROM movie_buzz WHERE id::text = $1 FOR UPDATE`, movieID).Scan(&oldStatus, &oldTitle); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var it MovieBuzzItem
	err = tx.QueryRow(ctx, `
		UPDATE movie_buzz
		SET status      = $2,
		    approved_at = CASE WHEN $2 = 'approved' AND approved_at IS NULL THEN NOW() ELSE approved_at END,
		    updated_at  = NOW()
		WHERE id::text = $1
		RETURNING id::text, title, release_label, lead_tag, pitch, status,
		          interested_count, not_interested_count,
		          (interested_count - not_interested_count), created_at, approved_at
	`, movieID, st).Scan(
		&it.ID, &it.Title, &it.ReleaseLabel, &it.LeadTag, &it.Pitch, &it.Status,
		&it.InterestedCount, &it.NotInterestedCount, &it.NetScore, &it.CreatedAt, &it.ApprovedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = tx.QueryRow(ctx, `
		SELECT COALESCE(u.handle, 'TFI Fan')
		FROM movie_buzz m LEFT JOIN users u ON u.id = m.submitted_by
		WHERE m.id::text = $1
	`, movieID).Scan(&it.SubmittedBy)

	if err := writeAuditTx(ctx, tx, adm, "buzz_status", "movie_buzz", movieID,
		map[string]any{"title": oldTitle, "status": oldStatus},
		map[string]any{"title": it.Title, "status": it.Status},
		reason,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &it, nil
}
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
