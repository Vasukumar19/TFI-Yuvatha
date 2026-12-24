-- +goose Up
-- +goose StatementBegin
UPDATE heroes SET epithet = v.epithet
FROM (VALUES
    ('akhil-akkineni',    'AYYAGARU'),
    ('nikhil-siddhartha', 'UNIQUE STAR'),
    ('kiran-abbavaram',   'MOVA'),
    ('sree-vishnu',       'KING OF CONTENT'),
    ('sai-pallavi',       'LADY POWER STAR'),
    ('samantha',          'QUEEN')
) AS v(slug, epithet)
WHERE heroes.slug = v.slug
  AND heroes.epithet = '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE heroes SET epithet = ''
WHERE slug IN (
    'akhil-akkineni', 'nikhil-siddhartha', 'kiran-abbavaram',
    'sree-vishnu', 'sai-pallavi', 'samantha'
);
-- +goose StatementEnd