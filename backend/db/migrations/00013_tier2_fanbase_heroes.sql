-- +goose Up
-- +goose StatementBegin
INSERT INTO heroes (slug, name, monogram, epithet, display_order, accent_color)
VALUES
    ('venkatesh',         'VENKATESH',         'VENKY', 'VICTORY',        11, '#B3261E'),
    ('nagarjuna',         'NAGARJUNA',         'NAG',   'KING',           12, '#0E5E5C'),
    ('vijay-deverakonda', 'VIJAY DEVERAKONDA', 'VD',    'ROWDY',          13, '#B3261E'),
    ('ram-pothineni',     'RAM POTHINENI',     'RAPO',  'ENERGETIC STAR', 14, '#0E5E5C'),
    ('teja-sajja',        'TEJA SAJJA',        'TS',    '',               15, '#B3261E'),
    ('naga-chaitanya',    'NAGA CHAITANYA',    'NC',    'YUVA SAMRAT',    16, '#0E5E5C')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM heroes WHERE slug IN (
    'venkatesh', 'nagarjuna', 'vijay-deverakonda',
    'ram-pothineni', 'teja-sajja', 'naga-chaitanya'
);
-- +goose StatementEnd