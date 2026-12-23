-- +goose Up
-- +goose StatementBegin
ALTER TABLE battles DROP CONSTRAINT IF EXISTS battles_state_check;
ALTER TABLE battles
    ADD CONSTRAINT battles_state_check
    CHECK (state IN ('waiting', 'countdown', 'round_active', 'round_reveal', 'interval', 'climax_intro', 'completed', 'finished', 'forfeited', 'cancelled'));

ALTER TABLE battle_players
    ADD COLUMN IF NOT EXISTS last_reveal_seen_round SMALLINT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_battles_active_v2
    ON battles (state) WHERE state NOT IN ('completed', 'finished', 'forfeited', 'cancelled');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_battles_active_v2;
ALTER TABLE battle_players DROP COLUMN IF EXISTS last_reveal_seen_round;
ALTER TABLE battles DROP CONSTRAINT IF EXISTS battles_state_check;
ALTER TABLE battles
    ADD CONSTRAINT battles_state_check
    CHECK (state IN ('countdown', 'round_active', 'round_reveal', 'interval', 'climax_intro', 'finished', 'forfeited', 'cancelled'));
-- +goose StatementEnd