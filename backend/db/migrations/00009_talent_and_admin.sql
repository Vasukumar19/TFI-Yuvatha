-- +goose Up
-- +goose StatementBegin
ALTER TABLE dream_cast_talent DROP CONSTRAINT IF EXISTS dream_cast_talent_role_check;
ALTER TABLE dream_cast_talent
    ADD CONSTRAINT dream_cast_talent_role_check
    CHECK (role IN ('HERO', 'HEROINE', 'VILLAIN', 'DIRECTOR', 'MUSIC', 'COMEDIAN', 'SUPPORTING'));

ALTER TABLE dream_cast_talent
    ADD COLUMN IF NOT EXISTS tier SMALLINT NOT NULL DEFAULT 2 CHECK (tier IN (1, 2, 3)),
    ADD COLUMN IF NOT EXISTS edited_by_admin BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE INDEX IF NOT EXISTS idx_talent_role_tier_active ON dream_cast_talent (role, tier, coin_cost) WHERE active = TRUE;

ALTER TABLE dream_cast_picks DROP CONSTRAINT IF EXISTS dream_cast_picks_role_check;
ALTER TABLE dream_cast_picks
    ADD CONSTRAINT dream_cast_picks_role_check
    CHECK (role IN ('HERO', 'HEROINE', 'VILLAIN', 'DIRECTOR', 'MUSIC', 'COMEDIAN', 'SUPPORTING'));

ALTER TABLE dream_cast_picks
    ADD COLUMN IF NOT EXISTS talent_name_snapshot TEXT,
    ADD COLUMN IF NOT EXISTS tier_snapshot SMALLINT;

ALTER TABLE heroes DROP CONSTRAINT IF EXISTS heroes_display_order_check;
ALTER TABLE heroes
    ADD CONSTRAINT heroes_display_order_check CHECK (display_order >= 1);

ALTER TABLE heroes
    ADD COLUMN IF NOT EXISTS accent_color TEXT NOT NULL DEFAULT '#B3261E';

UPDATE heroes SET accent_color = CASE WHEN display_order % 2 = 1 THEN '#B3261E' ELSE '#0E5E5C' END
WHERE accent_color = '#B3261E' AND display_order % 2 = 0;

ALTER TABLE one_tap_comments
    ADD COLUMN IF NOT EXISTS hidden BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE score_ledger
    ADD COLUMN IF NOT EXISTS reason TEXT;

CREATE TABLE IF NOT EXISTS admin_audit_log (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id     UUID NOT NULL REFERENCES users(id),
    admin_handle TEXT NOT NULL,
    action       TEXT NOT NULL,
    entity_type  TEXT NOT NULL,
    entity_id    TEXT NOT NULL,
    old_value    JSONB,
    new_value    JSONB,
    reason       TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_created_at ON admin_audit_log (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_entity ON admin_audit_log (entity_type, entity_id);

CREATE TABLE IF NOT EXISTS app_dialogues (
    key         TEXT PRIMARY KEY,
    text_value  TEXT NOT NULL,
    movie       TEXT,
    description TEXT NOT NULL DEFAULT '',
    updated_by  UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO app_dialogues (key, text_value, movie, description) VALUES
    ('homeTagline', 'Mee hero kosam entha dooram veltav?', NULL, 'Home hero tagline'),
    ('entryStreak', 'Roju vasthunnav ga, super.', NULL, 'Daily ticket active streak line'),
    ('entryReturn', 'Boss is back!', 'Khaidi No. 150', 'Daily ticket returning line'),
    ('heroSelectPrompt', 'Nee hero evaro cheppu.', NULL, 'Hero Select prompt'),
    ('oathTemplate', '[username] ane nenu...', 'Bharat Ane Nenu', 'Default hero oath template'),
    ('oathBalakrishna', 'Jai Balayya!', NULL, 'Balakrishna oath line'),
    ('matchmaking.searching', 'Nee range rival kosam chustunnam.', NULL, 'Queue searching line'),
    ('matchmaking.wait', 'Konchem aagu, vasthunnadu.', NULL, 'Queue wait line'),
    ('matchmaking.found', 'Dorikadu.', NULL, 'Match found line'),
    ('faceOffIntro', 'Thaggede Le.', 'Pushpa', 'Face-off card dialogue'),
    ('quiz.rivalAnswered', 'Vaadu already pettesadu.', NULL, 'Rival answered first banter'),
    ('quiz.streak3', 'Nenu trend follow avvanu, set chesta.', 'Gabbar Singh', '3-streak banter'),
    ('quiz.sameChoice', 'Anthega, anthega!', 'F2', 'Same choice banter'),
    ('quiz.timeout', 'Time aipoyindi ra.', NULL, 'Timeout banter'),
    ('quiz.interval', 'Inka second half undi.', NULL, 'Interval banner line'),
    ('quiz.climax', 'Okkokkarini kaadu Sher Khan...', 'Magadheera', 'Climax intro line'),
    ('result.win', 'Dimma thirigi mind block!', 'Pokiri', 'Result win line'),
    ('result.narrowWin', 'Gundelu aagipoyayi kada.', NULL, 'Result narrow win line'),
    ('result.perfect', 'Never before, ever after!', 'Sarileru Neekevvaru', 'Result perfect score line'),
    ('result.loss', 'Ee roju vaadidi. Repu needi.', NULL, 'Result loss line'),
    ('result.narrowLoss', 'Okka question lo poyindi.', NULL, 'Result narrow loss line'),
    ('result.rematchCta', 'Malli chuskundama?', NULL, 'Rematch button label'),
    ('result.breakingTemplate', 'BREAKING: [username] ki cinema pichi confirm', NULL, 'Breaking news banner template'),
    ('result.breakingTicker', 'Rival inka shock lone unnadu', NULL, 'Breaking news ticker'),
    ('result.reportRemark', 'Chaduvu lo ela unna, cinema lo topper.', NULL, 'Cinema report card remark'),
    ('result.storyChallenge', 'Nenu gelicha. Nee hero sangathi enti?', NULL, 'Share card caption'),
    ('rankingsOffline', 'Signal interval teesukundi.', NULL, 'Offline / error line'),
    ('rankOneChant', 'Jai Mahishmati!', 'Baahubali', 'Rank 1 chant line'),
    ('profileEmptyHistory', 'Inka bomma padaledu.', NULL, 'Empty battle history line'),
    ('studioTagline', 'Ikkada nuvve director.', NULL, 'Studio Home tagline'),
    ('dialogueFactory.empty', 'Pen pattu, punch raayi.', NULL, 'Dialogue Factory empty state'),
    ('dialogueFactory.submitted', 'Punch padindi.', NULL, 'Dialogue Factory submitted line'),
    ('multiverse.agreed', 'Janam oppesukunnaru.', NULL, 'Multiverse majority agreed'),
    ('multiverse.rejected', 'Okkaru kuda oppukoledu.', NULL, 'Multiverse not agreed'),
    ('flopDoctor.prompt', 'Second half ki treatment kavali.', NULL, 'Flop Doctor header line'),
    ('flopDoctor.submitted', 'Ippudu hundred days pakka.', NULL, 'Flop Doctor submitted line'),
    ('fanCourt.opening', 'Order! Order! Front bench silent.', NULL, 'Fan Court opening line'),
    ('fanCourt.verdict', 'Case close. Nuvve gelichav.', NULL, 'Fan Court verdict line')
ON CONFLICT (key) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app_dialogues;
DROP TABLE IF EXISTS admin_audit_log;
ALTER TABLE score_ledger DROP COLUMN IF EXISTS reason;
ALTER TABLE one_tap_comments DROP COLUMN IF EXISTS hidden;
ALTER TABLE heroes DROP COLUMN IF EXISTS accent_color;
ALTER TABLE heroes DROP CONSTRAINT IF EXISTS heroes_display_order_check;
ALTER TABLE heroes ADD CONSTRAINT heroes_display_order_check CHECK (display_order BETWEEN 1 AND 10);
ALTER TABLE dream_cast_picks DROP COLUMN IF EXISTS tier_snapshot, DROP COLUMN IF EXISTS talent_name_snapshot;
ALTER TABLE dream_cast_picks DROP CONSTRAINT IF EXISTS dream_cast_picks_role_check;
ALTER TABLE dream_cast_picks ADD CONSTRAINT dream_cast_picks_role_check CHECK (role IN ('HERO', 'HEROINE', 'VILLAIN', 'DIRECTOR', 'MUSIC'));
DROP INDEX IF EXISTS idx_talent_role_tier_active;
ALTER TABLE dream_cast_talent DROP COLUMN IF EXISTS updated_at, DROP COLUMN IF EXISTS edited_by_admin, DROP COLUMN IF EXISTS tier;
ALTER TABLE dream_cast_talent DROP CONSTRAINT IF EXISTS dream_cast_talent_role_check;
ALTER TABLE dream_cast_talent ADD CONSTRAINT dream_cast_talent_role_check CHECK (role IN ('HERO', 'HEROINE', 'VILLAIN', 'DIRECTOR', 'MUSIC'));
-- +goose StatementEnd