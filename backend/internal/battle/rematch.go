package battle

import (
	"context"
	"errors"
)

var (
	ErrRematchNotAllowed = errors.New("rematch is only available after a finished non-bot battle")
	ErrRematchDeclined   = errors.New("rematch was declined")
)

type RematchState struct {
	BattleID      string  `json:"battleId"`
	PlayerAAccept bool    `json:"playerAAccepted"`
	PlayerBAccept bool    `json:"playerBAccepted"`
	PlayerAUserID string  `json:"playerAUserId"`
	PlayerBUserID string  `json:"playerBUserId"`
	Declined      bool    `json:"declined"`
	NewBattleID   *string `json:"newBattleId,omitempty"`
}

// Rematch records one player's request/accept/decline.
// Only when BOTH players accept does it atomically create exactly one new battle.
func (e *Engine) Rematch(ctx context.Context, battleID, userID, action string) (*RematchState, error) {
	var out RematchState
	var needCreate bool
	var isRanked bool
	var pA, pB PlayerSpec

	err := e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		pIdx := st.PlayerIndex(userID)
		if pIdx < 0 {
			return ErrNotPlayer
		}
		if !IsTerminalState(st.Battle.State) || st.Battle.IsBot {
			return ErrRematchNotAllowed
		}

		// Already created a rematch battle? Return it idempotently.
		if st.Battle.RematchBattleID != nil {
			out = RematchState{
				BattleID:      battleID,
				PlayerAUserID: st.Players[0].UserID,
				PlayerBUserID: st.Players[1].UserID,
				PlayerAAccept: true,
				PlayerBAccept: true,
				NewBattleID:   st.Battle.RematchBattleID,
			}
			return nil
		}

		switch action {
		case "decline":
			st.Players[pIdx].RematchDeclined = true
			st.Players[pIdx].RematchAccepted = false
			if err := tx.SavePlayers(ctx, st.Players); err != nil {
				return err
			}
		case "request", "accept":
			if st.Players[0].RematchDeclined || st.Players[1].RematchDeclined {
				return ErrRematchDeclined
			}
			wasAccepted := st.Players[pIdx].RematchAccepted
			st.Players[pIdx].RematchAccepted = true
			if err := tx.SavePlayers(ctx, st.Players); err != nil {
				return err
			}
			if !wasAccepted && st.Players[0].RematchAccepted && st.Players[1].RematchAccepted {
				needCreate = true
				pA = PlayerSpec{UserID: st.Players[0].UserID, HeroID: st.Players[0].HeroID, AccountType: st.Players[0].AccountTypeSnapshot}
				pB = PlayerSpec{UserID: st.Players[1].UserID, HeroID: st.Players[1].HeroID, AccountType: st.Players[1].AccountTypeSnapshot}
				isRanked = st.Battle.IsRanked && pA.AccountType == "saved" && pB.AccountType == "saved"
			}
		default:
			return ErrWrongState
		}

		out = RematchState{
			BattleID:      battleID,
			PlayerAUserID: st.Players[0].UserID,
			PlayerBUserID: st.Players[1].UserID,
			PlayerAAccept: st.Players[0].RematchAccepted,
			PlayerBAccept: st.Players[1].RematchAccepted,
			Declined:      st.Players[0].RematchDeclined || st.Players[1].RematchDeclined,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !needCreate {
		return &out, nil
	}

	// Create the new rematch battle and attach its ID atomically (double-checked under lock!).
	newBattle, err := e.CreateBattle(ctx, CreateBattleInput{
		Mode:     "rematch",
		IsRanked: isRanked,
		PlayerA:  pA,
		PlayerB:  pB,
	})
	if err != nil {
		return nil, err
	}

	err = e.store.WithLockedBattle(ctx, battleID, func(st *BattleState, tx TxHandle) error {
		if st.Battle.RematchBattleID != nil {
			out.NewBattleID = st.Battle.RematchBattleID
			return nil
		}
		id := newBattle.ID
		st.Battle.RematchBattleID = &id
		if err := tx.SaveBattle(ctx, st.Battle); err != nil {
			return err
		}
		out.NewBattleID = &id
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}