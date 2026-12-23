-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS friend_invites (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                CHAR(8) NOT NULL UNIQUE,
    host_user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status              TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'cancelled', 'expired')),
    accepted_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_friend_invites_code ON friend_invites (code) WHERE status = 'pending';

ALTER TABLE fan_court_cases
    ADD COLUMN IF NOT EXISTS side_b_invite_code CHAR(8) UNIQUE,
    ADD COLUMN IF NOT EXISTS side_b_invite_expires_at TIMESTAMPTZ;

ALTER TABLE studio_creations
    ADD COLUMN IF NOT EXISTS winner_settled_at TIMESTAMPTZ;

ALTER TABLE score_ledger
    ADD COLUMN IF NOT EXISTS creation_id UUID REFERENCES studio_creations(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_ledger_studio_user_day
    ON score_ledger (user_id, ist_day) WHERE source_type = 'studio_award';

CREATE INDEX IF NOT EXISTS idx_ledger_studio_creation
    ON score_ledger (creation_id) WHERE source_type = 'studio_award' AND creation_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_one_tap_comments_creation
    ON one_tap_comments (creation_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_studio_visibility_status
    ON studio_creations (status, visibility, created_at DESC);

INSERT INTO blocklist_terms (term, category, match_mode, active) VALUES
    ('abuse', 'abuse', 'word', TRUE),
    ('abusive', 'abuse', 'word', TRUE),
    ('fuck', 'abuse', 'word', TRUE),
    ('fucking', 'abuse', 'word', TRUE),
    ('shit', 'abuse', 'word', TRUE),
    ('bitch', 'abuse', 'word', TRUE),
    ('bastard', 'abuse', 'word', TRUE),
    ('asshole', 'abuse', 'word', TRUE),
    ('slur', 'abuse', 'word', TRUE),
    ('lanja', 'abuse', 'word', TRUE),
    ('puka', 'abuse', 'word', TRUE),
    ('modda', 'abuse', 'word', TRUE),
    ('dengu', 'abuse', 'word', TRUE),
    ('erripuka', 'abuse', 'word', TRUE),
    ('caste', 'caste', 'word', TRUE),
    ('casteism', 'caste', 'word', TRUE),
    ('casteist', 'caste', 'word', TRUE),
    ('castewar', 'caste', 'substring', TRUE),
    ('family', 'family', 'word', TRUE),
    ('wife', 'family', 'word', TRUE),
    ('husband', 'family', 'word', TRUE),
    ('divorce', 'family', 'word', TRUE),
    ('familydrama', 'family', 'substring', TRUE),
    ('affair', 'personal', 'word', TRUE),
    ('personal', 'personal', 'word', TRUE),
    ('personallife', 'personal', 'substring', TRUE),
    ('region', 'region', 'word', TRUE),
    ('regional', 'region', 'word', TRUE),
    ('regionwar', 'region', 'substring', TRUE)
ON CONFLICT (term) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_studio_visibility_status;
DROP INDEX IF EXISTS idx_one_tap_comments_creation;
DROP INDEX IF EXISTS idx_ledger_studio_creation;
DROP INDEX IF EXISTS idx_ledger_studio_user_day;

ALTER TABLE score_ledger DROP COLUMN IF EXISTS creation_id;
ALTER TABLE studio_creations DROP COLUMN IF EXISTS winner_settled_at;
ALTER TABLE fan_court_cases
    DROP COLUMN IF EXISTS side_b_invite_expires_at,
    DROP COLUMN IF EXISTS side_b_invite_code;

DROP TABLE IF EXISTS friend_invites;
-- +goose StatementEnd