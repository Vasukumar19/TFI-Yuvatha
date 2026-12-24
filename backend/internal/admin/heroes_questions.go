package admin

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/questions"
)

var hexColorRe = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// --- HEROES ---

func (s *Service) ListHeroes(ctx context.Context) ([]HeroAdminItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, slug, name, monogram, epithet, display_order, accent_color,
		       oath_line, oath_movie, chant_line, chant_movie, active
		FROM heroes
		ORDER BY display_order ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HeroAdminItem, 0)
	for rows.Next() {
		var h HeroAdminItem
		if err := rows.Scan(&h.ID, &h.Slug, &h.Name, &h.Monogram, &h.Epithet, &h.DisplayOrder, &h.AccentColor,
			&h.OathLine, &h.OathMovie, &h.ChantLine, &h.ChantMovie, &h.Active); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

type HeroUpsertInput struct {
	Slug         string  `json:"slug"`
	Name         string  `json:"name"`
	Monogram     string  `json:"monogram"`
	Epithet      string  `json:"epithet"`
	DisplayOrder int     `json:"displayOrder"`
	AccentColor  string  `json:"accentColor"`
	OathLine     *string `json:"oathLine"`
	OathMovie    *string `json:"oathMovie"`
	ChantLine    *string `json:"chantLine"`
	ChantMovie   *string `json:"chantMovie"`
	Active       *bool   `json:"active"`
	Reason       string  `json:"reason"`
}

func validateHero(in *HeroUpsertInput) error {
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	in.Name = strings.TrimSpace(in.Name)
	in.Monogram = strings.ToUpper(strings.TrimSpace(in.Monogram))
	in.Epithet = strings.TrimSpace(in.Epithet)
	in.AccentColor = strings.TrimSpace(in.AccentColor)
	if in.AccentColor == "" {
		in.AccentColor = "#B3261E"
	}
	if in.Name == "" || in.Monogram == "" || in.Epithet == "" {
		return &ValidationError{Message: "Name, monogram, and epithet are required."}
	}
	if in.DisplayOrder < 1 {
		return &ValidationError{Message: "Display order must be >= 1."}
	}
	if !hexColorRe.MatchString(in.AccentColor) {
		return &ValidationError{Message: "Accent color must be hex (#RRGGBB)."}
	}
	return nil
}

func (s *Service) CreateHero(ctx context.Context, adm *auth.User, in HeroUpsertInput) (*HeroAdminItem, error) {
	if err := validateHero(&in); err != nil {
		return nil, err
	}
	if in.Slug == "" {
		in.Slug = strings.ReplaceAll(strings.ToLower(in.Name), " ", "-")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var h HeroAdminItem
	err = tx.QueryRow(ctx, `
		INSERT INTO heroes (slug, name, monogram, epithet, display_order, accent_color, oath_line, oath_movie, chant_line, chant_movie, active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, TRUE)
		RETURNING id::text, slug, name, monogram, epithet, display_order, accent_color, oath_line, oath_movie, chant_line, chant_movie, active
	`, in.Slug, in.Name, in.Monogram, in.Epithet, in.DisplayOrder, in.AccentColor, in.OathLine, in.OathMovie, in.ChantLine, in.ChantMovie).Scan(
		&h.ID, &h.Slug, &h.Name, &h.Monogram, &h.Epithet, &h.DisplayOrder, &h.AccentColor, &h.OathLine, &h.OathMovie, &h.ChantLine, &h.ChantMovie, &h.Active,
	)
	if isUniqueErr(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	if err := writeAuditTx(ctx, tx, adm, "hero.create", "hero", h.ID, nil, h, in.Reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &h, nil
}

func (s *Service) UpdateHero(ctx context.Context, adm *auth.User, id string, in HeroUpsertInput) (*HeroAdminItem, error) {
	if err := validateHero(&in); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldH HeroAdminItem
	err = tx.QueryRow(ctx, `
		SELECT id::text, slug, name, monogram, epithet, display_order, accent_color, oath_line, oath_movie, chant_line, chant_movie, active
		FROM heroes WHERE id = $1::uuid FOR UPDATE
	`, id).Scan(&oldH.ID, &oldH.Slug, &oldH.Name, &oldH.Monogram, &oldH.Epithet, &oldH.DisplayOrder, &oldH.AccentColor, &oldH.OathLine, &oldH.OathMovie, &oldH.ChantLine, &oldH.ChantMovie, &oldH.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	active := oldH.Active
	if in.Active != nil {
		active = *in.Active
	}
	var newH HeroAdminItem
	err = tx.QueryRow(ctx, `
		UPDATE heroes
		SET name = $2, monogram = $3, epithet = $4, display_order = $5, accent_color = $6,
		    oath_line = $7, oath_movie = $8, chant_line = $9, chant_movie = $10, active = $11
		WHERE id = $1::uuid
		RETURNING id::text, slug, name, monogram, epithet, display_order, accent_color, oath_line, oath_movie, chant_line, chant_movie, active
	`, id, in.Name, in.Monogram, in.Epithet, in.DisplayOrder, in.AccentColor, in.OathLine, in.OathMovie, in.ChantLine, in.ChantMovie, active).Scan(
		&newH.ID, &newH.Slug, &newH.Name, &newH.Monogram, &newH.Epithet, &newH.DisplayOrder, &newH.AccentColor, &newH.OathLine, &newH.OathMovie, &newH.ChantLine, &newH.ChantMovie, &newH.Active,
	)
	if isUniqueErr(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	if err := writeAuditTx(ctx, tx, adm, "hero.update", "hero", id, oldH, newH, in.Reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &newH, nil
}

// --- QUIZ QUESTIONS ---

func (s *Service) ListQuestionCategories(ctx context.Context, activeOnly bool) ([]QuestionCategoryItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT code, label, display_order, active
		FROM question_categories
		WHERE ($1 = FALSE OR active = TRUE)
		ORDER BY display_order ASC, code ASC
	`, activeOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]QuestionCategoryItem, 0)
	for rows.Next() {
		var item QuestionCategoryItem
		if err := rows.Scan(&item.Code, &item.Label, &item.DisplayOrder, &item.Active); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func ensureQuestionCategoryTx(ctx context.Context, tx pgx.Tx, code string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO question_categories (code, label)
		VALUES ($1, $2)
		ON CONFLICT (code) DO NOTHING
	`, code, questions.FormatCategoryLabel(code))
	return err
}

const questionAdminSelectCols = `id::text, external_id, prompt, option_a, option_b, option_c, option_d, correct_option, film, category, subcategory, quiz_format, difficulty, difficulty_label, explanation, source_link, source_type, verification_status, is_test, status, created_at`

func scanQuestionAdmin(row interface{ Scan(...any) error }, q *QuestionAdminItem) error {
	return row.Scan(
		&q.ID, &q.ExternalID, &q.Prompt, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD,
		&q.CorrectOption, &q.Film, &q.Category, &q.Subcategory, &q.QuizFormat,
		&q.Difficulty, &q.DifficultyLabel, &q.Explanation, &q.SourceLink, &q.SourceType,
		&q.VerificationStatus, &q.IsTest, &q.Status, &q.CreatedAt,
	)
}

func (s *Service) ListQuestions(ctx context.Context, search, category, status string) ([]QuestionAdminItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+questionAdminSelectCols+`
		FROM questions
		WHERE ($1 = '' OR LOWER(prompt) LIKE '%' || LOWER($1) || '%' OR LOWER(film) LIKE '%' || LOWER($1) || '%' OR LOWER(COALESCE(external_id,'')) LIKE '%' || LOWER($1) || '%')
		  AND ($2 = '' OR category = $2)
		  AND ($3 = '' OR status = $3)
		ORDER BY created_at DESC
		LIMIT 1000
	`, strings.TrimSpace(search), strings.ToUpper(strings.TrimSpace(category)), strings.ToLower(strings.TrimSpace(status)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]QuestionAdminItem, 0)
	for rows.Next() {
		var q QuestionAdminItem
		if err := scanQuestionAdmin(rows, &q); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

type QuestionUpsertInput struct {
	Prompt        string `json:"prompt"`
	OptionA       string `json:"optionA"`
	OptionB       string `json:"optionB"`
	OptionC       string `json:"optionC"`
	OptionD       string `json:"optionD"`
	CorrectOption string `json:"correctOption"`
	Film          string `json:"film"`
	Category      string `json:"category"`
	Difficulty    int    `json:"difficulty"`
	SourceLink    string `json:"sourceLink"`
	IsTest        bool   `json:"isTest"`
	Reason        string `json:"reason"`
}

func validateQuestion(in *QuestionUpsertInput) error {
	in.Prompt = strings.TrimSpace(in.Prompt)
	in.OptionA = strings.TrimSpace(in.OptionA)
	in.OptionB = strings.TrimSpace(in.OptionB)
	in.OptionC = strings.TrimSpace(in.OptionC)
	in.OptionD = strings.TrimSpace(in.OptionD)
	in.CorrectOption = strings.ToUpper(strings.TrimSpace(in.CorrectOption))
	in.Film = strings.TrimSpace(in.Film)
	in.Category = strings.ToUpper(strings.TrimSpace(in.Category))
	in.SourceLink = strings.TrimSpace(in.SourceLink)
	if in.Prompt == "" || in.OptionA == "" || in.OptionB == "" || in.OptionC == "" || in.OptionD == "" || in.Film == "" || in.SourceLink == "" {
		return &ValidationError{Message: "Prompt, all 4 options, film, and sourceLink are required."}
	}
	if !has([]string{"A", "B", "C", "D"}, in.CorrectOption) {
		return &ValidationError{Message: "correctOption must be A, B, C, or D."}
	}
	if !questions.IsValidCategory(in.Category) {
		return &ValidationError{Message: "category must be an uppercase code (letters, digits, underscores)."}
	}
	if in.Difficulty < 1 || in.Difficulty > 3 {
		return &ValidationError{Message: "difficulty must be 1, 2, or 3."}
	}
	return nil
}

func (s *Service) CreateQuestion(ctx context.Context, adm *auth.User, in QuestionUpsertInput) (*QuestionAdminItem, error) {
	if err := validateQuestion(&in); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := ensureQuestionCategoryTx(ctx, tx, in.Category); err != nil {
		return nil, err
	}
	var q QuestionAdminItem
	err = scanQuestionAdmin(tx.QueryRow(ctx, `
		INSERT INTO questions (prompt, option_a, option_b, option_c, option_d, correct_option, film, category, difficulty, source_link, is_test, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'active')
		RETURNING `+questionAdminSelectCols+`
	`, in.Prompt, in.OptionA, in.OptionB, in.OptionC, in.OptionD, in.CorrectOption, in.Film, in.Category, in.Difficulty, in.SourceLink, in.IsTest), &q)
	if isUniqueErr(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	if err := writeAuditTx(ctx, tx, adm, "question.create", "question", q.ID, nil, q, in.Reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &q, nil
}

func (s *Service) UpdateQuestion(ctx context.Context, adm *auth.User, id string, in QuestionUpsertInput) (*QuestionAdminItem, error) {
	if err := validateQuestion(&in); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldQ QuestionAdminItem
	err = scanQuestionAdmin(tx.QueryRow(ctx, `SELECT `+questionAdminSelectCols+` FROM questions WHERE id = $1::uuid FOR UPDATE`, id), &oldQ)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := ensureQuestionCategoryTx(ctx, tx, in.Category); err != nil {
		return nil, err
	}
	var newQ QuestionAdminItem
	err = scanQuestionAdmin(tx.QueryRow(ctx, `
		UPDATE questions
		SET prompt=$2, option_a=$3, option_b=$4, option_c=$5, option_d=$6, correct_option=$7,
		    film=$8, category=$9, difficulty=$10, source_link=$11, is_test=$12
		WHERE id = $1::uuid
		RETURNING `+questionAdminSelectCols+`
	`, id, in.Prompt, in.OptionA, in.OptionB, in.OptionC, in.OptionD, in.CorrectOption, in.Film, in.Category, in.Difficulty, in.SourceLink, in.IsTest), &newQ)
	if isUniqueErr(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	if err := writeAuditTx(ctx, tx, adm, "question.update", "question", id, oldQ, newQ, in.Reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &newQ, nil
}

func (s *Service) SetQuestionStatus(ctx context.Context, adm *auth.User, id, status, reason string) (*QuestionAdminItem, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "unapproved" && status != "active" && status != "disabled" {
		return nil, &ValidationError{Message: "Status must be unapproved, active, or disabled."}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM questions WHERE id = $1::uuid FOR UPDATE`, id).Scan(&oldStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var q QuestionAdminItem
	if err := scanQuestionAdmin(tx.QueryRow(ctx, `
		UPDATE questions SET status = $2 WHERE id = $1::uuid
		RETURNING `+questionAdminSelectCols+`
	`, id, status), &q); err != nil {
		return nil, err
	}
	act := "question.disable"
	if status == "active" {
		act = "question.approve"
	} else if status == "unapproved" {
		act = "question.unapprove"
	}
	if err := writeAuditTx(ctx, tx, adm, act, "question", id, map[string]any{"status": oldStatus}, map[string]any{"status": status}, reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &q, nil
}

func (s *Service) ImportQuestionsCSV(ctx context.Context, adm *auth.User, csvData string, overwrite, confirmed bool, reason string) (*ImportReport, error) {
	if overwrite && !confirmed {
		return nil, ErrConfirmRequired
	}
	r := csv.NewReader(strings.NewReader(strings.TrimSpace(csvData)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, &ValidationError{Message: "Invalid or empty CSV."}
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	required := []string{"prompt", "option_a", "option_b", "option_c", "option_d", "correct_option", "film", "category", "difficulty", "source_link"}
	for _, col := range required {
		if _, ok := idx[col]; !ok {
			return nil, &ValidationError{Message: "Missing CSV column: " + col}
		}
	}

	rep := &ImportReport{Errors: []ImportError{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	line := 1
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++
		if err != nil {
			rep.Errors = append(rep.Errors, ImportError{Line: line, Message: err.Error()})
			continue
		}
		get := func(col string) string {
			i, ok := idx[col]
			if !ok || i >= len(rec) {
				return ""
			}
			return strings.TrimSpace(rec[i])
		}
		diff, dErr := strconv.Atoi(get("difficulty"))
		if dErr != nil {
			rep.Errors = append(rep.Errors, ImportError{Line: line, Message: "Invalid difficulty"})
			continue
		}
		isTest := strings.EqualFold(get("is_test"), "true") || strings.EqualFold(get("is_test"), "1")
		in := QuestionUpsertInput{
			Prompt: get("prompt"), OptionA: get("option_a"), OptionB: get("option_b"),
			OptionC: get("option_c"), OptionD: get("option_d"), CorrectOption: get("correct_option"),
			Film: get("film"), Category: get("category"), Difficulty: diff, SourceLink: get("source_link"), IsTest: isTest,
		}
		if vErr := validateQuestion(&in); vErr != nil {
			rep.Errors = append(rep.Errors, ImportError{Line: line, Message: vErr.Error()})
			continue
		}

		if err := ensureQuestionCategoryTx(ctx, tx, in.Category); err != nil {
			rep.Errors = append(rep.Errors, ImportError{Line: line, Message: err.Error()})
			continue
		}
		if overwrite && confirmed {
			var existed bool
			_ = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM questions WHERE prompt = $1 AND film = $2)`, in.Prompt, in.Film).Scan(&existed)
			if _, err := tx.Exec(ctx, `
				INSERT INTO questions (prompt, option_a, option_b, option_c, option_d, correct_option, film, category, difficulty, source_link, is_test, status)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'active')
				ON CONFLICT (prompt, film) DO UPDATE SET
					option_a=EXCLUDED.option_a, option_b=EXCLUDED.option_b, option_c=EXCLUDED.option_c, option_d=EXCLUDED.option_d,
					correct_option=EXCLUDED.correct_option, category=EXCLUDED.category, difficulty=EXCLUDED.difficulty,
					source_link=EXCLUDED.source_link, is_test=EXCLUDED.is_test
			`, in.Prompt, in.OptionA, in.OptionB, in.OptionC, in.OptionD, in.CorrectOption, in.Film, in.Category, in.Difficulty, in.SourceLink, in.IsTest); err != nil {
				rep.Errors = append(rep.Errors, ImportError{Line: line, Message: err.Error()})
				continue
			}
			if existed {
				rep.Updated++
			} else {
				rep.Added++
			}
		} else {
			tag, err := tx.Exec(ctx, `
				INSERT INTO questions (prompt, option_a, option_b, option_c, option_d, correct_option, film, category, difficulty, source_link, is_test, status)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'active')
				ON CONFLICT (prompt, film) DO NOTHING
			`, in.Prompt, in.OptionA, in.OptionB, in.OptionC, in.OptionD, in.CorrectOption, in.Film, in.Category, in.Difficulty, in.SourceLink, in.IsTest)
			if err != nil {
				rep.Errors = append(rep.Errors, ImportError{Line: line, Message: err.Error()})
				continue
			}
			if tag.RowsAffected() > 0 {
				rep.Added++
			} else {
				rep.Skipped++
			}
		}
	}
	if err := writeAuditTx(ctx, tx, adm, "question.import", "question", "csv", map[string]any{"overwrite": overwrite}, rep, reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return rep, nil
}