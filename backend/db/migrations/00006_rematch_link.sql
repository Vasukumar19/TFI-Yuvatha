-- +goose Up
-- +goose StatementBegin
ALTER TABLE battles
    ADD COLUMN IF NOT EXISTS rematch_battle_id UUID REFERENCES battles(id);
ALTER TABLE battle_players
    ADD COLUMN IF NOT EXISTS rematch_declined BOOLEAN NOT NULL DEFAULT FALSE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE battle_players DROP COLUMN IF EXISTS rematch_declined;
ALTER TABLE battles DROP COLUMN IF EXISTS rematch_battle_id;
-- +goose StatementEnd