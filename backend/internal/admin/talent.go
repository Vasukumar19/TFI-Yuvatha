package admin

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tfi-yuvatha/backend/internal/auth"
)

func isUniqueErr(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// ListTalent returns talent rows. When onlyActive is true (public picker), hidden rows are strictly excluded.
func (s *Service) ListTalent(ctx context.Context, role string, tier int, search, sort string, budget int, onlyActive bool) ([]TalentItem, error) {
	role = strings.ToUpper(strings.TrimSpace(role))
	search = strings.TrimSpace(search)
	sort = strings.ToLower(strings.TrimSpace(sort))

	orderBy := "coin_cost ASC, name ASC"
	switch sort {
	case "price_desc":
		orderBy = "coin_cost DESC, name ASC"
	case "name_asc":
		orderBy = "name ASC, role ASC"
	case "tier_asc":
		orderBy = "tier ASC, coin_cost DESC, name ASC"
	default:
		if budget > 0 {
			orderBy = "CASE WHEN coin_cost <= $5 THEN 0 ELSE 1 END ASC, coin_cost ASC, name ASC"
		}
	}

	var rows pgx.Rows
	var err error
	if budget > 0 && sort == "" {
		rows, err = s.pool.Query(ctx, `
			SELECT id::text, name, role, coin_cost, tier, active, edited_by_admin, updated_at
			FROM dream_cast_talent
			WHERE ($1 = FALSE OR active = TRUE)
			  AND ($2 = '' OR role = $2)
			  AND ($3 = 0 OR tier = $3)
			  AND ($4 = '' OR LOWER(name) LIKE '%' || LOWER($4) || '%')
			ORDER BY `+orderBy, onlyActive, role, tier, search, budget)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id::text, name, role, coin_cost, tier, active, edited_by_admin, updated_at
			FROM dream_cast_talent
			WHERE ($1 = FALSE OR active = TRUE)
			  AND ($2 = '' OR role = $2)
			  AND ($3 = 0 OR tier = $3)
			  AND ($4 = '' OR LOWER(name) LIKE '%' || LOWER($4) || '%')
			ORDER BY `+orderBy, onlyActive, role, tier, search)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]TalentItem, 0, 220)
	for rows.Next() {
		var t TalentItem
		if err := rows.Scan(&t.ID, &t.Name, &t.Role, &t.CoinCost, &t.Tier, &t.Active, &t.EditedByAdmin, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

type TalentUpsertInput struct {
	Name     string `json:"name"`
	Role     string `json:"role"`
	CoinCost int    `json:"coinCost"`
	Tier     int    `json:"tier"`
	Reason   string `json:"reason"`
}

func validateTalent(in *TalentUpsertInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Role = strings.ToUpper(strings.TrimSpace(in.Role))
	if in.Name == "" || len(in.Name) > 80 {
		return &ValidationError{Message: "Name must be 1-80 characters."}
	}
	if !has(AllowedTalentRoles, in.Role) {
		return &ValidationError{Message: "Invalid talent role."}
	}
	if in.CoinCost < 1 || in.CoinCost > 100 {
		return &ValidationError{Message: "Coin cost must be 1-100."}
	}
	if in.Tier < 1 || in.Tier > 3 {
		return &ValidationError{Message: "Tier must be 1, 2, or 3."}
	}
	return nil
}

func (s *Service) CreateTalent(ctx context.Context, adm *auth.User, in TalentUpsertInput) (*TalentItem, error) {
	if err := validateTalent(&in); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var t TalentItem
	err = tx.QueryRow(ctx, `
		INSERT INTO dream_cast_talent (name, role, coin_cost, tier, active, edited_by_admin, updated_at)
		VALUES ($1, $2, $3, $4, TRUE, TRUE, NOW())
		RETURNING id::text, name, role, coin_cost, tier, active, edited_by_admin, updated_at
	`, in.Name, in.Role, in.CoinCost, in.Tier).Scan(&t.ID, &t.Name, &t.Role, &t.CoinCost, &t.Tier, &t.Active, &t.EditedByAdmin, &t.UpdatedAt)
	if isUniqueErr(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	if err := writeAuditTx(ctx, tx, adm, "talent.create", "talent", t.ID, nil, t, in.Reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &t, nil
}

// UpdateTalent edits name, role, coinCost, or tier WITHOUT touching existing dream_cast_picks snapshots.
func (s *Service) UpdateTalent(ctx context.Context, adm *auth.User, id string, in TalentUpsertInput) (*TalentItem, error) {
	if err := validateTalent(&in); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldT TalentItem
	err = tx.QueryRow(ctx, `
		SELECT id::text, name, role, coin_cost, tier, active, edited_by_admin, updated_at
		FROM dream_cast_talent WHERE id = $1::uuid FOR UPDATE
	`, id).Scan(&oldT.ID, &oldT.Name, &oldT.Role, &oldT.CoinCost, &oldT.Tier, &oldT.Active, &oldT.EditedByAdmin, &oldT.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var newT TalentItem
	err = tx.QueryRow(ctx, `
		UPDATE dream_cast_talent
		SET name = $2, role = $3, coin_cost = $4, tier = $5, edited_by_admin = TRUE, updated_at = NOW()
		WHERE id = $1::uuid
		RETURNING id::text, name, role, coin_cost, tier, active, edited_by_admin, updated_at
	`, id, in.Name, in.Role, in.CoinCost, in.Tier).Scan(&newT.ID, &newT.Name, &newT.Role, &newT.CoinCost, &newT.Tier, &newT.Active, &newT.EditedByAdmin, &newT.UpdatedAt)
	if isUniqueErr(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	if err := writeAuditTx(ctx, tx, adm, "talent.update", "talent", id, oldT, newT, in.Reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &newT, nil
}

func (s *Service) SetTalentActive(ctx context.Context, adm *auth.User, id string, active bool, reason string) (*TalentItem, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldT TalentItem
	err = tx.QueryRow(ctx, `
		SELECT id::text, name, role, coin_cost, tier, active, edited_by_admin, updated_at
		FROM dream_cast_talent WHERE id = $1::uuid FOR UPDATE
	`, id).Scan(&oldT.ID, &oldT.Name, &oldT.Role, &oldT.CoinCost, &oldT.Tier, &oldT.Active, &oldT.EditedByAdmin, &oldT.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var newT TalentItem
	if err := tx.QueryRow(ctx, `
		UPDATE dream_cast_talent SET active = $2, edited_by_admin = TRUE, updated_at = NOW()
		WHERE id = $1::uuid
		RETURNING id::text, name, role, coin_cost, tier, active, edited_by_admin, updated_at
	`, id, active).Scan(&newT.ID, &newT.Name, &newT.Role, &newT.CoinCost, &newT.Tier, &newT.Active, &newT.EditedByAdmin, &newT.UpdatedAt); err != nil {
		return nil, err
	}
	act := "talent.restore"
	if !active {
		act = "talent.hide"
	}
	if err := writeAuditTx(ctx, tx, adm, act, "talent", id, oldT, newT, reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &newT, nil
}

// ImportTalentCSV imports talent rows from CSV (name,role,coin_cost,tier,active).
// Default mode adds NEW rows only; overwriting existing rows requires overwrite=true AND confirmed=true.
func (s *Service) ImportTalentCSV(ctx context.Context, adm *auth.User, csvData string, overwrite, confirmed bool, reason string) (*ImportReport, error) {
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
	for _, req := range []string{"name", "role", "coin_cost", "tier", "active"} {
		if _, ok := idx[req]; !ok {
			return nil, &ValidationError{Message: "Missing CSV column: " + req}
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
		if len(rec) <= idx["active"] {
			rep.Errors = append(rep.Errors, ImportError{Line: line, Message: "Too few columns"})
			continue
		}
		name := strings.TrimSpace(rec[idx["name"]])
		role := strings.ToUpper(strings.TrimSpace(rec[idx["role"]]))
		cost, cErr := strconv.Atoi(strings.TrimSpace(rec[idx["coin_cost"]]))
		tier, tErr := strconv.Atoi(strings.TrimSpace(rec[idx["tier"]]))
		actRaw := strings.ToLower(strings.TrimSpace(rec[idx["active"]]))
		active := actRaw == "true" || actRaw == "1" || actRaw == "yes"

		if name == "" || !has(AllowedTalentRoles, role) || cErr != nil || cost < 1 || cost > 100 || tErr != nil || tier < 1 || tier > 3 || (actRaw != "true" && actRaw != "false" && actRaw != "1" && actRaw != "0") {
			rep.Errors = append(rep.Errors, ImportError{Line: line, Message: "Invalid talent row values"})
			continue
		}

		if overwrite && confirmed {
			var existed bool
			_ = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM dream_cast_talent WHERE name = $1 AND role = $2)`, name, role).Scan(&existed)
			if _, err := tx.Exec(ctx, `
				INSERT INTO dream_cast_talent (name, role, coin_cost, tier, active, edited_by_admin, updated_at)
				VALUES ($1, $2, $3, $4, $5, FALSE, NOW())
				ON CONFLICT (name, role)
				DO UPDATE SET coin_cost = EXCLUDED.coin_cost, tier = EXCLUDED.tier, active = EXCLUDED.active, edited_by_admin = FALSE, updated_at = NOW()
			`, name, role, cost, tier, active); err != nil {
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
				INSERT INTO dream_cast_talent (name, role, coin_cost, tier, active, edited_by_admin, updated_at)
				VALUES ($1, $2, $3, $4, $5, FALSE, NOW())
				ON CONFLICT (name, role) DO NOTHING
			`, name, role, cost, tier, active)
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

	if err := writeAuditTx(ctx, tx, adm, "talent.import", "talent", "csv", map[string]any{"overwrite": overwrite}, rep, reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return rep, nil
}