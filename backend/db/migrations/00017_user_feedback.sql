-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS user_feedback (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID REFERENCES users(id) ON DELETE SET NULL,
    category    TEXT NOT NULL CHECK (category IN ('bug', 'idea', 'question_fix', 'other')),
    message     TEXT NOT NULL CHECK (char_length(message) BETWEEN 1 AND 400),
    page_path   TEXT,
    status      TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'read', 'done', 'dismissed')),
    admin_note  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_user_feedback_status_created
    ON user_feedback (status, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_feedback;
-- +goose StatementEnd