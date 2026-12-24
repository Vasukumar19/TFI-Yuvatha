package realtime

import (
	"context"
	"time"

	"tfi-yuvatha/backend/internal/battle"
)

func (h *Hub) broadcastRematchState(rs *battle.RematchState) {
	if rs == nil {
		return
	}
	if rs.NewBattleID != nil {
		if stNew, err := h.engine.LoadStateForServer(context.Background(), *rs.NewBattleID); err == nil {
			h.trackBattle(stNew.Battle.ID, stNew.Battle.State, stNew.Battle.CurrentRound)
		}
	}
	h.sendEvent(rs.PlayerAUserID, "battle.rematch_state", "", rs.BattleID, RematchView{
		MeAccepted:    rs.PlayerAAccept,
		RivalAccepted: rs.PlayerBAccept,
		Declined:      rs.Declined,
		NewBattleID:   rs.NewBattleID,
	})
	h.sendEvent(rs.PlayerBUserID, "battle.rematch_state", "", rs.BattleID, RematchView{
		MeAccepted:    rs.PlayerBAccept,
		RivalAccepted: rs.PlayerAAccept,
		Declined:      rs.Declined,
		NewBattleID:   rs.NewBattleID,
	})
}

func (h *Hub) createMatchBattle(ctx context.Context, mode, userA, heroA, userB, heroB string) (*battle.Battle, *PlayerCard, *PlayerCard, error) {
	cardA, err := h.meta.GetPlayerCard(ctx, userA, heroA)
	if err != nil {
		return nil, nil, nil, err
	}
	cardB, err := h.meta.GetPlayerCard(ctx, userB, heroB)
	if err != nil {
		return nil, nil, nil, err
	}
	isRanked := cardA.AccountType == "saved" && cardB.AccountType == "saved"
	b, err := h.engine.CreateBattle(ctx, battle.CreateBattleInput{
		Mode:     mode,
		IsRanked: isRanked,
		IsBot:    false,
		PlayerA:  battle.PlayerSpec{UserID: cardA.UserID, HeroID: cardA.HeroID, AccountType: cardA.AccountType},
		PlayerB:  battle.PlayerSpec{UserID: cardB.UserID, HeroID: cardB.HeroID, AccountType: cardB.AccountType},
	})
	if err != nil {
		return nil, nil, nil, err
	}
	h.trackBattle(b.ID, b.State, b.CurrentRound)
	return b, cardA, cardB, nil
}

func (h *Hub) CreateBotBattle(ctx context.Context, humanUserID string) (*battle.Battle, *PlayerCard, error) {
	if h.queue != nil {
		_ = h.queue.Cancel(ctx, humanUserID)
	}
	human, err := h.meta.GetPlayerCard(ctx, humanUserID, "")
	if err != nil {
		return nil, nil, err
	}
	bot, err := h.meta.EnsureBotUser(ctx, human.HeroID)
	if err != nil {
		return nil, nil, err
	}
	b, err := h.engine.CreateBattle(ctx, battle.CreateBattleInput{
		Mode:     "bot",
		IsRanked: false,
		IsBot:    true,
		PlayerA:  battle.PlayerSpec{UserID: human.UserID, HeroID: human.HeroID, AccountType: human.AccountType},
		PlayerB:  battle.PlayerSpec{UserID: bot.UserID, HeroID: bot.HeroID, AccountType: "guest"},
	})
	if err != nil {
		return nil, nil, err
	}
	h.trackBattle(b.ID, b.State, b.CurrentRound)
	return b, bot, nil
}

func (h *Hub) notifyMatchFound(battleID, mode string, isBot, isRanked bool, cardA, cardB *PlayerCard, now time.Time) {
	h.sendEvent(cardA.UserID, "match.found", "", battleID, map[string]any{
		"mode":      mode,
		"roomId":    battleID,
		"isBot":     isBot,
		"isRanked":  isRanked,
		"opponent":  publicCard(*cardB),
		"serverNow": now,
	})
	h.sendEvent(cardB.UserID, "match.found", "", battleID, map[string]any{
		"mode":      mode,
		"roomId":    battleID,
		"isBot":     isBot,
		"isRanked":  isRanked,
		"opponent":  publicCard(*cardA),
		"serverNow": now,
	})
}

func (h *Hub) broadcastReveal(_ context.Context, st *battle.BattleState, rev *battle.RoundReveal, now time.Time) {
	for i := 0; i < 2; i++ {
		uid := st.Players[i].UserID
		h.sendEvent(uid, "battle.round_reveal", "", st.Battle.ID, personalizeReveal(rev, uid, now))
	}
}

func (h *Hub) broadcastTransition(_ context.Context, st *battle.BattleState, now time.Time) {
	switch st.Battle.State {
	case battle.StateCountdown:
		for _, p := range st.Players {
			h.sendEvent(p.UserID, "battle.countdown", "", st.Battle.ID, map[string]any{
				"startsAt":  st.Battle.PhaseEndsAt,
				"serverNow": now,
			})
		}
	case battle.StateRoundActive:
		r := st.RoundByNo(st.Battle.CurrentRound)
		if r == nil {
			return
		}
		pub := r.Question.Public()
		for _, p := range st.Players {
			h.sendEvent(p.UserID, "battle.round_start", "", st.Battle.ID, map[string]any{
				"round":          r.RoundNo,
				"category":       pub.Category,
				"prompt":         pub.Prompt,
				"options":        pub.Options,
				"multiplier":     r.Multiplier,
				"roundStartedAt": r.StartedAt,
				"roundExpiresAt": r.ExpiresAt,
				"isTest":         pub.IsTest,
				"serverNow":      now,
			})
		}
	case battle.StateInterval:
		for i := 0; i < 2; i++ {
			me := st.Players[i]
			rival := st.Players[1-i]
			h.sendEvent(me.UserID, "battle.interval", "", st.Battle.ID, map[string]any{
				"endsAt":     st.Battle.PhaseEndsAt,
				"scores":     ScorePair{Me: me.Score, Rival: rival.Score},
				"roundStrip": buildRoundStrip(st, me.UserID),
				"serverNow":  now,
			})
		}
	case battle.StateClimaxIntro:
		for i := 0; i < 2; i++ {
			me := st.Players[i]
			rival := st.Players[1-i]
			h.sendEvent(me.UserID, "battle.climax_intro", "", st.Battle.ID, map[string]any{
				"endsAt":    st.Battle.PhaseEndsAt,
				"scores":    ScorePair{Me: me.Score, Rival: rival.Score},
				"serverNow": now,
			})
		}
	}
}

func (h *Hub) broadcastFinished(ctx context.Context, st *battle.BattleState, res *battle.Result, now time.Time) {
	cards := [2]*PlayerCard{}
	for i := 0; i < 2; i++ {
		c, err := h.meta.GetPlayerCard(ctx, st.Players[i].UserID, st.Players[i].HeroID)
		if err == nil {
			cards[i] = c
		} else {
			cards[i] = &PlayerCard{UserID: st.Players[i].UserID, Handle: "Fan"}
		}
	}
	for i := 0; i < 2; i++ {
		h.sendEvent(st.Players[i].UserID, "battle.finished", "", st.Battle.ID, personalizeResult(st, res, cards, i, now))
	}
}

func (h *Hub) buildSnapshot(ctx context.Context, battleID, viewerID string) (*SnapshotPayload, error) {
	snap, err := h.engine.GetSnapshot(ctx, battleID, viewerID)
	if err != nil {
		return nil, err
	}
	st, err := h.engine.LoadStateForServer(ctx, battleID)
	if err != nil {
		return nil, err
	}
	pIdx := st.PlayerIndex(viewerID)
	if pIdx < 0 {
		return nil, battle.ErrNotPlayer
	}
	oIdx := 1 - pIdx

	cards := [2]*PlayerCard{}
	for i := 0; i < 2; i++ {
		c, err := h.meta.GetPlayerCard(ctx, st.Players[i].UserID, st.Players[i].HeroID)
		if err == nil {
			cards[i] = c
		} else {
			cards[i] = &PlayerCard{UserID: st.Players[i].UserID, Handle: "Fan", HeroID: st.Players[i].HeroID}
		}
	}

	myChoice := ""
	if ansMap := st.Answers[st.Battle.CurrentRound]; ansMap != nil {
		if myAns, ok := ansMap[viewerID]; ok {
			myChoice = myAns.ChosenOption
		}
	}

	out := &SnapshotPayload{
		BattleID:                   snap.BattleID,
		Mode:                       st.Battle.Mode,
		IsRanked:                   st.Battle.IsRanked,
		IsBot:                      st.Battle.IsBot,
		State:                      snap.State,
		Round:                      snap.Round,
		TotalRounds:                snap.TotalRounds,
		Multiplier:                 snap.Multiplier,
		Me:                         publicCard(*cards[pIdx]),
		Opponent:                   publicCard(*cards[oIdx]),
		Scores:                     ScorePair{Me: st.Players[pIdx].Score, Rival: st.Players[oIdx].Score},
		Question:                   snap.ActiveQuestion,
		RoundStartedAt:             snap.RoundStartedAt,
		RoundExpiresAt:             snap.RoundExpiresAt,
		PhaseEndsAt:                snap.PhaseEndsAt,
		MyChoice:                   myChoice,
		MyChoiceSubmitted:          snap.MyChoiceSubmitted,
		RivalAnswered:              snap.RivalAnswered,
		OpponentDisconnectGraceEnd: snap.OpponentDisconnectExpires,
		RoundStrip:                 buildRoundStrip(st, viewerID),
		ServerNow:                  snap.ServerNow,
	}
	if snap.LastReveal != nil {
		lr := personalizeReveal(snap.LastReveal, viewerID, snap.ServerNow)
		out.LastReveal = &lr
	}
	if snap.Result != nil {
		fin := personalizeResult(st, snap.Result, cards, pIdx, snap.ServerNow)
		out.Result = &fin
		if !st.Battle.IsBot {
			out.Rematch = &RematchView{
				MeAccepted:    st.Players[pIdx].RematchAccepted,
				RivalAccepted: st.Players[oIdx].RematchAccepted,
				Declined:      st.Players[pIdx].RematchDeclined || st.Players[oIdx].RematchDeclined,
				NewBattleID:   st.Battle.RematchBattleID,
			}
		}
	}
	return out, nil
}

func publicCard(c PlayerCard) PlayerCard {
	c.UserID = ""
	return c
}

func personalizeReveal(rev *battle.RoundReveal, viewerID string, now time.Time) RoundRevealPayload {
	var out RoundRevealPayload
	out.Round = rev.Round
	out.CorrectOption = rev.CorrectOption
	out.SameChoice = rev.SameChoice
	out.ServerNow = now
	for _, pr := range rev.Players {
		award := RoundAward{
			Base:       pr.BasePoints,
			SpeedBonus: pr.SpeedBonus,
			Multiplier: pr.Multiplier,
			Total:      pr.PointsAwarded,
			IsCorrect:  pr.IsCorrect,
			ResponseMs: pr.ResponseMs,
		}
		if pr.UserID == viewerID {
			out.Choices.Me = pr.ChosenOption
			out.Scores.Me = pr.NewTotalScore
			out.RoundAward.Me = award
			out.Streak3 = pr.Streak3
		} else {
			out.Choices.Rival = pr.ChosenOption
			out.Scores.Rival = pr.NewTotalScore
			out.RoundAward.Rival = award
		}
	}
	return out
}

func personalizeResult(st *battle.BattleState, res *battle.Result, cards [2]*PlayerCard, pIdx int, now time.Time) FinishedPayload {
	oIdx := 1 - pIdx
	me := st.Players[pIdx]
	rival := st.Players[oIdx]

	var winnerHandle *string
	if res.WinnerUserID != nil {
		wh := cards[oIdx].Handle
		if *res.WinnerUserID == me.UserID {
			wh = cards[pIdx].Handle
		}
		winnerHandle = &wh
	}
	var forfeitHandle *string
	if res.ForfeitedByUserID != nil {
		fh := cards[oIdx].Handle
		if *res.ForfeitedByUserID == me.UserID {
			fh = cards[pIdx].Handle
		}
		forfeitHandle = &fh
	}

	return FinishedPayload{
		Reason:            res.FinishReason,
		WinnerHandle:      winnerHandle,
		IsWinner:          res.WinnerUserID != nil && *res.WinnerUserID == me.UserID,
		IsDraw:            res.WinnerUserID == nil,
		ForfeitedByHandle: forfeitHandle,
		IsRanked:          st.Battle.IsRanked,
		IsBot:             st.Battle.IsBot,
		Scores:            ScorePair{Me: me.Score, Rival: rival.Score},
		CorrectCount:      ScorePair{Me: me.CorrectCount, Rival: rival.CorrectCount},
		CorrectResponseMs: ScorePair{Me: me.CorrectResponseMs, Rival: rival.CorrectResponseMs},
		RoundStrip:        buildRoundStrip(st, me.UserID),
		ServerNow:         now,
	}
}

func buildRoundStrip(st *battle.BattleState, userID string) []RoundStripItem {
	items := make([]RoundStripItem, 0, len(st.Rounds))
	for _, r := range st.Rounds {
		if r.RevealedAt == nil {
			continue
		}
		item := RoundStripItem{Round: r.RoundNo, Points: 0, Status: "timeout"}
		if ansMap := st.Answers[r.RoundNo]; ansMap != nil {
			if ans, ok := ansMap[userID]; ok {
				if ans.IsCorrect {
					item.Status = "correct"
					item.Points = ans.PointsAwarded
				} else {
					item.Status = "wrong"
				}
			}
		}
		items = append(items, item)
	}
	return items
}