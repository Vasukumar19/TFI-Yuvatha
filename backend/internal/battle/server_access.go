package battle

import "context"

// LoadStateForServer exposes server-only battle state ONLY for trusted backend
// workers (e.g., opt-in bot turns, restart recovery). Never serialize to clients.
func (e *Engine) LoadStateForServer(ctx context.Context, battleID string) (*BattleState, error) {
	return e.store.LoadBattle(ctx, battleID)
}

func (e *Engine) ListActiveBattleIDs(ctx context.Context) ([]string, error) {
	return e.store.ListActiveBattleIDs(ctx)
}