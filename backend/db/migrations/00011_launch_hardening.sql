-- +goose Up
-- +goose StatementBegin
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_status_check;
ALTER TABLE users
    ADD CONSTRAINT users_status_check CHECK (status IN ('active', 'suspended', 'deleted'));

CREATE INDEX IF NOT EXISTS idx_studio_creations_expired
    ON studio_creations (closes_at ASC)
    WHERE status = 'published' AND closes_at IS NOT NULL;

INSERT INTO app_dialogues (key, text_value, movie, description) VALUES
    ('quiz.correct.0', 'Atluntadi manathoni!', 'DJ Tillu', 'Quiz correct banter 1'),
    ('quiz.correct.1', 'Correct ga kottav.', NULL, 'Quiz correct banter 2'),
    ('quiz.correct.2', 'Idi nee subject eh.', NULL, 'Quiz correct banter 3'),
    ('quiz.wrong.0', 'Ayyo, miss ayyindi.', NULL, 'Quiz wrong banter 1'),
    ('quiz.wrong.1', 'Konchem lo poyindi.', NULL, 'Quiz wrong banter 2'),
    ('quiz.wrong.2', 'Guess baagundi, answer kaadu.', NULL, 'Quiz wrong banter 3')
ON CONFLICT (key) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM app_dialogues WHERE key IN (
    'quiz.correct.0', 'quiz.correct.1', 'quiz.correct.2',
    'quiz.wrong.0', 'quiz.wrong.1', 'quiz.wrong.2'
);
DROP INDEX IF EXISTS idx_studio_creations_expired;
UPDATE users SET status = 'suspended' WHERE status = 'deleted';
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_status_check;
ALTER TABLE users
    ADD CONSTRAINT users_status_check CHECK (status IN ('active', 'suspended'));
-- +goose StatementEnd