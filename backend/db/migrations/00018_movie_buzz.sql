-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS movie_buzz (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title                TEXT NOT NULL CHECK (char_length(title) BETWEEN 2 AND 60),
    title_norm           TEXT NOT NULL UNIQUE,
    release_label        TEXT NOT NULL CHECK (char_length(release_label) BETWEEN 1 AND 30),
    lead_tag             TEXT,
    pitch                TEXT,
    submitted_by         UUID REFERENCES users(id) ON DELETE SET NULL,
    status               TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'hidden', 'rejected')),
    interested_count     INTEGER NOT NULL DEFAULT 0 CHECK (interested_count >= 0),
    not_interested_count INTEGER NOT NULL DEFAULT 0 CHECK (not_interested_count >= 0),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    approved_at          TIMESTAMPTZ,
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_movie_buzz_approved_rank
    ON movie_buzz ((interested_count - not_interested_count) DESC, interested_count DESC, created_at DESC)
    WHERE status = 'approved';

CREATE TABLE IF NOT EXISTS movie_buzz_votes (
    movie_id   UUID NOT NULL REFERENCES movie_buzz(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vote       TEXT NOT NULL CHECK (vote IN ('interested', 'not_interested')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (movie_id, user_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS movie_buzz_votes;
DROP TABLE IF EXISTS movie_buzz;
-- +goose StatementEnd