-- +goose Up
-- +goose StatementBegin
CREATE TABLE studio_creations (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type          TEXT NOT NULL CHECK (type IN ('dream_cast', 'fanbase_draft', 'dialogue_situation', 'multiverse', 'flop_doctor', 'fan_court', 'release_clash')),
    creator_id    UUID NOT NULL REFERENCES users(id),
    title         TEXT NOT NULL,
    visibility    TEXT NOT NULL CHECK (visibility IN ('friends', 'everyone')),
    status        TEXT NOT NULL CHECK (status IN ('draft', 'awaiting_opponent', 'in_review', 'published', 'rejected', 'hidden_by_reports', 'closed')),
    vote_count    INT NOT NULL DEFAULT 0,
    comment_count INT NOT NULL DEFAULT 0,
    report_count  INT NOT NULL DEFAULT 0,
    opens_at      TIMESTAMPTZ,
    closes_at     TIMESTAMPTZ,
    published_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_studio_feed ON studio_creations (type, status, visibility, created_at DESC);
CREATE INDEX idx_studio_creator ON studio_creations (creator_id, created_at DESC);

CREATE TABLE dream_cast_talent (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name      TEXT NOT NULL,
    role      TEXT NOT NULL CHECK (role IN ('HERO', 'HEROINE', 'VILLAIN', 'DIRECTOR', 'MUSIC')),
    coin_cost SMALLINT NOT NULL CHECK (coin_cost BETWEEN 1 AND 100),
    active    BOOLEAN NOT NULL DEFAULT TRUE,
    UNIQUE (name, role)
);

CREATE TABLE dream_casts (
    creation_id UUID PRIMARY KEY REFERENCES studio_creations(id) ON DELETE CASCADE,
    film_title  TEXT NOT NULL,
    total_coins SMALLINT NOT NULL CHECK (total_coins BETWEEN 1 AND 100)
);

CREATE TABLE dream_cast_picks (
    creation_id        UUID NOT NULL REFERENCES dream_casts(creation_id) ON DELETE CASCADE,
    role               TEXT NOT NULL CHECK (role IN ('HERO', 'HEROINE', 'VILLAIN', 'DIRECTOR', 'MUSIC')),
    talent_id          UUID NOT NULL REFERENCES dream_cast_talent(id),
    coin_cost_snapshot SMALLINT NOT NULL CHECK (coin_cost_snapshot BETWEEN 1 AND 100),
    PRIMARY KEY (creation_id, role)
);

CREATE TABLE draft_rooms (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creation_id     UUID REFERENCES studio_creations(id),
    player_a_id     UUID NOT NULL REFERENCES users(id),
    player_b_id     UUID NOT NULL REFERENCES users(id),
    state           TEXT NOT NULL CHECK (state IN ('waiting', 'picking', 'ready', 'closed', 'cancelled')),
    turn_index      SMALLINT NOT NULL DEFAULT 0 CHECK (turn_index BETWEEN 0 AND 8),
    turn_expires_at TIMESTAMPTZ,
    film_a_title    TEXT,
    film_b_title    TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (player_a_id <> player_b_id)
);

CREATE TABLE draft_picks (
    room_id     UUID NOT NULL REFERENCES draft_rooms(id) ON DELETE CASCADE,
    pick_order  SMALLINT NOT NULL CHECK (pick_order BETWEEN 0 AND 7),
    user_id     UUID NOT NULL REFERENCES users(id),
    role        TEXT NOT NULL CHECK (role IN ('HERO', 'VILLAIN', 'DIRECTOR', 'MUSIC')),
    talent_id   UUID NOT NULL REFERENCES dream_cast_talent(id),
    auto_picked BOOLEAN NOT NULL DEFAULT FALSE,
    picked_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (room_id, pick_order),
    UNIQUE (room_id, talent_id),
    UNIQUE (room_id, user_id, role)
);

CREATE TABLE dialogue_situations (
    creation_id UUID PRIMARY KEY REFERENCES studio_creations(id) ON DELETE CASCADE,
    prompt_text TEXT NOT NULL CHECK (char_length(prompt_text) BETWEEN 1 AND 90)
);

CREATE TABLE dialogue_entries (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    situation_id UUID NOT NULL REFERENCES dialogue_situations(creation_id) ON DELETE CASCADE,
    author_id    UUID NOT NULL REFERENCES users(id),
    punch_text   TEXT NOT NULL CHECK (char_length(punch_text) BETWEEN 1 AND 80),
    status       TEXT NOT NULL CHECK (status IN ('in_review', 'published', 'rejected', 'hidden_by_reports')),
    vote_count   INT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (situation_id, author_id)
);

CREATE TABLE dialogue_pairs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    situation_id UUID NOT NULL REFERENCES dialogue_situations(creation_id) ON DELETE CASCADE,
    entry_a_id   UUID NOT NULL REFERENCES dialogue_entries(id),
    entry_b_id   UUID NOT NULL REFERENCES dialogue_entries(id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (entry_a_id <> entry_b_id)
);

CREATE TABLE multiverse_polls (
    creation_id  UUID PRIMARY KEY REFERENCES studio_creations(id) ON DELETE CASCADE,
    film_prompt  TEXT NOT NULL,
    role_to_swap TEXT NOT NULL CHECK (role_to_swap IN ('HERO', 'VILLAIN', 'HEROINE', 'DIRECTOR')),
    option_1     TEXT NOT NULL,
    option_2     TEXT NOT NULL,
    option_3     TEXT,
    defense_line TEXT CHECK (defense_line IS NULL OR char_length(defense_line) <= 80)
);

CREATE TABLE flop_doctor_cases (
    creation_id  UUID PRIMARY KEY REFERENCES studio_creations(id) ON DELETE CASCADE,
    film_title   TEXT NOT NULL,
    problem_text TEXT NOT NULL CHECK (char_length(problem_text) BETWEEN 1 AND 120)
);

CREATE TABLE flop_doctor_fixes (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    case_id    UUID NOT NULL REFERENCES flop_doctor_cases(creation_id) ON DELETE CASCADE,
    author_id  UUID NOT NULL REFERENCES users(id),
    part       TEXT NOT NULL CHECK (part IN ('SECOND_HALF', 'CLIMAX', 'VILLAIN', 'SONGS')),
    fix_text   TEXT NOT NULL CHECK (char_length(fix_text) BETWEEN 1 AND 120),
    status     TEXT NOT NULL CHECK (status IN ('in_review', 'published', 'rejected', 'hidden_by_reports')),
    hit_count  INT NOT NULL DEFAULT 0,
    avg_count  INT NOT NULL DEFAULT 0,
    flop_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE fan_court_cases (
    creation_id      UUID PRIMARY KEY REFERENCES studio_creations(id) ON DELETE CASCADE,
    case_number      BIGSERIAL UNIQUE,
    question         TEXT NOT NULL,
    side_a_label     TEXT NOT NULL,
    side_b_label     TEXT NOT NULL,
    side_a_argument  TEXT,
    side_b_argument  TEXT,
    side_a_lawyer_id UUID REFERENCES users(id),
    side_b_lawyer_id UUID REFERENCES users(id),
    verdict          TEXT CHECK (verdict IN ('SIDE_A', 'SIDE_B', 'TIE'))
);

CREATE TABLE release_clashes (
    creation_id      UUID PRIMARY KEY REFERENCES studio_creations(id) ON DELETE CASCADE,
    film_a_id        UUID NOT NULL REFERENCES dream_casts(creation_id),
    film_b_id        UUID NOT NULL REFERENCES dream_casts(creation_id),
    opponent_user_id UUID REFERENCES users(id),
    is_featured      BOOLEAN NOT NULL DEFAULT FALSE,
    opponent_status  TEXT NOT NULL DEFAULT 'accepted' CHECK (opponent_status IN ('accepted', 'pending', 'declined')),
    winner_side      CHAR(1) CHECK (winner_side IN ('A', 'B', 'T')),
    CHECK (film_a_id <> film_b_id)
);

CREATE TABLE community_votes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_type TEXT NOT NULL CHECK (target_type IN ('creation', 'dialogue_pair', 'flop_fix')),
    target_id   UUID NOT NULL,
    user_id     UUID NOT NULL REFERENCES users(id),
    choice      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (target_type, target_id, user_id)
);

CREATE TABLE one_tap_comments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creation_id UUID NOT NULL REFERENCES studio_creations(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id),
    chip_key    TEXT NOT NULL CHECK (chip_key IN ('fdfs', 'producer_pareshan', 'trailer_when', 'ticket_save', 'budget_who')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE moderation_reports (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reporter_id UUID NOT NULL REFERENCES users(id),
    target_type TEXT NOT NULL,
    target_id   UUID NOT NULL,
    reason      TEXT NOT NULL CHECK (reason IN ('abuse', 'personal_life', 'family', 'caste_region', 'spam', 'other')),
    notes       TEXT,
    status      TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'actioned', 'dismissed')),
    resolved_by UUID REFERENCES users(id),
    resolved_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (reporter_id, target_type, target_id)
);

CREATE INDEX idx_reports_open ON moderation_reports (target_type, target_id) WHERE status = 'open';

CREATE TABLE blocklist_terms (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    term       TEXT NOT NULL UNIQUE,
    category   TEXT NOT NULL CHECK (category IN ('abuse', 'personal', 'family', 'caste', 'region')),
    match_mode TEXT NOT NULL DEFAULT 'word' CHECK (match_mode IN ('word', 'substring', 'regex')),
    active     BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE moderation_actions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id    UUID NOT NULL REFERENCES users(id),
    target_type TEXT NOT NULL,
    target_id   UUID NOT NULL,
    decision    TEXT NOT NULL,
    reason      TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE notifications (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type       TEXT NOT NULL,
    payload    JSONB NOT NULL DEFAULT '{}'::jsonb,
    read_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notifications_user_unread ON notifications (user_id, created_at DESC) WHERE read_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS moderation_actions;
DROP TABLE IF EXISTS blocklist_terms;
DROP TABLE IF EXISTS moderation_reports;
DROP TABLE IF EXISTS one_tap_comments;
DROP TABLE IF EXISTS community_votes;
DROP TABLE IF EXISTS release_clashes;
DROP TABLE IF EXISTS fan_court_cases;
DROP TABLE IF EXISTS flop_doctor_fixes;
DROP TABLE IF EXISTS flop_doctor_cases;
DROP TABLE IF EXISTS multiverse_polls;
DROP TABLE IF EXISTS dialogue_pairs;
DROP TABLE IF EXISTS dialogue_entries;
DROP TABLE IF EXISTS dialogue_situations;
DROP TABLE IF EXISTS draft_picks;
DROP TABLE IF EXISTS draft_rooms;
DROP TABLE IF EXISTS dream_cast_picks;
DROP TABLE IF EXISTS dream_casts;
DROP TABLE IF EXISTS dream_cast_talent;
DROP TABLE IF EXISTS studio_creations;
-- +goose StatementEnd