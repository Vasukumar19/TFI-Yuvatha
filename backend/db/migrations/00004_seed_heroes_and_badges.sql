-- +goose Up
-- +goose StatementBegin
INSERT INTO heroes (slug, name, monogram, epithet, display_order, oath_line, oath_movie, chant_line, chant_movie)
VALUES
    ('prabhas',       'PRABHAS',       'PRB',   'REBEL STAR',      1,  NULL,           NULL,              'Jai Mahishmati!', 'Baahubali'),
    ('jr-ntr',        'JR. NTR',       'NTR',   'MAN OF MASSES',   2,  NULL,           NULL,              NULL,              NULL),
    ('allu-arjun',    'ALLU ARJUN',    'AA',    'ICON STAR',       3,  NULL,           NULL,              NULL,              NULL),
    ('ram-charan',    'RAM CHARAN',    'RC',    'MEGA POWER STAR', 4,  NULL,           NULL,              NULL,              NULL),
    ('mahesh-babu',   'MAHESH BABU',   'MB',    'SUPER STAR',      5,  NULL,           NULL,              NULL,              NULL),
    ('pawan-kalyan',  'PAWAN KALYAN',  'PK',    'POWER STAR',      6,  NULL,           NULL,              NULL,              NULL),
    ('chiranjeevi',   'CHIRANJEEVI',   'CHIRU', 'MEGA STAR',       7,  NULL,           NULL,              NULL,              NULL),
    ('balakrishna',   'BALAKRISHNA',   'NBK',   'NATASIMHAM',      8,  'Jai Balayya!', NULL,              NULL,              NULL),
    ('nani',          'NANI',          'NANI',  'NATURAL STAR',    9,  NULL,           NULL,              NULL,              NULL),
    ('ravi-teja',     'RAVI TEJA',     'RT',    'MASS MAHARAJA',   10, NULL,           NULL,              NULL,              NULL)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO badges (code, label, icon)
VALUES
    ('interval_bang',         'Interval Bang',        'bolt'),
    ('dialogue_king',         'Dialogue King',        'record_voice_over'),
    ('first_day_first_show',  'First Day First Show', 'confirmation_number')
ON CONFLICT (code) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM badges WHERE code IN ('interval_bang', 'dialogue_king', 'first_day_first_show');
DELETE FROM heroes WHERE slug IN (
    'prabhas', 'jr-ntr', 'allu-arjun', 'ram-charan', 'mahesh-babu',
    'pawan-kalyan', 'chiranjeevi', 'balakrishna', 'nani', 'ravi-teja'
);
-- +goose StatementEnd