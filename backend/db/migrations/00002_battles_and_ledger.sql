-- +goose Up
-- +goose StatementBegin
CREATE TABLE battles (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mode                 TEXT NOT NULL CHECK (mode IN ('quiz_1v1', 'private_1v1', 'rematch', 'daily_solo', 'practice', 'bot')),
    is_ranked            BOOLEAN NOT NULL DEFAULT FALSE,
    is_bot               BOOLEAN NOT NULL DEFAULT FALSE,
    state                TEXT NOT NULL CHECK (state IN ('countdown', 'round_active', 'round_reveal', 'interval', 'climax_intro', 'finished', 'forfeited', 'cancelled')),
    current_round        SMALLINT NOT NULL DEFAULT 0 CHECK (current_round BETWEEN 0 AND 5),
    total_rounds         SMALLINT NOT NULL DEFAULT 5 CHECK (total_rounds = 5),
    round_started_at     TIMESTAMPTZ,
    round_expires_at     TIMESTAMPTZ,
    phase_ends_at        TIMESTAMPTZ,
    winner_user_id       UUID REFERENCES users(id),
    forfeited_by_user_id UUID REFERENCES users(id),
    finish_reason        TEXT CHECK (finish_reason IN ('completed', 'tie_time', 'draw', 'forfeit', 'cancelled')),
    settled_at           TIMESTAMPTZ,
    daily_ist_date       DATE,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at          TIMESTAMPTZ
);

CREATE INDEX idx_battles_state ON battles (state) WHERE state NOT IN ('finished', 'forfeited', 'cancelled');

CREATE TABLE match_invites (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code             CHAR(8) NOT NULL UNIQUE,
    mode             TEXT NOT NULL CHECK (mode IN ('quiz_1v1', 'draft_1v1', 'rematch')),
    host_user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    host_hero_id     UUID NOT NULL REFERENCES heroes(id),
    target_user_id   UUID REFERENCES users(id),
    source_battle_id UUID REFERENCES battles(id),
    status           TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'cancelled', 'expired')),
    battle_id        UUID REFERENCES battles(id),
    expires_at       TIMESTAMPTZ NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_match_invites_pending ON match_invites (code) WHERE status = 'pending';

CREATE TABLE battle_players (
    battle_id             UUID NOT NULL REFERENCES battles(id) ON DELETE CASCADE,
    user_id               UUID NOT NULL REFERENCES users(id),
    side                  CHAR(1) NOT NULL CHECK (side IN ('A', 'B')),
    hero_id               UUID NOT NULL REFERENCES heroes(id),
    account_type_snapshot TEXT NOT NULL CHECK (account_type_snapshot IN ('guest', 'saved')),
    score                 INT NOT NULL DEFAULT 0,
    correct_count         SMALLINT NOT NULL DEFAULT 0,
    correct_response_ms   INT NOT NULL DEFAULT 0,
    current_streak        SMALLINT NOT NULL DEFAULT 0,
    disconnected_at       TIMESTAMPTZ,
    grace_expires_at      TIMESTAMPTZ,
    rematch_accepted      BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (battle_id, user_id),
    UNIQUE (battle_id, side)
);

CREATE INDEX idx_battle_players_user ON battle_players (user_id, battle_id);

CREATE TABLE battle_rounds (
    battle_id   UUID NOT NULL REFERENCES battles(id) ON DELETE CASCADE,
    round_no    SMALLINT NOT NULL CHECK (round_no BETWEEN 1 AND 5),
    question_id UUID NOT NULL REFERENCES questions(id),
    multiplier  SMALLINT NOT NULL CHECK (multiplier IN (1, 2)),
    started_at  TIMESTAMPTZ,
    expires_at  TIMESTAMPTZ,
    revealed_at TIMESTAMPTZ,
    PRIMARY KEY (battle_id, round_no),
    UNIQUE (battle_id, question_id)
);

CREATE TABLE battle_answers (
    battle_id      UUID NOT NULL REFERENCES battles(id) ON DELETE CASCADE,
    round_no       SMALLINT NOT NULL CHECK (round_no BETWEEN 1 AND 5),
    user_id        UUID NOT NULL REFERENCES users(id),
    chosen_option  CHAR(1) NOT NULL CHECK (chosen_option IN ('A', 'B', 'C', 'D')),
    is_correct     BOOLEAN NOT NULL,
    response_ms    INT NOT NULL CHECK (response_ms >= 0),
    time_left_ms   INT NOT NULL CHECK (time_left_ms BETWEEN 0 AND 15000),
    base_points    INT NOT NULL CHECK (base_points >= 0),
    speed_bonus    INT NOT NULL CHECK (speed_bonus >= 0),
    points_awarded INT NOT NULL CHECK (points_awarded >= 0),
    received_at    TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (battle_id, round_no, user_id)
);

CREATE TABLE player_question_history (
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    seen_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, question_id)
);

CREATE INDEX idx_pqh_user_seen ON player_question_history (user_id, seen_at DESC);

CREATE TABLE score_ledger (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key        TEXT NOT NULL UNIQUE,
    user_id                UUID NOT NULL REFERENCES users(id),
    hero_id                UUID NOT NULL REFERENCES heroes(id),
    battle_id              UUID REFERENCES battles(id),
    source_type            TEXT NOT NULL CHECK (source_type IN ('ranked_battle', 'daily_solo', 'studio_award', 'admin_adjustment')),
    points                 INT NOT NULL,
    correct_count          SMALLINT NOT NULL DEFAULT 0,
    answered_count         SMALLINT NOT NULL DEFAULT 0,
    counts_for_war         BOOLEAN NOT NULL DEFAULT FALSE,
    counts_for_knowledge   BOOLEAN NOT NULL DEFAULT FALSE,
    counts_for_player_rank BOOLEAN NOT NULL DEFAULT FALSE,
    counts_for_studio_rank BOOLEAN NOT NULL DEFAULT FALSE,
    ist_week_start         DATE NOT NULL,
    ist_day                DATE NOT NULL,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_war ON score_ledger (ist_week_start, hero_id) WHERE counts_for_war = TRUE;
CREATE INDEX idx_ledger_user_day ON score_ledger (user_id, ist_day) WHERE counts_for_war = TRUE;
CREATE INDEX idx_ledger_knowledge ON score_ledger (hero_id) WHERE counts_for_knowledge = TRUE;
CREATE INDEX idx_ledger_player ON score_ledger (user_id) WHERE counts_for_player_rank = TRUE;
CREATE INDEX idx_ledger_studio ON score_ledger (user_id) WHERE counts_for_studio_rank = TRUE;

CREATE TABLE badges (
    code  TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    icon  TEXT NOT NULL
);

CREATE TABLE user_badges (
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    badge_code TEXT NOT NULL REFERENCES badges(code),
    earned_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, badge_code)
);

CREATE TABLE rivalry_weeks (
    ist_week_start DATE PRIMARY KEY,
    hero_a_id      UUID NOT NULL REFERENCES heroes(id),
    hero_b_id      UUID NOT NULL REFERENCES heroes(id),
    ends_at        TIMESTAMPTZ NOT NULL,
    CHECK (hero_a_id <> hero_b_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rivalry_weeks;
DROP TABLE IF EXISTS user_badges;
DROP TABLE IF EXISTS badges;
DROP TABLE IF EXISTS score_ledger;
DROP TABLE IF EXISTS player_question_history;
DROP TABLE IF EXISTS battle_answers;
DROP TABLE IF EXISTS battle_rounds;
DROP TABLE IF EXISTS battle_players;
DROP TABLE IF EXISTS match_invites;
DROP TABLE IF EXISTS battles;
-- +goose StatementEnd