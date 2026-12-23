-- +goose Up
-- +goose StatementBegin
-- 1. Dream Cast: genre tags (max 3), multi-slot picks (up to 2 SUPPORTING + 1 COMEDIAN), unique talent name per film.
ALTER TABLE dream_casts
    ADD COLUMN IF NOT EXISTS genre_tags TEXT[] NOT NULL DEFAULT ARRAY[]::text[];

ALTER TABLE dream_casts DROP CONSTRAINT IF EXISTS dream_casts_genre_tags_check;
ALTER TABLE dream_casts
    ADD CONSTRAINT dream_casts_genre_tags_check CHECK (cardinality(genre_tags) <= 3);

ALTER TABLE dream_cast_picks
    ADD COLUMN IF NOT EXISTS slot_key TEXT;

UPDATE dream_cast_picks
SET slot_key = CASE WHEN role = 'SUPPORTING' THEN 'SUPPORTING_1' ELSE role END
WHERE slot_key IS NULL;

ALTER TABLE dream_cast_picks
    ALTER COLUMN slot_key SET NOT NULL;

ALTER TABLE dream_cast_picks DROP CONSTRAINT IF EXISTS dream_cast_picks_pkey;
ALTER TABLE dream_cast_picks
    ADD PRIMARY KEY (creation_id, slot_key);

ALTER TABLE dream_cast_picks DROP CONSTRAINT IF EXISTS dream_cast_picks_slot_key_check;
ALTER TABLE dream_cast_picks
    ADD CONSTRAINT dream_cast_picks_slot_key_check
    CHECK (slot_key IN ('HERO', 'HEROINE', 'VILLAIN', 'DIRECTOR', 'MUSIC', 'COMEDIAN', 'SUPPORTING_1', 'SUPPORTING_2'));

ALTER TABLE dream_cast_picks DROP CONSTRAINT IF EXISTS dream_cast_picks_unique_talent;
ALTER TABLE dream_cast_picks
    ADD CONSTRAINT dream_cast_picks_unique_talent UNIQUE (creation_id, talent_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_dream_cast_picks_unique_name
    ON dream_cast_picks (creation_id, LOWER(talent_name_snapshot))
    WHERE talent_name_snapshot IS NOT NULL;

-- 2. Fanbase Draft: waiting rooms with invite code, winner tracking, snapshots, unique talent name per room.
ALTER TABLE draft_rooms
    ALTER COLUMN player_b_id DROP NOT NULL;

ALTER TABLE draft_rooms
    ADD COLUMN IF NOT EXISTS invite_code CHAR(8) UNIQUE,
    ADD COLUMN IF NOT EXISTS invite_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS visibility TEXT NOT NULL DEFAULT 'friends' CHECK (visibility IN ('friends', 'everyone')),
    ADD COLUMN IF NOT EXISTS winner_side CHAR(1) CHECK (winner_side IN ('A', 'B', 'T')),
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

ALTER TABLE draft_picks
    ADD COLUMN IF NOT EXISTS talent_name_snapshot TEXT,
    ADD COLUMN IF NOT EXISTS coin_cost_snapshot SMALLINT,
    ADD COLUMN IF NOT EXISTS tier_snapshot SMALLINT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_draft_picks_unique_name
    ON draft_picks (room_id, LOWER(talent_name_snapshot))
    WHERE talent_name_snapshot IS NOT NULL;

-- 3. Release Clash: consent response timestamp & lookup index.
ALTER TABLE release_clashes
    ADD COLUMN IF NOT EXISTS responded_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_release_clashes_opponent_pending
    ON release_clashes (opponent_user_id)
    WHERE opponent_status = 'pending';

-- 4. Seed Phase 6 dialogue keys into app_dialogues (exact verbatim lines from dialogues.ts).
INSERT INTO app_dialogues (key, text_value, movie, description) VALUES
    ('dreamCast.overBudget', 'Budget daatipoyindi ra.', NULL, 'Dream Cast over 100 coins line'),
    ('dreamCast.done', 'Cast chusthene hit kala kanipisthondi.', NULL, 'Dream Cast complete line'),
    ('dreamCast.share', 'Feel my love.', 'Arya', 'Dream Cast share line'),
    ('draft.yourTurn', 'Nee turn. Tondaraga.', NULL, 'Fanbase Draft active turn line'),
    ('draft.taken', 'Vaadu kottesadu.', NULL, 'Fanbase Draft rival picked line'),
    ('draft.bothReady', 'Rendu bommalu ready. Janam cheppali.', NULL, 'Fanbase Draft voting ready line'),
    ('releaseClash.opening', 'Release roju vachesindi.', NULL, 'Release Clash opening line'),
    ('releaseClash.emptyHall', 'Parledu, OTT lo chuskuntaru.', NULL, 'Release Clash empty hall line')
ON CONFLICT (key) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM app_dialogues WHERE key IN (
    'dreamCast.overBudget', 'dreamCast.done', 'dreamCast.share',
    'draft.yourTurn', 'draft.taken', 'draft.bothReady',
    'releaseClash.opening', 'releaseClash.emptyHall'
);
DROP INDEX IF EXISTS idx_release_clashes_opponent_pending;
ALTER TABLE release_clashes DROP COLUMN IF EXISTS responded_at;
DROP INDEX IF EXISTS idx_draft_picks_unique_name;
ALTER TABLE draft_picks
    DROP COLUMN IF EXISTS tier_snapshot,
    DROP COLUMN IF EXISTS coin_cost_snapshot,
    DROP COLUMN IF EXISTS talent_name_snapshot;
ALTER TABLE draft_rooms
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS winner_side,
    DROP COLUMN IF EXISTS visibility,
    DROP COLUMN IF EXISTS invite_expires_at,
    DROP COLUMN IF EXISTS invite_code;
DELETE FROM draft_rooms WHERE player_b_id IS NULL;
ALTER TABLE draft_rooms ALTER COLUMN player_b_id SET NOT NULL;
DROP INDEX IF EXISTS idx_dream_cast_picks_unique_name;
ALTER TABLE dream_cast_picks DROP CONSTRAINT IF EXISTS dream_cast_picks_unique_talent;
ALTER TABLE dream_cast_picks DROP CONSTRAINT IF EXISTS dream_cast_picks_slot_key_check;
ALTER TABLE dream_cast_picks DROP CONSTRAINT IF EXISTS dream_cast_picks_pkey;
DELETE FROM dream_cast_picks WHERE slot_key = 'SUPPORTING_2';
ALTER TABLE dream_cast_picks ADD PRIMARY KEY (creation_id, role);
ALTER TABLE dream_cast_picks DROP COLUMN IF EXISTS slot_key;
ALTER TABLE dream_casts DROP CONSTRAINT IF EXISTS dream_casts_genre_tags_check;
ALTER TABLE dream_casts DROP COLUMN IF EXISTS genre_tags;
-- +goose StatementEnd