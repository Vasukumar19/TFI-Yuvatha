package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/scoring"
)

// --- STUDIO ADMIN ---

func (s *Service) ListStudioCreations(ctx context.Context, mode, status string) ([]StudioCreationAdmin, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT sc.id::text, sc.type, sc.title, sc.visibility, sc.status, u.handle, sc.vote_count, sc.report_count, sc.created_at
		FROM studio_creations sc
		JOIN users u ON u.id = sc.creator_id
		WHERE ($1 = '' OR sc.type = $1)
		  AND ($2 = '' OR sc.status = $2)
		ORDER BY sc.created_at DESC
		LIMIT 100
	`, strings.TrimSpace(mode), strings.TrimSpace(status))
	if err != nil {
		return nil, err
	}
	items := make([]StudioCreationAdmin, 0)
	for rows.Next() {
		var it StudioCreationAdmin
		if err := rows.Scan(&it.ID, &it.Type, &it.Title, &it.Visibility, &it.Status, &it.CreatorHandle, &it.VoteCount, &it.ReportCount, &it.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		it.Detail = map[string]any{}
		it.Comments = []StudioCommentAdmin{}
		items = append(items, it)
	}
	rows.Close()

	for i := range items {
		it := &items[i]
		switch it.Type {
		case "fan_court":
			var q, la, lb string
			var aa, ab *string
			if err := s.pool.QueryRow(ctx, `SELECT question, side_a_label, side_b_label, side_a_argument, side_b_argument FROM fan_court_cases WHERE creation_id = $1::uuid`, it.ID).Scan(&q, &la, &lb, &aa, &ab); err == nil {
				it.Detail = map[string]any{"question": q, "sideALabel": la, "sideBLabel": lb, "sideAArgument": aa, "sideBArgument": ab}
			}
		case "dialogue_situation":
			var p string
			if err := s.pool.QueryRow(ctx, `SELECT prompt_text FROM dialogue_situations WHERE creation_id = $1::uuid`, it.ID).Scan(&p); err == nil {
				it.Detail = map[string]any{"promptText": p}
			}
		case "flop_doctor":
			var f, p string
			if err := s.pool.QueryRow(ctx, `SELECT film_title, problem_text FROM flop_doctor_cases WHERE creation_id = $1::uuid`, it.ID).Scan(&f, &p); err == nil {
				it.Detail = map[string]any{"filmTitle": f, "problemText": p}
			}
		case "multiverse":
			var fp, r, o1, o2 string
			var o3, df *string
			if err := s.pool.QueryRow(ctx, `SELECT film_prompt, role_to_swap, option_1, option_2, option_3, defense_line FROM multiverse_polls WHERE creation_id = $1::uuid`, it.ID).Scan(&fp, &r, &o1, &o2, &o3, &df); err == nil {
				it.Detail = map[string]any{"filmPrompt": fp, "roleToSwap": r, "option1": o1, "option2": o2, "option3": o3, "defenseLine": df}
			}
		case "dream_cast":
			var ft string
			var tc int
			var tags []string
			if err := s.pool.QueryRow(ctx, `SELECT film_title, total_coins, COALESCE(genre_tags, ARRAY[]::text[]) FROM dream_casts WHERE creation_id = $1::uuid`, it.ID).Scan(&ft, &tc, &tags); err == nil {
				it.Detail = map[string]any{"filmTitle": ft, "totalCoins": tc, "genreTags": tags}
			}
		case "release_clash":
			var os string
			var ws *string
			if err := s.pool.QueryRow(ctx, `SELECT opponent_status, winner_side FROM release_clashes WHERE creation_id = $1::uuid`, it.ID).Scan(&os, &ws); err == nil {
				it.Detail = map[string]any{"opponentStatus": os, "winnerSide": ws}
			}
		}

		cRows, cErr := s.pool.Query(ctx, `
			SELECT c.id::text, c.chip_key, u.handle, c.hidden, c.created_at
			FROM one_tap_comments c JOIN users u ON u.id = c.user_id
			WHERE c.creation_id = $1::uuid
			ORDER BY c.created_at DESC LIMIT 30
		`, it.ID)
		if cErr == nil {
			for cRows.Next() {
				var cm StudioCommentAdmin
				if sErr := cRows.Scan(&cm.ID, &cm.ChipKey, &cm.Handle, &cm.Hidden, &cm.CreatedAt); sErr == nil {
					it.Comments = append(it.Comments, cm)
				}
			}
			cRows.Close()
		}
	}
	return items, nil
}

type StudioEditInput struct {
	Title         string `json:"title"`
	PromptText    string `json:"promptText"`
	FilmTitle     string `json:"filmTitle"`
	ProblemText   string `json:"problemText"`
	SideALabel    string `json:"sideALabel"`
	SideBLabel    string `json:"sideBLabel"`
	SideAArgument string `json:"sideAArgument"`
	SideBArgument string `json:"sideBArgument"`
	Option1       string `json:"option1"`
	Option2       string `json:"option2"`
	Option3       string `json:"option3"`
	DefenseLine   string `json:"defenseLine"`
	Reason        string `json:"reason"`
}

func (s *Service) UpdateStudioCreation(ctx context.Context, adm *auth.User, id string, in StudioEditInput) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var cType, oldTitle string
	if err := tx.QueryRow(ctx, `SELECT type, title FROM studio_creations WHERE id = $1::uuid FOR UPDATE`, id).Scan(&cType, &oldTitle); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	newTitle := strings.TrimSpace(in.Title)
	if newTitle == "" {
		newTitle = oldTitle
	}
	if _, err := tx.Exec(ctx, `UPDATE studio_creations SET title = $2 WHERE id = $1::uuid`, id, newTitle); err != nil {
		return err
	}
	switch cType {
	case "dialogue_situation":
		if p := strings.TrimSpace(in.PromptText); p != "" {
			if _, err := tx.Exec(ctx, `UPDATE dialogue_situations SET prompt_text = $2 WHERE creation_id = $1::uuid`, id, p); err != nil {
				return err
			}
			_, _ = tx.Exec(ctx, `UPDATE studio_creations SET title = $2 WHERE id = $1::uuid`, id, p)
		}
	case "fan_court":
		_, err = tx.Exec(ctx, `
			UPDATE fan_court_cases
			SET question = COALESCE(NULLIF($2, ''), question),
			    side_a_label = COALESCE(NULLIF($3, ''), side_a_label),
			    side_b_label = COALESCE(NULLIF($4, ''), side_b_label),
			    side_a_argument = COALESCE(NULLIF($5, ''), side_a_argument),
			    side_b_argument = COALESCE(NULLIF($6, ''), side_b_argument)
			WHERE creation_id = $1::uuid
		`, id, strings.TrimSpace(in.Title), strings.TrimSpace(in.SideALabel), strings.TrimSpace(in.SideBLabel), strings.TrimSpace(in.SideAArgument), strings.TrimSpace(in.SideBArgument))
		if err != nil {
			return err
		}
	case "flop_doctor":
		_, err = tx.Exec(ctx, `
			UPDATE flop_doctor_cases
			SET film_title = COALESCE(NULLIF($2, ''), film_title),
			    problem_text = COALESCE(NULLIF($3, ''), problem_text)
			WHERE creation_id = $1::uuid
		`, id, strings.TrimSpace(in.FilmTitle), strings.TrimSpace(in.ProblemText))
		if err != nil {
			return err
		}
	case "multiverse":
		var o3 *string
		if v := strings.TrimSpace(in.Option3); v != "" {
			o3 = &v
		}
		var df *string
		if v := strings.TrimSpace(in.DefenseLine); v != "" {
			df = &v
		}
		_, err = tx.Exec(ctx, `
			UPDATE multiverse_polls
			SET film_prompt = COALESCE(NULLIF($2, ''), film_prompt),
			    option_1 = COALESCE(NULLIF($3, ''), option_1),
			    option_2 = COALESCE(NULLIF($4, ''), option_2),
			    option_3 = $5,
			    defense_line = $6
			WHERE creation_id = $1::uuid
		`, id, strings.TrimSpace(in.Title), strings.TrimSpace(in.Option1), strings.TrimSpace(in.Option2), o3, df)
		if err != nil {
			return err
		}
	}
	if err := writeAuditTx(ctx, tx, adm, "studio.edit", "studio_creation", id, map[string]any{"title": oldTitle}, in, in.Reason); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) SetStudioCreationStatus(ctx context.Context, adm *auth.User, id, status, reason string) error {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "published" && status != "hidden_by_reports" && status != "rejected" && status != "closed" {
		return &ValidationError{Message: "Invalid status."}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM studio_creations WHERE id = $1::uuid FOR UPDATE`, id).Scan(&oldStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE studio_creations SET status = $2 WHERE id = $1::uuid`, id, status); err != nil {
		return err
	}
	if err := writeAuditTx(ctx, tx, adm, "studio.status", "studio_creation", id, map[string]any{"status": oldStatus}, map[string]any{"status": status}, reason); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) SetCommentHidden(ctx context.Context, adm *auth.User, id string, hidden bool, reason string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldHidden bool
	if err := tx.QueryRow(ctx, `SELECT hidden FROM one_tap_comments WHERE id = $1::uuid FOR UPDATE`, id).Scan(&oldHidden); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE one_tap_comments SET hidden = $2 WHERE id = $1::uuid`, id, hidden); err != nil {
		return err
	}
	if err := writeAuditTx(ctx, tx, adm, "studio.comment_hide", "comment", id, map[string]any{"hidden": oldHidden}, map[string]any{"hidden": hidden}, reason); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// --- USERS & LEDGER ADJUSTMENTS ---

func (s *Service) ListUsers(ctx context.Context, search string) ([]UserAdminItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			u.id::text, u.handle, u.account_type, u.role, u.status, u.xp,
			COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_player_rank = TRUE), 0) AS battle_pts,
			COALESCE(SUM(sl.points) FILTER (WHERE sl.counts_for_studio_rank = TRUE), 0) AS studio_pts,
			COALESCE(h.name, '-'), u.created_at
		FROM users u
		LEFT JOIN heroes h ON h.id = u.selected_hero_id
		LEFT JOIN score_ledger sl ON sl.user_id = u.id
		WHERE ($1 = '' OR LOWER(u.handle) LIKE '%' || LOWER($1) || '%')
		GROUP BY u.id, h.name
		ORDER BY u.created_at DESC
		LIMIT 100
	`, strings.TrimSpace(search))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]UserAdminItem, 0)
	for rows.Next() {
		var u UserAdminItem
		if err := rows.Scan(&u.ID, &u.Handle, &u.AccountType, &u.Role, &u.Status, &u.XP, &u.BattlePoints, &u.StudioPoints, &u.HeroName, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Service) SetUserStatus(ctx context.Context, adm *auth.User, userID, status, reason string) error {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "active" && status != "suspended" {
		return &ValidationError{Message: "Status must be active or suspended."}
	}
	if userID == adm.ID && status == "suspended" {
		return ErrSelfSuspend
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldStatus, handle string
	if err := tx.QueryRow(ctx, `SELECT handle, status FROM users WHERE id = $1::uuid FOR UPDATE`, userID).Scan(&handle, &oldStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET status = $2, updated_at = NOW() WHERE id = $1::uuid`, userID, status); err != nil {
		return err
	}
	if status == "suspended" {
		_, _ = tx.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1::uuid AND revoked_at IS NULL`, userID)
	}
	act := "user.restore"
	if status == "suspended" {
		act = "user.suspend"
	}
	if err := writeAuditTx(ctx, tx, adm, act, "user", userID, map[string]any{"handle": handle, "status": oldStatus}, map[string]any{"handle": handle, "status": status}, reason); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// AddLedgerAdjustment appends a new correction row in score_ledger with mandatory reason. Never edits/deletes existing entries.
func (s *Service) AddLedgerAdjustment(ctx context.Context, adm *auth.User, userID string, points int, target, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return &ValidationError{Message: "A reason is required for ledger corrections."}
	}
	if points == 0 || points < -10000 || points > 10000 {
		return &ValidationError{Message: "Points must be non-zero between -10000 and 10000."}
	}
	target = strings.ToLower(strings.TrimSpace(target))
	if target != "studio" && target != "battle" {
		return &ValidationError{Message: "Target must be studio or battle."}
	}
	now := time.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var heroID *string
	var handle string
	if err := tx.QueryRow(ctx, `SELECT handle, selected_hero_id::text FROM users WHERE id = $1::uuid`, userID).Scan(&handle, &heroID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if heroID == nil || *heroID == "" {
		return &ValidationError{Message: "User has no selected hero."}
	}
	isStudio := target == "studio"
	isBattle := target == "battle"
	key := fmt.Sprintf("admin:adj:%s:%d", userID, now.UnixNano())
	if _, err := tx.Exec(ctx, `
		INSERT INTO score_ledger (
			idempotency_key, user_id, hero_id, source_type, points, reason,
			correct_count, answered_count,
			counts_for_war, counts_for_knowledge, counts_for_player_rank, counts_for_studio_rank,
			ist_week_start, ist_day, created_at
		) VALUES (
			$1, $2::uuid, $3::uuid, 'admin_adjustment', $4, $5,
			0, 0,
			$6, FALSE, $6, $7,
			$8::date, $9::date, $10
		)
	`, key, userID, *heroID, points, reason, isBattle, isStudio, scoring.ISTWeekStartString(now), scoring.ISTDayString(now), now); err != nil {
		return err
	}
	if err := writeAuditTx(ctx, tx, adm, "ledger.adjustment", "score_ledger", key, nil, map[string]any{"userId": userID, "handle": handle, "points": points, "target": target}, reason); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// --- DIALOGUES ---

func (s *Service) ListDialogues(ctx context.Context) ([]DialogueAdminItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT key, text_value, movie, description, updated_at
		FROM app_dialogues
		ORDER BY key ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DialogueAdminItem, 0, 40)
	for rows.Next() {
		var d DialogueAdminItem
		if err := rows.Scan(&d.Key, &d.Text, &d.Movie, &d.Description, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Service) UpdateDialogue(ctx context.Context, adm *auth.User, key, text string, movie *string, reason string) (*DialogueAdminItem, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 160 {
		return nil, &ValidationError{Message: "Dialogue text must be 1-160 characters."}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldD DialogueAdminItem
	err = tx.QueryRow(ctx, `
		SELECT key, text_value, movie, description, updated_at
		FROM app_dialogues WHERE key = $1 FOR UPDATE
	`, key).Scan(&oldD.Key, &oldD.Text, &oldD.Movie, &oldD.Description, &oldD.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var moviePtr *string
	if movie != nil && strings.TrimSpace(*movie) != "" {
		m := strings.TrimSpace(*movie)
		moviePtr = &m
	}
	var newD DialogueAdminItem
	if err := tx.QueryRow(ctx, `
		UPDATE app_dialogues SET text_value = $2, movie = $3, updated_by = $4::uuid, updated_at = NOW()
		WHERE key = $1
		RETURNING key, text_value, movie, description, updated_at
	`, key, text, moviePtr, adm.ID).Scan(&newD.Key, &newD.Text, &newD.Movie, &newD.Description, &newD.UpdatedAt); err != nil {
		return nil, err
	}
	if err := writeAuditTx(ctx, tx, adm, "dialogue.update", "dialogue", key, oldD, newD, reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &newD, nil
}