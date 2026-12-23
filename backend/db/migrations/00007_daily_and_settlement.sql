-- +goose Up
-- +goose StatementBegin
ALTER TABLE battle_players
    ADD COLUMN IF NOT EXISTS xp_awarded     INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS points_counted BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS cap_reason     TEXT CHECK (cap_reason IN ('guest', 'bot', 'unranked', 'daily_cap', 'opponent_cap')),
    ADD COLUMN IF NOT EXISTS badges_earned  TEXT[] NOT NULL DEFAULT '{}';

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS last_daily_ist_date DATE;

CREATE UNIQUE INDEX IF NOT EXISTS uq_score_ledger_battle_user
    ON score_ledger (battle_id, user_id)
    WHERE source_type = 'ranked_battle' AND battle_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_ledger_month
    ON score_ledger (ist_day, hero_id)
    WHERE counts_for_war = TRUE;

CREATE TABLE IF NOT EXISTS daily_attempts (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    daily_ist_date DATE NOT NULL,
    status         TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed')),
    question_ids   UUID[] NOT NULL,
    current_index  SMALLINT NOT NULL DEFAULT 0 CHECK (current_index BETWEEN 0 AND 5),
    correct_count  SMALLINT NOT NULL DEFAULT 0 CHECK (correct_count BETWEEN 0 AND 5),
    answers_json   JSONB NOT NULL DEFAULT '[]'::jsonb,
    started_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at   TIMESTAMPTZ,
    UNIQUE (user_id, daily_ist_date)
);

CREATE INDEX IF NOT EXISTS idx_daily_attempts_user_date
    ON daily_attempts (user_id, daily_ist_date DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_daily_attempts_user_date;
DROP TABLE IF EXISTS daily_attempts;
DROP INDEX IF EXISTS idx_ledger_month;
DROP INDEX IF EXISTS uq_score_ledger_battle_user;
ALTER TABLE users DROP COLUMN IF EXISTS last_daily_ist_date;
ALTER TABLE battle_players
    DROP COLUMN IF EXISTS badges_earned,
    DROP COLUMN IF EXISTS cap_reason,
    DROP COLUMN IF EXISTS points_counted,
    DROP COLUMN IF EXISTS xp_awarded;
-- +goose StatementEnd