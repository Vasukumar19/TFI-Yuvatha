-- +goose Up
-- +goose StatementBegin
UPDATE heroes SET epithet = v.epithet
FROM (VALUES
    ('teja-sajja',          'SUPERHERO'),
    ('siddhu-jonnalagadda', 'STAR BOY'),
    ('sai-durgha-tej',      'SUPREME HERO'),
    ('nithiin',             'YOUTH STAR'),
    ('varun-tej',           'MEGA PRINCE'),
    ('gopichand',           'MACHO STAR'),
    ('sharwanand',          'CHARMING STAR'),
    ('vishwak-sen',         'MASS KA DAS'),
    ('sundeep-kishan',      'PEOPLE''S STAR'),
    ('raj-tarun',           'JOVIAL STAR'),
    ('rashmika-mandanna',   'NATIONAL CRUSH'),
    ('anushka-shetty',      'LADY SUPERSTAR')
) AS v(slug, epithet)
WHERE heroes.slug = v.slug
  AND heroes.epithet = '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE heroes SET epithet = ''
WHERE slug IN (
    'teja-sajja', 'siddhu-jonnalagadda', 'sai-durgha-tej', 'nithiin',
    'varun-tej', 'gopichand', 'sharwanand', 'vishwak-sen',
    'sundeep-kishan', 'raj-tarun', 'rashmika-mandanna', 'anushka-shetty'
);
-- +goose StatementEnd