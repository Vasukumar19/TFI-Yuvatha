package studio

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
)

type DreamCastPickInput struct {
	SlotKey  string `json:"slotKey"`
	TalentID string `json:"talentId"`
}

type CreateDreamCastInput struct {
	FilmTitle  string               `json:"filmTitle"`
	GenreTags  []string             `json:"genreTags"`
	Picks      []DreamCastPickInput `json:"picks"`
	Visibility string               `json:"visibility"`
}

func slotToExpectedRole(slot string) (string, bool) {
	switch slot {
	case "HERO", "HEROINE", "VILLAIN", "DIRECTOR", "MUSIC", "COMEDIAN":
		return slot, true
	case "SUPPORTING_1", "SUPPORTING_2":
		return "SUPPORTING", true
	default:
		return "", false
	}
}

func (s *Service) CreateDreamCast(ctx context.Context, u *auth.User, in CreateDreamCastInput) (*CreationView, error) {
	vis, err := checkVisibilityForCreate(u, in.Visibility)
	if err != nil {
		return nil, err
	}
	filmTitle, err := trimAndCheckLen(in.FilmTitle, "filmTitle", 3, 60)
	if err != nil {
		return nil, err
	}

	tags := make([]string, 0, DreamCastMaxGenreTags)
	seenTags := map[string]bool{}
	fieldsToCheck := map[string]string{"filmTitle": filmTitle}
	for i, raw := range in.GenreTags {
		tag := strings.TrimSpace(raw)
		if tag == "" {
			continue
		}
		if utf8.RuneCountInString(tag) > 20 {
			return nil, &ValidationError{Field: "genreTags", Message: "Each genre tag max 20 characters."}
		}
		low := strings.ToLower(tag)
		if seenTags[low] {
			continue
		}
		seenTags[low] = true
		tags = append(tags, tag)
		fieldsToCheck[fmt.Sprintf("genreTag_%d", i)] = tag
	}
	if len(tags) > DreamCastMaxGenreTags {
		return nil, &ValidationError{Field: "genreTags", Message: "Maximum 3 genre tags allowed."}
	}
	if err := s.checkFields(fieldsToCheck); err != nil {
		return nil, err
	}

	slotToTalent := map[string]string{}
	for _, p := range in.Picks {
		slot := strings.ToUpper(strings.TrimSpace(p.SlotKey))
		if _, ok := slotToExpectedRole(slot); !ok {
			return nil, &ValidationError{Field: "picks", Message: "Invalid cast slot: " + slot}
		}
		tid := strings.TrimSpace(p.TalentID)
		if tid == "" {
			return nil, &ValidationError{Field: "picks", Message: "Talent ID is required for " + slot}
		}
		if _, dup := slotToTalent[slot]; dup {
			return nil, &ValidationError{Field: "picks", Message: "Duplicate slot: " + slot}
		}
		slotToTalent[slot] = tid
	}
	for _, reqSlot := range RequiredDreamCastSlots {
		if slotToTalent[reqSlot] == "" {
			return nil, &ValidationError{Field: "picks", Message: reqSlot + " is required for a Dream Cast."}
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	type resolvedPick struct {
		slotKey  string
		role     string
		talentID string
		name     string
		coinCost int
		tier     int
	}
	orderedSlots := append(append([]string{}, RequiredDreamCastSlots...), OptionalDreamCastSlots...)
	resolved := make([]resolvedPick, 0, len(slotToTalent))
	seenIDs := map[string]bool{}
	seenNames := map[string]bool{}
	totalCoins := 0

	for _, slot := range orderedSlots {
		tid, present := slotToTalent[slot]
		if !present {
			continue
		}
		expectedRole, _ := slotToExpectedRole(slot)
		var dbName, dbRole string
		var dbCost, dbTier int
		var active bool
		err := tx.QueryRow(ctx, `
			SELECT name, role, coin_cost, tier, active
			FROM dream_cast_talent
			WHERE id = $1::uuid
		`, tid).Scan(&dbName, &dbRole, &dbCost, &dbTier, &active)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &ValidationError{Field: "picks", Message: "Selected talent not found for " + slot}
		}
		if err != nil {
			return nil, err
		}
		if !active {
			return nil, &ValidationError{Field: "picks", Message: dbName + " is currently unavailable."}
		}
		if dbRole != expectedRole {
			return nil, &ValidationError{Field: "picks", Message: fmt.Sprintf("%s cannot fill the %s slot (role is %s).", dbName, slot, dbRole)}
		}
		if seenIDs[tid] {
			return nil, ErrDuplicateTalentName
		}
		nameNorm := strings.ToLower(strings.TrimSpace(dbName))
		if seenNames[nameNorm] {
			return nil, ErrDuplicateTalentName
		}
		seenIDs[tid] = true
		seenNames[nameNorm] = true
		totalCoins += dbCost
		resolved = append(resolved, resolvedPick{
			slotKey:  slot,
			role:     dbRole,
			talentID: tid,
			name:     dbName,
			coinCost: dbCost,
			tier:     dbTier,
		})
	}

	if totalCoins <= 0 {
		return nil, &ValidationError{Field: "picks", Message: "Dream Cast must cost at least 1 coin."}
	}
	if totalCoins > DreamCastMaxCoins {
		return nil, ErrOverBudget
	}

	now := s.clock.Now().UTC()
	status := StatusInReview
	var publishedAt *time.Time
	if vis == VisFriends {
		status = StatusPublished
		publishedAt = &now
	}

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO studio_creations (type, creator_id, title, visibility, status, published_at, created_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7)
		RETURNING id::text
	`, TypeDreamCast, u.ID, filmTitle, vis, status, publishedAt, now).Scan(&id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO dream_casts (creation_id, film_title, total_coins, genre_tags)
		VALUES ($1::uuid, $2, $3, $4)
	`, id, filmTitle, totalCoins, tags); err != nil {
		return nil, err
	}
	for _, rp := range resolved {
		if _, err := tx.Exec(ctx, `
			INSERT INTO dream_cast_picks (
				creation_id, slot_key, role, talent_id,
				coin_cost_snapshot, talent_name_snapshot, tier_snapshot
			) VALUES ($1::uuid, $2, $3, $4::uuid, $5, $6, $7)
		`, id, rp.slotKey, rp.role, rp.talentID, rp.coinCost, rp.name, rp.tier); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrDuplicateTalentName
			}
			return nil, err
		}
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

func (s *Service) loadDreamCast(ctx context.Context, creationID string) (*DreamCastView, error) {
	var dc DreamCastView
	dc.MaxCoins = DreamCastMaxCoins
	if err := s.pool.QueryRow(ctx, `
		SELECT film_title, total_coins, COALESCE(genre_tags, ARRAY[]::text[])
		FROM dream_casts
		WHERE creation_id = $1::uuid
	`, creationID).Scan(&dc.FilmTitle, &dc.TotalCoins, &dc.GenreTags); err != nil {
		return nil, err
	}
	if dc.GenreTags == nil {
		dc.GenreTags = []string{}
	}
	picks, err := s.loadDreamCastPicks(ctx, creationID)
	if err != nil {
		return nil, err
	}
	dc.Picks = picks
	return &dc, nil
}

func (s *Service) loadDreamCastPicks(ctx context.Context, creationID string) ([]DreamCastPickView, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			p.slot_key, p.role, p.talent_id::text,
			COALESCE(p.talent_name_snapshot, t.name),
			p.coin_cost_snapshot,
			COALESCE(p.tier_snapshot, t.tier)
		FROM dream_cast_picks p
		JOIN dream_cast_talent t ON t.id = p.talent_id
		WHERE p.creation_id = $1::uuid
		ORDER BY CASE p.slot_key
			WHEN 'HERO' THEN 1
			WHEN 'HEROINE' THEN 2
			WHEN 'VILLAIN' THEN 3
			WHEN 'DIRECTOR' THEN 4
			WHEN 'MUSIC' THEN 5
			WHEN 'COMEDIAN' THEN 6
			WHEN 'SUPPORTING_1' THEN 7
			WHEN 'SUPPORTING_2' THEN 8
			ELSE 9
		END ASC
	`, creationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DreamCastPickView, 0, 8)
	for rows.Next() {
		var pv DreamCastPickView
		if err := rows.Scan(&pv.SlotKey, &pv.Role, &pv.TalentID, &pv.Name, &pv.CoinCost, &pv.Tier); err != nil {
			return nil, err
		}
		out = append(out, pv)
	}
	return out, rows.Err()
}

func (s *Service) ListClashCandidates(ctx context.Context, viewer *auth.User) ([]ClashCandidateItem, error) {
	if viewer == nil {
		return []ClashCandidateItem{}, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT
			sc.id::text, dc.film_title, dc.total_coins, COALESCE(dc.genre_tags, ARRAY[]::text[]),
			u.handle, sc.visibility, (sc.creator_id = $1::uuid) AS is_mine
		FROM studio_creations sc
		JOIN dream_casts dc ON dc.creation_id = sc.id
		JOIN users u ON u.id = sc.creator_id
		WHERE sc.type = 'dream_cast'
		  AND sc.status NOT IN ('rejected', 'hidden_by_reports')
		  AND (
			sc.creator_id = $1::uuid
			OR (sc.visibility = 'everyone' AND sc.status IN ('published', 'closed'))
			OR (
				sc.visibility = 'friends'
				AND sc.status IN ('published', 'closed')
				AND EXISTS (
					SELECT 1 FROM friendships f
					WHERE f.status = 'accepted'
					  AND f.user_low_id = LEAST($1::uuid, sc.creator_id)
					  AND f.user_high_id = GREATEST($1::uuid, sc.creator_id)
				)
			)
		  )
		ORDER BY is_mine DESC, sc.created_at DESC
		LIMIT 60
	`, viewer.ID)
	if err != nil {
		return nil, err
	}
	items := make([]ClashCandidateItem, 0)
	for rows.Next() {
		var it ClashCandidateItem
		if err := rows.Scan(&it.CreationID, &it.FilmTitle, &it.TotalCoins, &it.GenreTags, &it.OwnerHandle, &it.Visibility, &it.IsMine); err != nil {
			rows.Close()
			return nil, err
		}
		if it.GenreTags == nil {
			it.GenreTags = []string{}
		}
		items = append(items, it)
	}
	rows.Close()
	for i := range items {
		picks, pErr := s.loadDreamCastPicks(ctx, items[i].CreationID)
		if pErr == nil {
			items[i].Picks = picks
		} else {
			items[i].Picks = []DreamCastPickView{}
		}
	}
	return items, nil
}