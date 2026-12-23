package studio

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
)

type CreateFanCourtInput struct {
	Question             string `json:"question"`
	SideALabel           string `json:"sideALabel"`
	SideBLabel           string `json:"sideBLabel"`
	SideAArgument        string `json:"sideAArgument"`
	SideBArgument        string `json:"sideBArgument"`
	InviteFriendForSideB bool   `json:"inviteFriendForSideB"`
	Visibility           string `json:"visibility"`
}

func (s *Service) CreateFanCourt(ctx context.Context, u *auth.User, in CreateFanCourtInput) (*CreationView, error) {
	vis, err := checkVisibilityForCreate(u, in.Visibility)
	if err != nil {
		return nil, err
	}
	q, err := trimAndCheckLen(in.Question, "question", 3, 120)
	if err != nil {
		return nil, err
	}
	la, err := trimAndCheckLen(in.SideALabel, "sideALabel", 1, 32)
	if err != nil {
		return nil, err
	}
	lb, err := trimAndCheckLen(in.SideBLabel, "sideBLabel", 1, 32)
	if err != nil {
		return nil, err
	}
	argA, err := trimAndCheckLen(in.SideAArgument, "sideAArgument", 1, 240)
	if err != nil {
		return nil, err
	}
	argB := strings.TrimSpace(in.SideBArgument)
	if !in.InviteFriendForSideB {
		argB, err = trimAndCheckLen(argB, "sideBArgument", 1, 240)
		if err != nil {
			return nil, err
		}
	} else if utf8.RuneCountInString(argB) > 240 {
		return nil, &ValidationError{Field: "sideBArgument", Message: "sideBArgument max 240 characters."}
	}

	if err := s.checkFields(map[string]string{
		"question": q, "sideALabel": la, "sideBLabel": lb,
		"sideAArgument": argA, "sideBArgument": argB,
	}); err != nil {
		return nil, err
	}

	now := s.clock.Now().UTC()
	status := StatusInReview
	var opensAt, closesAt, publishedAt *time.Time
	var inviteCode *string
	var inviteExp *time.Time
	var sideBArgPtr, sideBLawyerPtr *string

	if in.InviteFriendForSideB {
		status = StatusAwaitingOpponent
		code, err := randCode8()
		if err != nil {
			return nil, err
		}
		exp := now.Add(FanCourtDuration)
		inviteCode = &code
		inviteExp = &exp
	} else {
		sideBArgPtr = &argB
		sideBLawyerPtr = &u.ID
		if vis == VisFriends {
			status = StatusPublished
			op := now
			cl := now.Add(FanCourtDuration)
			opensAt = &op
			closesAt = &cl
			publishedAt = &op
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO studio_creations (type, creator_id, title, visibility, status, opens_at, closes_at, published_at, created_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id::text
	`, TypeFanCourt, u.ID, q, vis, status, opensAt, closesAt, publishedAt, now).Scan(&id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO fan_court_cases (
			creation_id, question, side_a_label, side_b_label,
			side_a_argument, side_b_argument, side_a_lawyer_id, side_b_lawyer_id,
			side_b_invite_code, side_b_invite_expires_at
		) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::uuid, $8::uuid, $9, $10)
	`, id, q, la, lb, argA, sideBArgPtr, u.ID, sideBLawyerPtr, inviteCode, inviteExp); err != nil {
		return nil, err
	}
	if status == StatusPublished {
		if _, err := awardCreationPointsTx(ctx, tx, u.ID, id, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCreation(ctx, id, u, true)
}

func (s *Service) SubmitFanCourtSideB(ctx context.Context, u *auth.User, creationID, sideBArg, inviteCode string) (*CreationView, error) {
	argB, err := trimAndCheckLen(sideBArg, "sideBArgument", 1, 240)
	if err != nil {
		return nil, err
	}
	if err := s.checkFields(map[string]string{"sideBArgument": argB}); err != nil {
		return nil, err
	}
	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var creatorID, vis, status string
	var storedCode *string
	var exp *time.Time
	err = tx.QueryRow(ctx, `
		SELECT sc.creator_id::text, sc.visibility, sc.status, fc.side_b_invite_code, fc.side_b_invite_expires_at
		FROM studio_creations sc
		JOIN fan_court_cases fc ON fc.creation_id = sc.id
		WHERE sc.id = $1::uuid AND sc.type = 'fan_court'
		FOR UPDATE
	`, creationID).Scan(&creatorID, &vis, &status, &storedCode, &exp)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if creatorID == u.ID {
		return nil, ErrSelfAction
	}
	if status != StatusAwaitingOpponent {
		return nil, ErrInvalidState
	}
	if exp != nil && !now.Before(*exp) {
		return nil, ErrInviteExpired
	}
	okCode := storedCode != nil && inviteCode != "" && strings.EqualFold(strings.TrimSpace(*storedCode), strings.TrimSpace(inviteCode))
	if !okCode {
		friend, _ := AreFriends(ctx, tx, u.ID, creatorID)
		if !friend {
			return nil, ErrFriendsOnly
		}
	}

	newStatus := StatusInReview
	var opensAt, closesAt, publishedAt *time.Time
	if vis == VisFriends {
		newStatus = StatusPublished
		op := now
		cl := now.Add(FanCourtDuration)
		opensAt = &op
		closesAt = &cl
		publishedAt = &op
	}
	if _, err := tx.Exec(ctx, `
		UPDATE fan_court_cases
		SET side_b_argument = $2, side_b_lawyer_id = $3::uuid, side_b_invite_code = NULL
		WHERE creation_id = $1::uuid
	`, creationID, argB, u.ID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE studio_creations
		SET status = $2, opens_at = $3, closes_at = $4, published_at = $5
		WHERE id = $1::uuid
	`, creationID, newStatus, opensAt, closesAt, publishedAt); err != nil {
		return nil, err
	}
	if newStatus == StatusPublished {
		if _, err := awardCreationPointsTx(ctx, tx, creatorID, creationID, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCreation(ctx, creationID, u, true)
}

type CreateMultiverseInput struct {
	FilmPrompt  string   `json:"filmPrompt"`
	RoleToSwap  string   `json:"roleToSwap"`
	Options     []string `json:"options"`
	DefenseLine string   `json:"defenseLine"`
	Visibility  string   `json:"visibility"`
}

func (s *Service) CreateMultiverse(ctx context.Context, u *auth.User, in CreateMultiverseInput) (*CreationView, error) {
	vis, err := checkVisibilityForCreate(u, in.Visibility)
	if err != nil {
		return nil, err
	}
	prompt, err := trimAndCheckLen(in.FilmPrompt, "filmPrompt", 3, 120)
	if err != nil {
		return nil, err
	}
	role := strings.ToUpper(strings.TrimSpace(in.RoleToSwap))
	if !contains(AllowedMultiverseRoles, role) {
		return nil, &ValidationError{Field: "roleToSwap", Message: "Role must be HERO, VILLAIN, HEROINE, or DIRECTOR."}
	}
	cleanOpts := make([]string, 0, 3)
	seen := map[string]bool{}
	for _, raw := range in.Options {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		if utf8.RuneCountInString(t) > 40 {
			return nil, &ValidationError{Field: "options", Message: "Each actor option max 40 characters."}
		}
		low := strings.ToLower(t)
		if seen[low] {
			return nil, &ValidationError{Field: "options", Message: "Actor options must be distinct."}
		}
		seen[low] = true
		cleanOpts = append(cleanOpts, t)
	}
	if len(cleanOpts) < 2 || len(cleanOpts) > 3 {
		return nil, &ValidationError{Field: "options", Message: "Provide 2 or 3 actor options."}
	}
	def := strings.TrimSpace(in.DefenseLine)
	if utf8.RuneCountInString(def) > 80 {
		return nil, &ValidationError{Field: "defenseLine", Message: "Defense line max 80 characters."}
	}
	var opt3Ptr, defPtr *string
	if len(cleanOpts) == 3 {
		opt3Ptr = &cleanOpts[2]
	}
	if def != "" {
		defPtr = &def
	}
	fields := map[string]string{
		"filmPrompt": prompt, "option1": cleanOpts[0], "option2": cleanOpts[1], "defenseLine": def,
	}
	if opt3Ptr != nil {
		fields["option3"] = *opt3Ptr
	}
	if err := s.checkFields(fields); err != nil {
		return nil, err
	}

	now := s.clock.Now().UTC()
	status := StatusInReview
	var publishedAt *time.Time
	if vis == VisFriends {
		status = StatusPublished
		publishedAt = &now
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO studio_creations (type, creator_id, title, visibility, status, published_at, created_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7)
		RETURNING id::text
	`, TypeMultiverse, u.ID, prompt, vis, status, publishedAt, now).Scan(&id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO multiverse_polls (creation_id, film_prompt, role_to_swap, option_1, option_2, option_3, defense_line)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
	`, id, prompt, role, cleanOpts[0], cleanOpts[1], opt3Ptr, defPtr); err != nil {
		return nil, err
	}
	if status == StatusPublished {
		if _, err := awardCreationPointsTx(ctx, tx, u.ID, id, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCreation(ctx, id, u, true)
}

func (s *Service) CreateDialogueSituation(ctx context.Context, u *auth.User, promptText, visibility string) (*CreationView, error) {
	vis, err := checkVisibilityForCreate(u, visibility)
	if err != nil {
		return nil, err
	}
	prompt, err := trimAndCheckLen(promptText, "promptText", 3, 90)
	if err != nil {
		return nil, err
	}
	if err := s.checkFields(map[string]string{"promptText": prompt}); err != nil {
		return nil, err
	}
	now := s.clock.Now().UTC()
	status := StatusInReview
	var publishedAt *time.Time
	if vis == VisFriends {
		status = StatusPublished
		publishedAt = &now
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO studio_creations (type, creator_id, title, visibility, status, published_at, created_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7)
		RETURNING id::text
	`, TypeDialogueSituation, u.ID, prompt, vis, status, publishedAt, now).Scan(&id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO dialogue_situations (creation_id, prompt_text) VALUES ($1::uuid, $2)`, id, prompt); err != nil {
		return nil, err
	}
	if status == StatusPublished {
		if _, err := awardCreationPointsTx(ctx, tx, u.ID, id, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCreation(ctx, id, u, true)
}

func (s *Service) SubmitDialogueEntry(ctx context.Context, u *auth.User, situationID, punchText string) (*DialogueEntryView, error) {
	punch, err := trimAndCheckLen(punchText, "punchText", 1, 80)
	if err != nil {
		return nil, err
	}
	if err := s.checkFields(map[string]string{"punchText": punch}); err != nil {
		return nil, err
	}
	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var creatorID, vis, status string
	err = tx.QueryRow(ctx, `
		SELECT creator_id::text, visibility, status
		FROM studio_creations WHERE id = $1::uuid AND type = 'dialogue_situation'
	`, situationID).Scan(&creatorID, &vis, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != StatusPublished {
		return nil, ErrNotPublished
	}
	if vis == VisFriends && creatorID != u.ID {
		friend, _ := AreFriends(ctx, tx, u.ID, creatorID)
		if !friend {
			return nil, ErrFriendsOnly
		}
	}
	entryStatus := StatusPublished
	if vis == VisEveryone {
		if u.AccountType != auth.AccountTypeSaved {
			return nil, ErrSavedAccountOnly
		}
		entryStatus = StatusInReview
	}

	var entryID string
	err = tx.QueryRow(ctx, `
		INSERT INTO dialogue_entries (situation_id, author_id, punch_text, status, created_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5)
		RETURNING id::text
	`, situationID, u.ID, punch, entryStatus, now).Scan(&entryID)
	if isUniqueViolation(err) {
		return nil, ErrDuplicateEntry
	}
	if err != nil {
		return nil, err
	}
	if entryStatus == StatusPublished {
		_ = autoPairEntriesTx(ctx, tx, situationID, now)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &DialogueEntryView{ID: entryID, PunchText: punch, Status: entryStatus, IsMine: true}, nil
}

func autoPairEntriesTx(ctx context.Context, tx pgx.Tx, situationID string, now time.Time) error {
	rows, err := tx.Query(ctx, `
		SELECT id::text FROM dialogue_entries
		WHERE situation_id = $1::uuid AND status = 'published'
		  AND id NOT IN (SELECT entry_a_id FROM dialogue_pairs WHERE situation_id = $1::uuid)
		  AND id NOT IN (SELECT entry_b_id FROM dialogue_pairs WHERE situation_id = $1::uuid)
		ORDER BY created_at ASC LIMIT 2
	`, situationID)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if scanErr := rows.Scan(&id); scanErr == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if len(ids) == 2 {
		_, err = tx.Exec(ctx, `
			INSERT INTO dialogue_pairs (situation_id, entry_a_id, entry_b_id, created_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4)
		`, situationID, ids[0], ids[1], now)
		return err
	}
	return nil
}

func (s *Service) CreateFlopDoctor(ctx context.Context, u *auth.User, filmTitle, problemText, visibility string) (*CreationView, error) {
	vis, err := checkVisibilityForCreate(u, visibility)
	if err != nil {
		return nil, err
	}
	film, err := trimAndCheckLen(filmTitle, "filmTitle", 1, 80)
	if err != nil {
		return nil, err
	}
	prob, err := trimAndCheckLen(problemText, "problemText", 3, 120)
	if err != nil {
		return nil, err
	}
	if err := s.checkFields(map[string]string{"filmTitle": film, "problemText": prob}); err != nil {
		return nil, err
	}
	now := s.clock.Now().UTC()
	status := StatusInReview
	var publishedAt *time.Time
	if vis == VisFriends {
		status = StatusPublished
		publishedAt = &now
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO studio_creations (type, creator_id, title, visibility, status, published_at, created_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7)
		RETURNING id::text
	`, TypeFlopDoctor, u.ID, film, vis, status, publishedAt, now).Scan(&id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO flop_doctor_cases (creation_id, film_title, problem_text) VALUES ($1::uuid, $2, $3)
	`, id, film, prob); err != nil {
		return nil, err
	}
	if status == StatusPublished {
		if _, err := awardCreationPointsTx(ctx, tx, u.ID, id, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCreation(ctx, id, u, true)
}

func (s *Service) SubmitFlopFix(ctx context.Context, u *auth.User, caseID, part, fixText string) (*FlopFixView, error) {
	part = strings.ToUpper(strings.TrimSpace(part))
	if !contains(AllowedFlopParts, part) {
		return nil, &ValidationError{Field: "part", Message: "Part must be SECOND_HALF, CLIMAX, VILLAIN, or SONGS."}
	}
	txt, err := trimAndCheckLen(fixText, "fixText", 3, 120)
	if err != nil {
		return nil, err
	}
	if err := s.checkFields(map[string]string{"fixText": txt}); err != nil {
		return nil, err
	}
	now := s.clock.Now().UTC()
	var creatorID, vis, status string
	err = s.pool.QueryRow(ctx, `
		SELECT creator_id::text, visibility, status
		FROM studio_creations WHERE id = $1::uuid AND type = 'flop_doctor'
	`, caseID).Scan(&creatorID, &vis, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != StatusPublished {
		return nil, ErrNotPublished
	}
	if vis == VisFriends && creatorID != u.ID {
		friend, _ := AreFriends(ctx, s.pool, u.ID, creatorID)
		if !friend {
			return nil, ErrFriendsOnly
		}
	}
	fixStatus := StatusPublished
	if vis == VisEveryone {
		if u.AccountType != auth.AccountTypeSaved {
			return nil, ErrSavedAccountOnly
		}
		fixStatus = StatusInReview
	}
	var id string
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO flop_doctor_fixes (case_id, author_id, part, fix_text, status, created_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6)
		RETURNING id::text
	`, caseID, u.ID, part, txt, fixStatus, now).Scan(&id); err != nil {
		return nil, err
	}
	return &FlopFixView{ID: id, Part: part, FixText: txt, Status: fixStatus, IsMine: true, Blind: false}, nil
}