-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS question_categories (
    code          TEXT PRIMARY KEY CHECK (code ~ '^[A-Z][A-Z0-9_]{1,40}$'),
    label         TEXT NOT NULL,
    display_order INT NOT NULL DEFAULT 100,
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO question_categories (code, label, display_order) VALUES
    ('SONGS',      'Songs',      1),
    ('DIALOGUES',  'Dialogues',  2),
    ('DIRECTORS',  'Directors',  3),
    ('BOX_OFFICE', 'Box Office', 4)
ON CONFLICT (code) DO NOTHING;

-- Drop hardcoded 4-category CHECK constraint on questions if present, then add FK to question_categories.
DO $$
DECLARE
    cname TEXT;
BEGIN
    SELECT c.conname INTO cname
    FROM pg_constraint c
    JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = ANY(c.conkey)
    WHERE c.conrelid = 'questions'::regclass
      AND c.contype = 'c'
      AND a.attname = 'category';
    IF cname IS NOT NULL THEN
        EXECUTE format('ALTER TABLE questions DROP CONSTRAINT %I', cname);
    END IF;
END $$;

INSERT INTO question_categories (code, label)
SELECT DISTINCT UPPER(TRIM(category)), INITCAP(REPLACE(LOWER(TRIM(category)), '_', ' '))
FROM questions
WHERE TRIM(category) <> ''
ON CONFLICT (code) DO NOTHING;

ALTER TABLE questions
    ADD CONSTRAINT questions_category_fkey
    FOREIGN KEY (category) REFERENCES question_categories(code) ON UPDATE CASCADE;

-- Widen status CHECK constraint to allow unapproved review queue rows.
DO $$
DECLARE
    cname TEXT;
BEGIN
    SELECT c.conname INTO cname
    FROM pg_constraint c
    JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = ANY(c.conkey)
    WHERE c.conrelid = 'questions'::regclass
      AND c.contype = 'c'
      AND a.attname = 'status';
    IF cname IS NOT NULL THEN
        EXECUTE format('ALTER TABLE questions DROP CONSTRAINT %I', cname);
    END IF;
END $$;

ALTER TABLE questions
    ADD CONSTRAINT questions_status_check
    CHECK (status IN ('unapproved', 'active', 'disabled'));

-- Add original difficulty label and provenance columns (all nullable for backward compatibility).
ALTER TABLE questions
    ADD COLUMN IF NOT EXISTS external_id         TEXT UNIQUE,
    ADD COLUMN IF NOT EXISTS subcategory         TEXT,
    ADD COLUMN IF NOT EXISTS quiz_format         TEXT,
    ADD COLUMN IF NOT EXISTS difficulty_label    TEXT CHECK (difficulty_label IS NULL OR difficulty_label IN ('EASY', 'MEDIUM', 'HARD', 'EXTREME')),
    ADD COLUMN IF NOT EXISTS explanation         TEXT,
    ADD COLUMN IF NOT EXISTS source_type         TEXT,
    ADD COLUMN IF NOT EXISTS verification_status TEXT,
    ADD COLUMN IF NOT EXISTS copyright_note      TEXT;

CREATE INDEX IF NOT EXISTS idx_questions_status_diff_label
    ON questions (status, difficulty_label);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_questions_status_diff_label;

ALTER TABLE questions
    DROP COLUMN IF EXISTS copyright_note,
    DROP COLUMN IF EXISTS verification_status,
    DROP COLUMN IF EXISTS source_type,
    DROP COLUMN IF EXISTS explanation,
    DROP COLUMN IF EXISTS difficulty_label,
    DROP COLUMN IF EXISTS quiz_format,
    DROP COLUMN IF EXISTS subcategory,
    DROP COLUMN IF EXISTS external_id;

ALTER TABLE questions DROP CONSTRAINT IF EXISTS questions_status_check;
DELETE FROM questions WHERE status = 'unapproved';
ALTER TABLE questions ADD CONSTRAINT questions_status_check CHECK (status IN ('active', 'disabled'));

ALTER TABLE questions DROP CONSTRAINT IF EXISTS questions_category_fkey;
ALTER TABLE questions ADD CONSTRAINT questions_category_check
    CHECK (category IN ('SONGS', 'DIALOGUES', 'DIRECTORS', 'BOX_OFFICE'));

DROP TABLE IF EXISTS question_categories;
-- +goose StatementEnd