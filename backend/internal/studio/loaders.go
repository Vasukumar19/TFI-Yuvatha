package studio

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"tfi-yuvatha/backend/internal/auth"
)

func (s *Service) GetCreation(ctx context.Context, creationID string, viewer *auth.User, mineView bool) (*CreationView, error) {
	if err := s.settleIfExpired(ctx, creationID); err != nil {
		return nil, err
	}
	var c CreationView
	var creatorID, creatorHandle string
	var voteCount int
	err := s.pool.QueryRow(ctx, `
		SELECT
			sc.id::text, sc.type, sc.creator_id::text, u.handle, sc.title,
			sc.visibility, sc.status, sc.vote_count, sc.comment_count,
			sc.opens_at, sc.closes_at, sc.published_at, sc.created_at
		FROM studio_creations sc
		JOIN users u ON u.id = sc.creator_id
		WHERE sc.id = $1::uuid
	`, creationID).Scan(
		&c.ID, &c.Type, &creatorID, &creatorHandle, &c.Title,
		&c.Visibility, &c.Status, &voteCount, &c.CommentCount,
		&c.OpensAt, &c.ClosesAt, &c.PublishedAt, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	ok, err := s.canViewCreation(ctx, creationID, c.Type, creatorID, c.Visibility, c.Status, viewer)
	if err != nil {
		return nil, err
	}
	if !ok {
		if c.Visibility == VisFriends {
			return nil, ErrFriendsOnly
		}
		return nil, ErrForbidden
	}

	viewerID := ""
	if viewer != nil {
		viewerID = viewer.ID
	}
	c.IsMine = viewerID != "" && viewerID == creatorID

	if viewerID != "" {
		var ch string
		if err := s.pool.QueryRow(ctx, `
			SELECT choice FROM community_votes
			WHERE target_type = 'creation' AND target_id = $1::uuid AND user_id = $2::uuid
		`, creationID, viewerID).Scan(&ch); err == nil {
			c.HasVoted = true
			c.MyVote = &ch
		}
	}

	now := s.clock.Now().UTC()
	isOpen := c.Status == StatusPublished &&
		(c.OpensAt == nil || !now.Before(*c.OpensAt)) &&
		(c.ClosesAt == nil || now.Before(*c.ClosesAt))
	reveal := c.HasVoted || c.Status == StatusClosed || mineView || isAdminRole(viewer) || c.Type == TypeDreamCast
	c.Blind = !reveal
	if reveal {
		h := creatorHandle
		vc := voteCount
		c.CreatorHandle = &h
		c.VoteCount = &vc
	}
	c.CanVote = viewerID != "" && !c.IsMine && !c.HasVoted && isOpen &&
		(c.Type == TypeFanCourt || c.Type == TypeMultiverse || c.Type == TypeFanbaseDraft || c.Type == TypeReleaseClash)

	c.Comments = make([]CommentView, 0)
	if cRows, cErr := s.pool.Query(ctx, `
		SELECT id::text, chip_key, created_at
		FROM one_tap_comments
		WHERE creation_id = $1::uuid AND hidden = FALSE
		ORDER BY created_at DESC LIMIT 20
	`, creationID); cErr == nil {
		for cRows.Next() {
			var cm CommentView
			if scanErr := cRows.Scan(&cm.ID, &cm.ChipKey, &cm.CreatedAt); scanErr == nil {
				c.Comments = append(c.Comments, cm)
			}
		}
		cRows.Close()
	}

	switch c.Type {
	case TypeFanCourt:
		if fc, err := s.loadFanCourt(ctx, creationID, viewer, reveal, &c.CanVote); err == nil {
			c.FanCourt = fc
		}
	case TypeMultiverse:
		if mv, err := s.loadMultiverse(ctx, creationID, reveal); err == nil {
			c.Multiverse = mv
		}
	case TypeDialogueSituation:
		if dv, err := s.loadDialogue(ctx, creationID, viewer, mineView); err == nil {
			c.Dialogue = dv
		}
	case TypeFlopDoctor:
		if fd, err := s.loadFlopDoctor(ctx, creationID, viewer, mineView); err == nil {
			c.FlopDoctor = fd
		}
	case TypeDreamCast:
		if dc, err := s.loadDreamCast(ctx, creationID); err == nil {
			c.DreamCast = dc
		}
	case TypeFanbaseDraft:
		var pB *string
		_ = s.pool.QueryRow(ctx, `SELECT player_b_id::text FROM draft_rooms WHERE creation_id = $1::uuid`, creationID).Scan(&pB)
		if viewerID != "" && pB != nil && *pB == viewerID {
			c.CanVote = false
		}
		if dv, err := s.loadDraftVoteView(ctx, creationID, reveal); err == nil {
			c.Draft = dv
		}
	case TypeReleaseClash:
		if rc, err := s.loadReleaseClash(ctx, creationID, c.Status, c.OpensAt, c.ClosesAt, viewer, reveal, &c.CanVote); err == nil {
			c.ReleaseClash = rc
		}
	}
	return &c, nil
}

func (s *Service) loadFanCourt(ctx context.Context, creationID string, viewer *auth.User, reveal bool, canVote *bool) (*FanCourtView, error) {
	var fc FanCourtView
	var lawyerAID, lawyerBID, lawyerAHandle, lawyerBHandle, inviteCode *string
	err := s.pool.QueryRow(ctx, `
		SELECT
			fc.case_number, fc.question, fc.side_a_label, fc.side_b_label,
			fc.side_a_argument, fc.side_b_argument, fc.side_b_invite_code,
			fc.side_a_lawyer_id::text, fc.side_b_lawyer_id::text,
			ua.handle, ub.handle, fc.verdict
		FROM fan_court_cases fc
		LEFT JOIN users ua ON ua.id = fc.side_a_lawyer_id
		LEFT JOIN users ub ON ub.id = fc.side_b_lawyer_id
		WHERE fc.creation_id = $1::uuid
	`, creationID).Scan(
		&fc.CaseNumber, &fc.Question, &fc.SideALabel, &fc.SideBLabel,
		&fc.SideAArgument, &fc.SideBArgument, &inviteCode,
		&lawyerAID, &lawyerBID, &lawyerAHandle, &lawyerBHandle, &fc.Verdict,
	)
	if err != nil {
		return nil, err
	}
	fc.HasSideBInvite = inviteCode != nil && *inviteCode != ""
	viewerID := ""
	if viewer != nil {
		viewerID = viewer.ID
	}
	if viewerID != "" && ((lawyerAID != nil && *lawyerAID == viewerID) || (lawyerBID != nil && *lawyerBID == viewerID)) {
		*canVote = false
	}
	if viewerID != "" && lawyerAID != nil && *lawyerAID == viewerID && fc.SideBArgument == nil {
		fc.SideBInviteCode = inviteCode
	}
	if reveal {
		fc.SideALawyer = lawyerAHandle
		fc.SideBLawyer = lawyerBHandle
		var aVotes, bVotes int
		_ = s.pool.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE choice = 'SIDE_A'),
				COUNT(*) FILTER (WHERE choice = 'SIDE_B')
			FROM community_votes
			WHERE target_type = 'creation' AND target_id = $1::uuid
		`, creationID).Scan(&aVotes, &bVotes)
		total := aVotes + bVotes
		aPct, bPct := 0, 0
		if total > 0 {
			aPct = (aVotes * 100) / total
			bPct = 100 - aPct
		}
		fc.SideAVotes = &aVotes
		fc.SideBVotes = &bVotes
		fc.SideAPct = &aPct
		fc.SideBPct = &bPct
	} else {
		fc.Verdict = nil
	}
	return &fc, nil
}

func (s *Service) loadMultiverse(ctx context.Context, creationID string, reveal bool) (*MultiverseView, error) {
	var mv MultiverseView
	var opt1, opt2 string
	var opt3 *string
	err := s.pool.QueryRow(ctx, `
		SELECT film_prompt, role_to_swap, option_1, option_2, option_3, defense_line
		FROM multiverse_polls WHERE creation_id = $1::uuid
	`, creationID).Scan(&mv.FilmPrompt, &mv.RoleToSwap, &opt1, &opt2, &opt3, &mv.DefenseLine)
	if err != nil {
		return nil, err
	}
	opts := []MultiverseOptionView{
		{Key: "OPT_1", Label: opt1},
		{Key: "OPT_2", Label: opt2},
	}
	if opt3 != nil && strings.TrimSpace(*opt3) != "" {
		opts = append(opts, MultiverseOptionView{Key: "OPT_3", Label: *opt3})
	}
	if reveal {
		var c1, c2, c3 int
		_ = s.pool.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE choice = 'OPT_1'),
				COUNT(*) FILTER (WHERE choice = 'OPT_2'),
				COUNT(*) FILTER (WHERE choice = 'OPT_3')
			FROM community_votes
			WHERE target_type = 'creation' AND target_id = $1::uuid
		`, creationID).Scan(&c1, &c2, &c3)
		total := c1 + c2 + c3
		counts := []int{c1, c2, c3}
		maxVotes := 0
		for i := range opts {
			cnt := counts[i]
			pct := 0
			if total > 0 {
				pct = (cnt * 100) / total
			}
			opts[i].Votes = &cnt
			opts[i].Pct = &pct
			if cnt > maxVotes {
				maxVotes = cnt
			}
		}
		if total > 0 {
			agreed := maxVotes*2 > total
			mv.Agreed = &agreed
		}
	}
	mv.Options = opts
	return &mv, nil
}

func (s *Service) loadDialogue(ctx context.Context, creationID string, viewer *auth.User, mineView bool) (*DialogueView, error) {
	var dv DialogueView
	err := s.pool.QueryRow(ctx, `SELECT prompt_text FROM dialogue_situations WHERE creation_id = $1::uuid`, creationID).Scan(&dv.PromptText)
	if err != nil {
		return nil, err
	}
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM dialogue_entries WHERE situation_id = $1::uuid AND status = 'published'`, creationID).Scan(&dv.EntryCount)
	if viewer != nil {
		var me DialogueEntryView
		var vc int
		if err := s.pool.QueryRow(ctx, `
			SELECT id::text, punch_text, status, vote_count
			FROM dialogue_entries WHERE situation_id = $1::uuid AND author_id = $2::uuid
		`, creationID, viewer.ID).Scan(&me.ID, &me.PunchText, &me.Status, &vc); err == nil {
			me.IsMine = true
			me.VoteCount = &vc
			dv.MyEntry = &me
		}
	}
	pair, _ := s.GetDialoguePair(ctx, creationID, viewer, mineView)
	dv.Pair = pair
	return &dv, nil
}

func (s *Service) GetDialoguePair(ctx context.Context, situationID string, viewer *auth.User, revealOverride bool) (*DialoguePairView, error) {
	var pairID, eaID, ebID, eaText, ebText, eaAuthor, ebAuthor, eaHandle, ebHandle, eaStatus, ebStatus string
	var eaVotes, ebVotes int
	viewerID := ""
	if viewer != nil {
		viewerID = viewer.ID
	}
	err := s.pool.QueryRow(ctx, `
		SELECT
			dp.id::text,
			ea.id::text, ea.punch_text, ea.author_id::text, ua.handle, ea.status, ea.vote_count,
			eb.id::text, eb.punch_text, eb.author_id::text, ub.handle, eb.status, eb.vote_count
		FROM dialogue_pairs dp
		JOIN dialogue_entries ea ON ea.id = dp.entry_a_id
		JOIN dialogue_entries eb ON eb.id = dp.entry_b_id
		JOIN users ua ON ua.id = ea.author_id
		JOIN users ub ON ub.id = eb.author_id
		WHERE dp.situation_id = $1::uuid
		  AND ea.status = 'published' AND eb.status = 'published'
		ORDER BY
			CASE WHEN $2 <> '' AND ea.author_id::text <> $2 AND eb.author_id::text <> $2 THEN 0 ELSE 1 END ASC,
			dp.created_at DESC
		LIMIT 1
	`, situationID, viewerID).Scan(
		&pairID,
		&eaID, &eaText, &eaAuthor, &eaHandle, &eaStatus, &eaVotes,
		&ebID, &ebText, &ebAuthor, &ebHandle, &ebStatus, &ebVotes,
	)
	if err != nil {
		return nil, err
	}
	var myVote *string
	hasVoted := false
	if viewerID != "" {
		var ch string
		if err := s.pool.QueryRow(ctx, `
			SELECT choice FROM community_votes
			WHERE target_type = 'dialogue_pair' AND target_id = $1::uuid AND user_id = $2::uuid
		`, pairID, viewerID).Scan(&ch); err == nil {
			myVote = &ch
			hasVoted = true
		}
	}
	reveal := hasVoted || revealOverride || isAdminRole(viewer)
	isOwnPair := viewerID != "" && (viewerID == eaAuthor || viewerID == ebAuthor)
	pv := &DialoguePairView{
		PairID:   pairID,
		EntryA:   DialogueEntryView{ID: eaID, PunchText: eaText, Status: eaStatus, IsMine: viewerID != "" && viewerID == eaAuthor},
		EntryB:   DialogueEntryView{ID: ebID, PunchText: ebText, Status: ebStatus, IsMine: viewerID != "" && viewerID == ebAuthor},
		HasVoted: hasVoted,
		MyVote:   myVote,
		Blind:    !reveal,
		CanVote:  viewerID != "" && !isOwnPair && !hasVoted,
	}
	if reveal {
		ah, bh := eaHandle, ebHandle
		pv.EntryA.AuthorHandle = &ah
		pv.EntryB.AuthorHandle = &bh
		var ca, cb int
		_ = s.pool.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE choice = 'A'),
				COUNT(*) FILTER (WHERE choice = 'B')
			FROM community_votes
			WHERE target_type = 'dialogue_pair' AND target_id = $1::uuid
		`, pairID).Scan(&ca, &cb)
		pv.AVotes = &ca
		pv.BVotes = &cb
		pv.EntryA.VoteCount = &eaVotes
		pv.EntryB.VoteCount = &ebVotes
	}
	return pv, nil
}

func (s *Service) loadFlopDoctor(ctx context.Context, creationID string, viewer *auth.User, mineView bool) (*FlopDoctorView, error) {
	var fd FlopDoctorView
	err := s.pool.QueryRow(ctx, `SELECT film_title, problem_text FROM flop_doctor_cases WHERE creation_id = $1::uuid`, creationID).Scan(&fd.FilmTitle, &fd.ProblemText)
	if err != nil {
		return nil, err
	}
	viewerID := ""
	if viewer != nil {
		viewerID = viewer.ID
	}
	rows, err := s.pool.Query(ctx, `
		SELECT f.id::text, f.part, f.fix_text, f.status, f.author_id::text, u.handle, f.hit_count, f.avg_count, f.flop_count
		FROM flop_doctor_fixes f
		JOIN users u ON u.id = f.author_id
		WHERE f.case_id = $1::uuid
		  AND (f.status = 'published' OR f.author_id::text = $2 OR $3)
		ORDER BY f.created_at DESC LIMIT 20
	`, creationID, viewerID, isAdminRole(viewer))
	fd.Fixes = make([]FlopFixView, 0)
	if err != nil {
		return &fd, nil
	}
	defer rows.Close()
	for rows.Next() {
		var fx FlopFixView
		var authorID, authorHandle string
		var hit, avg, flop int
		if err := rows.Scan(&fx.ID, &fx.Part, &fx.FixText, &fx.Status, &authorID, &authorHandle, &hit, &avg, &flop); err != nil {
			continue
		}
		fx.IsMine = viewerID != "" && viewerID == authorID
		if viewerID != "" {
			var ch string
			if err := s.pool.QueryRow(ctx, `
				SELECT choice FROM community_votes
				WHERE target_type = 'flop_fix' AND target_id = $1::uuid AND user_id = $2::uuid
			`, fx.ID, viewerID).Scan(&ch); err == nil {
				fx.HasVoted = true
				fx.MyVote = &ch
			}
		}
		reveal := fx.HasVoted || mineView || isAdminRole(viewer)
		fx.Blind = !reveal
		fx.CanVote = viewerID != "" && !fx.IsMine && !fx.HasVoted && fx.Status == StatusPublished
		if reveal {
			ah := authorHandle
			fx.AuthorHandle = &ah
			fx.HitCount = &hit
			fx.AvgCount = &avg
			fx.FlopCount = &flop
		}
		fd.Fixes = append(fd.Fixes, fx)
	}
	return &fd, nil
}