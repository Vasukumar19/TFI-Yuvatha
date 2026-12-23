package studio

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
)

const DraftTotalPicks = 8

// DraftTurnSpec enforces the canonical A-B-B-A snake order across 4 roles (8 picks).
// A gets: 0 (HERO), 3 (VILLAIN), 4 (DIRECTOR), 7 (MUSIC)
// B gets: 1 (HERO), 2 (VILLAIN), 5 (DIRECTOR), 6 (MUSIC)
func DraftTurnSpec(turnIndex int) (side string, role string) {
	switch turnIndex {
	case 0:
		return "A", "HERO"
	case 1:
		return "B", "HERO"
	case 2:
		return "B", "VILLAIN"
	case 3:
		return "A", "VILLAIN"
	case 4:
		return "A", "DIRECTOR"
	case 5:
		return "B", "DIRECTOR"
	case 6:
		return "B", "MUSIC"
	case 7:
		return "A", "MUSIC"
	default:
		return "", ""
	}
}

func (s *Service) notifyDraft(roomID string) {
	if s.draftNotifier != nil && roomID != "" {
		s.draftNotifier(roomID)
	}
}

func (s *Service) CreateDraftRoom(ctx context.Context, u *auth.User, filmATitle string) (*DraftRoomView, error) {
	title, err := trimAndCheckLen(filmATitle, "filmATitle", 2, 48)
	if err != nil {
		return nil, err
	}
	if err := s.checkFields(map[string]string{"filmATitle": title}); err != nil {
		return nil, err
	}
	now := s.clock.Now().UTC()
	exp := now.Add(DraftInviteDuration)

	var roomID string
	for range 5 {
		code, err := randCode8()
		if err != nil {
			return nil, err
		}
		err = s.pool.QueryRow(ctx, `
			INSERT INTO draft_rooms (
				player_a_id, player_b_id, state, turn_index,
				invite_code, invite_expires_at, film_a_title, visibility, created_at, updated_at
			) VALUES ($1::uuid, NULL, 'waiting', 0, $2, $3, $4, 'friends', $5, $5)
			RETURNING id::text
		`, u.ID, code, exp, title, now).Scan(&roomID)
		if err == nil {
			s.notifyDraft(roomID)
			return s.GetDraftRoom(ctx, roomID, u)
		}
		if !isUniqueViolation(err) {
			return nil, err
		}
	}
	return nil, errors.New("could not create unique draft invite code")
}

func (s *Service) JoinDraftRoomByCode(ctx context.Context, u *auth.User, code, filmBTitle string) (*DraftRoomView, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 8 {
		return nil, ErrNotFound
	}
	var roomID string
	err := s.pool.QueryRow(ctx, `SELECT id::text FROM draft_rooms WHERE invite_code = $1`, code).Scan(&roomID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.JoinDraftRoom(ctx, u, roomID, filmBTitle)
}

func (s *Service) JoinDraftRoom(ctx context.Context, u *auth.User, roomID, filmBTitle string) (*DraftRoomView, error) {
	title, err := trimAndCheckLen(filmBTitle, "filmBTitle", 2, 48)
	if err != nil {
		return nil, err
	}
	if err := s.checkFields(map[string]string{"filmBTitle": title}); err != nil {
		return nil, err
	}

	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var playerA string
	var playerB *string
	var state string
	var exp *time.Time
	err = tx.QueryRow(ctx, `
		SELECT player_a_id::text, player_b_id::text, state, invite_expires_at
		FROM draft_rooms WHERE id = $1::uuid FOR UPDATE
	`, roomID).Scan(&playerA, &playerB, &state, &exp)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if playerA == u.ID {
		return nil, ErrSelfAction
	}
	if state != "waiting" || playerB != nil {
		return nil, ErrInvalidState
	}
	if exp != nil && !now.Before(*exp) {
		_, _ = tx.Exec(ctx, `UPDATE draft_rooms SET state = 'cancelled', updated_at = $2 WHERE id = $1::uuid`, roomID, now)
		_ = tx.Commit(ctx)
		return nil, ErrInviteExpired
	}

	turnExp := now.Add(DraftPickDuration)
	if _, err := tx.Exec(ctx, `
		UPDATE draft_rooms
		SET player_b_id = $2::uuid,
		    state = 'picking',
		    turn_index = 0,
		    turn_expires_at = $3,
		    film_b_title = $4,
		    invite_code = NULL,
		    updated_at = $5
		WHERE id = $1::uuid
	`, roomID, u.ID, turnExp, title, now); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.notifyDraft(roomID)
	return s.GetDraftRoom(ctx, roomID, u)
}

func (s *Service) ListActiveDraftIDs(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text FROM draft_rooms WHERE state = 'picking' ORDER BY created_at ASC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			out = append(out, id)
		}
	}
	return out, rows.Err()
}

func (s *Service) ListMyDrafts(ctx context.Context, u *auth.User) ([]DraftRoomView, error) {
	if u == nil {
		return []DraftRoomView{}, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id::text FROM draft_rooms
		WHERE player_a_id = $1::uuid OR player_b_id = $1::uuid
		ORDER BY created_at DESC LIMIT 30
	`, u.ID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	out := make([]DraftRoomView, 0, len(ids))
	for _, id := range ids {
		if rv, err := s.GetDraftRoom(ctx, id, u); err == nil && rv != nil {
			out = append(out, *rv)
		}
	}
	return out, nil
}

func (s *Service) GetDraftRoomByCode(ctx context.Context, code string, viewer *auth.User) (*DraftRoomView, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	var roomID string
	err := s.pool.QueryRow(ctx, `SELECT id::text FROM draft_rooms WHERE invite_code = $1`, code).Scan(&roomID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.GetDraftRoom(ctx, roomID, viewer)
}

func (s *Service) GetDraftRoom(ctx context.Context, roomID string, viewer *auth.User) (*DraftRoomView, error) {
	if _, err := s.AdvanceDraft(ctx, roomID); err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	var rv DraftRoomView
	var playerA string
	var playerB *string
	var handleA string
	var handleB *string
	var filmA, filmB *string
	err := s.pool.QueryRow(ctx, `
		SELECT
			dr.id::text, dr.creation_id::text, dr.player_a_id::text, dr.player_b_id::text,
			ua.handle, ub.handle,
			dr.state, dr.turn_index, dr.turn_expires_at,
			TRIM(dr.invite_code), dr.invite_expires_at,
			dr.film_a_title, dr.film_b_title, dr.winner_side
		FROM draft_rooms dr
		JOIN users ua ON ua.id = dr.player_a_id
		LEFT JOIN users ub ON ub.id = dr.player_b_id
		WHERE dr.id = $1::uuid
	`, roomID).Scan(
		&rv.ID, &rv.CreationID, &playerA, &playerB,
		&handleA, &handleB,
		&rv.State, &rv.TurnIndex, &rv.TurnExpiresAt,
		&rv.InviteCode, &rv.InviteExpiresAt,
		&filmA, &filmB, &rv.WinnerSide,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rv.PlayerAUserID = playerA
	if playerB != nil {
		rv.PlayerBUserID = *playerB
		rv.HasOpponent = true
	}
	if filmA != nil {
		rv.FilmATitle = *filmA
	}
	if filmB != nil {
		rv.FilmBTitle = *filmB
	}
	viewerID := ""
	if viewer != nil {
		viewerID = viewer.ID
	}
	rv.IsPlayerA = viewerID != "" && viewerID == playerA
	rv.IsPlayerB = viewerID != "" && playerB != nil && viewerID == *playerB
	isParticipant := rv.IsPlayerA || rv.IsPlayerB

	if !isParticipant && !isAdminRole(viewer) && rv.State != "waiting" {
		if viewerID == "" {
			return nil, ErrFriendsOnly
		}
		fA, _ := AreFriends(ctx, s.pool, viewerID, playerA)
		fB := false
		if playerB != nil {
			fB, _ = AreFriends(ctx, s.pool, viewerID, *playerB)
		}
		if !fA && !fB {
			return nil, ErrFriendsOnly
		}
	}

	if !rv.IsPlayerA {
		rv.InviteCode = nil
	}
	if isParticipant || isAdminRole(viewer) || rv.State == "waiting" {
		rv.PlayerAHandle = handleA
		if handleB != nil {
			rv.PlayerBHandle = *handleB
		}
	}

	rv.TotalPicks = DraftTotalPicks
	if rv.State == "picking" {
		rv.ActiveSide, rv.ActiveRole = DraftTurnSpec(rv.TurnIndex)
		rv.IsMyTurn = (rv.ActiveSide == "A" && rv.IsPlayerA) || (rv.ActiveSide == "B" && rv.IsPlayerB)
	}
	rv.ServerNow = s.clock.Now().UTC()

	picks, err := s.loadDraftPicks(ctx, roomID, playerA)
	if err != nil {
		return nil, err
	}
	rv.Picks = picks
	return &rv, nil
}

func (s *Service) GetDraftRoomForUser(ctx context.Context, roomID, userID string) (*DraftRoomView, error) {
	if userID == "" {
		// Internal server lookup used by realtime.Hub to discover participant IDs.
		return s.GetDraftRoom(ctx, roomID, &auth.User{Role: "admin"})
	}
	return s.GetDraftRoom(ctx, roomID, &auth.User{ID: userID})
}

func (s *Service) loadDraftPicks(ctx context.Context, roomID, playerAID string) ([]DraftPickView, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			dp.pick_order, dp.user_id::text, dp.role, dp.talent_id::text,
			COALESCE(dp.talent_name_snapshot, t.name),
			COALESCE(dp.coin_cost_snapshot, t.coin_cost),
			COALESCE(dp.tier_snapshot, t.tier),
			dp.auto_picked, dp.picked_at
		FROM draft_picks dp
		JOIN dream_cast_talent t ON t.id = dp.talent_id
		WHERE dp.room_id = $1::uuid
		ORDER BY dp.pick_order ASC
	`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DraftPickView, 0, DraftTotalPicks)
	for rows.Next() {
		var p DraftPickView
		var uid string
		if err := rows.Scan(&p.PickOrder, &uid, &p.Role, &p.TalentID, &p.Name, &p.CoinCost, &p.Tier, &p.AutoPicked, &p.PickedAt); err != nil {
			return nil, err
		}
		if uid == playerAID {
			p.Side = "A"
		} else {
			p.Side = "B"
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Service) SubmitDraftPick(ctx context.Context, roomID, userID string, turnIndex int, talentID string) (*DraftPickResult, error) {
	_, _ = s.AdvanceDraft(ctx, roomID)

	now := s.clock.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var playerA string
	var playerB *string
	var state, filmA, filmB string
	var dbTurn int
	var turnExp *time.Time
	err = tx.QueryRow(ctx, `
		SELECT player_a_id::text, player_b_id::text, state, turn_index, turn_expires_at,
		       COALESCE(film_a_title, 'FILM A'), COALESCE(film_b_title, 'FILM B')
		FROM draft_rooms WHERE id = $1::uuid FOR UPDATE
	`, roomID).Scan(&playerA, &playerB, &state, &dbTurn, &turnExp, &filmA, &filmB)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if playerB == nil {
		return nil, ErrInvalidState
	}
	if userID != playerA && userID != *playerB {
		return nil, ErrForbidden
	}
	if state != "picking" {
		return nil, ErrInvalidState
	}
	if turnExp != nil && !now.Before(*turnExp) {
		return nil, ErrTurnExpired
	}
	if turnIndex != dbTurn {
		return nil, ErrTurnExpired
	}
	side, role := DraftTurnSpec(dbTurn)
	activeUser := playerA
	if side == "B" {
		activeUser = *playerB
	}
	if userID != activeUser {
		return nil, ErrNotYourTurn
	}

	var tName, tRole string
	var tCost, tTier int
	var active bool
	err = tx.QueryRow(ctx, `
		SELECT name, role, coin_cost, tier, active
		FROM dream_cast_talent WHERE id = $1::uuid
	`, strings.TrimSpace(talentID)).Scan(&tName, &tRole, &tCost, &tTier, &active)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &ValidationError{Field: "talentId", Message: "Talent not found."}
	}
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, &ValidationError{Field: "talentId", Message: tName + " is unavailable."}
	}
	if tRole != role {
		return nil, &ValidationError{Field: "talentId", Message: "Current turn requires " + role + "."}
	}

	var nameTaken bool
	_ = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM draft_picks
			WHERE room_id = $1::uuid AND (talent_id = $2::uuid OR LOWER(talent_name_snapshot) = LOWER($3))
		)
	`, roomID, talentID, tName).Scan(&nameTaken)
	if nameTaken {
		return nil, ErrCardTaken
	}

	res, err := s.insertDraftPickAndAdvanceTx(ctx, tx, roomID, playerA, *playerB, filmA, filmB, dbTurn, side, role, userID, talentID, tName, tCost, tTier, false, now, now.Add(DraftPickDuration))
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrCardTaken
		}
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.notifyDraft(roomID)
	return res, nil
}

func (s *Service) AdvanceDraft(ctx context.Context, roomID string) ([]DraftPickResult, error) {
	now := s.clock.Now().UTC()
	var results []DraftPickResult

	for step := 0; step < DraftTotalPicks; step++ {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return results, err
		}

		var playerA string
		var playerB *string
		var state, filmA, filmB string
		var dbTurn int
		var turnExp *time.Time
		err = tx.QueryRow(ctx, `
			SELECT player_a_id::text, player_b_id::text, state, turn_index, turn_expires_at,
			       COALESCE(film_a_title, 'FILM A'), COALESCE(film_b_title, 'FILM B')
			FROM draft_rooms WHERE id = $1::uuid FOR UPDATE
		`, roomID).Scan(&playerA, &playerB, &state, &dbTurn, &turnExp, &filmA, &filmB)
		if errors.Is(err, pgx.ErrNoRows) {
			_ = tx.Rollback(ctx)
			return results, ErrNotFound
		}
		if err != nil || state != "picking" || playerB == nil || turnExp == nil || now.Before(*turnExp) || dbTurn >= DraftTotalPicks {
			_ = tx.Rollback(ctx)
			if err != nil {
				return results, err
			}
			break
		}

		side, role := DraftTurnSpec(dbTurn)
		activeUser := playerA
		if side == "B" {
			activeUser = *playerB
		}

		var tid, tName string
		var tCost, tTier int
		err = tx.QueryRow(ctx, `
			SELECT t.id::text, t.name, t.coin_cost, t.tier
			FROM dream_cast_talent t
			WHERE t.active = TRUE
			  AND t.role = $2
			  AND NOT EXISTS (
				SELECT 1 FROM draft_picks dp
				WHERE dp.room_id = $1::uuid
				  AND (dp.talent_id = t.id OR LOWER(dp.talent_name_snapshot) = LOWER(t.name))
			  )
			ORDER BY t.coin_cost ASC, t.name ASC
			LIMIT 1
		`, roomID, role).Scan(&tid, &tName, &tCost, &tTier)
		if err != nil {
			_ = tx.Rollback(ctx)
			return results, err
		}

		pickAt := *turnExp
		nextExp := pickAt.Add(DraftPickDuration)
		res, err := s.insertDraftPickAndAdvanceTx(ctx, tx, roomID, playerA, *playerB, filmA, filmB, dbTurn, side, role, activeUser, tid, tName, tCost, tTier, true, pickAt, nextExp)
		if err != nil {
			_ = tx.Rollback(ctx)
			return results, err
		}
		if err := tx.Commit(ctx); err != nil {
			return results, err
		}
		results = append(results, *res)
	}
	return results, nil
}

func (s *Service) insertDraftPickAndAdvanceTx(
	ctx context.Context, tx pgx.Tx,
	roomID, playerA, playerB, filmA, filmB string,
	turnIndex int, side, role, userID, talentID, tName string,
	tCost, tTier int, autoPicked bool,
	pickedAt, nextExpires time.Time,
) (*DraftPickResult, error) {
	if _, err := tx.Exec(ctx, `
		INSERT INTO draft_picks (
			room_id, pick_order, user_id, role, talent_id,
			auto_picked, picked_at, talent_name_snapshot, coin_cost_snapshot, tier_snapshot
		) VALUES ($1::uuid, $2, $3::uuid, $4, $5::uuid, $6, $7, $8, $9, $10)
	`, roomID, turnIndex, userID, role, talentID, autoPicked, pickedAt, tName, tCost, tTier); err != nil {
		return nil, err
	}

	nextTurn := turnIndex + 1
	res := &DraftPickResult{
		RoomID:      roomID,
		PlayerAID:   playerA,
		PlayerBID:   playerB,
		Pick:        DraftPickView{PickOrder: turnIndex, Side: side, Role: role, TalentID: talentID, Name: tName, CoinCost: tCost, Tier: tTier, AutoPicked: autoPicked, PickedAt: pickedAt},
		NextTurnIdx: nextTurn,
		FilmATitle:  filmA,
		FilmBTitle:  filmB,
		ServerNow:   s.clock.Now().UTC(),
	}

	if nextTurn >= DraftTotalPicks {
		now := s.clock.Now().UTC()
		closes := now.Add(DraftVotingDuration)
		var creationID string
		title := filmA + " vs " + filmB
		if err := tx.QueryRow(ctx, `
			INSERT INTO studio_creations (
				type, creator_id, title, visibility, status,
				opens_at, closes_at, published_at, created_at
			) VALUES ('fanbase_draft', $1::uuid, $2, 'friends', 'published', $3, $4, $3, $3)
			RETURNING id::text
		`, playerA, title, now, closes).Scan(&creationID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE draft_rooms
			SET state = 'ready', turn_index = $2, turn_expires_at = NULL, creation_id = $3::uuid, updated_at = $4
			WHERE id = $1::uuid
		`, roomID, nextTurn, creationID, now); err != nil {
			return nil, err
		}
		if _, err := awardCreationPointsTx(ctx, tx, playerA, creationID, now); err != nil {
			return nil, err
		}
		res.Ready = true
		res.CreationID = &creationID
	} else {
		ns, nr := DraftTurnSpec(nextTurn)
		nu := playerA
		if ns == "B" {
			nu = playerB
		}
		if _, err := tx.Exec(ctx, `
			UPDATE draft_rooms
			SET turn_index = $2, turn_expires_at = $3, updated_at = $4
			WHERE id = $1::uuid
		`, roomID, nextTurn, nextExpires, pickedAt); err != nil {
			return nil, err
		}
		res.NextSide = ns
		res.NextRole = nr
		res.NextUserID = nu
		res.TurnExpires = &nextExpires
	}
	return res, nil
}

func (s *Service) loadDraftVoteView(ctx context.Context, creationID string, reveal bool) (*DraftVoteView, error) {
	var dv DraftVoteView
	var playerA, playerB, handleA, handleB string
	var filmA, filmB *string
	err := s.pool.QueryRow(ctx, `
		SELECT
			dr.id::text, dr.player_a_id::text, dr.player_b_id::text,
			ua.handle, ub.handle,
			dr.film_a_title, dr.film_b_title, dr.winner_side
		FROM draft_rooms dr
		JOIN users ua ON ua.id = dr.player_a_id
		JOIN users ub ON ub.id = dr.player_b_id
		WHERE dr.creation_id = $1::uuid
	`, creationID).Scan(&dv.RoomID, &playerA, &playerB, &handleA, &handleB, &filmA, &filmB, &dv.WinnerSide)
	if err != nil {
		return nil, err
	}
	if filmA != nil {
		dv.FilmATitle = *filmA
	}
	if filmB != nil {
		dv.FilmBTitle = *filmB
	}
	picks, err := s.loadDraftPicks(ctx, dv.RoomID, playerA)
	if err != nil {
		return nil, err
	}
	dv.FilmAPicks = make([]DraftPickView, 0, 4)
	dv.FilmBPicks = make([]DraftPickView, 0, 4)
	for _, p := range picks {
		if p.Side == "A" {
			dv.FilmAPicks = append(dv.FilmAPicks, p)
		} else {
			dv.FilmBPicks = append(dv.FilmBPicks, p)
		}
	}
	if reveal {
		ha, hb := handleA, handleB
		dv.FilmAOwner = &ha
		dv.FilmBOwner = &hb
		var aVotes, bVotes int
		_ = s.pool.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE choice = 'FILM_A'),
				COUNT(*) FILTER (WHERE choice = 'FILM_B')
			FROM community_votes
			WHERE target_type = 'creation' AND target_id = $1::uuid
		`, creationID).Scan(&aVotes, &bVotes)
		total := aVotes + bVotes
		aPct, bPct := 0, 0
		if total > 0 {
			aPct = (aVotes * 100) / total
			bPct = 100 - aPct
		}
		dv.FilmAVotes = &aVotes
		dv.FilmBVotes = &bVotes
		dv.FilmAPct = &aPct
		dv.FilmBPct = &bPct
	} else {
		dv.WinnerSide = nil
	}
	return &dv, nil
}