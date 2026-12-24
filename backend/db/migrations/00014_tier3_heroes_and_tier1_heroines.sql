-- +goose Up
-- +goose StatementBegin
INSERT INTO heroes (slug, name, monogram, epithet, display_order, accent_color)
VALUES
    ('naveen-polishetty',     'NAVEEN POLISHETTY',     'NP',  '', 17, '#B3261E'),
    ('siddhu-jonnalagadda',   'SIDDHU JONNALAGADDA',   'SID', '', 18, '#0E5E5C'),
    ('adivi-sesh',            'ADIVI SESH',            'AS',  '', 19, '#B3261E'),
    ('nikhil-siddhartha',     'NIKHIL SIDDHARTHA',     'NK',  '', 20, '#0E5E5C'),
    ('sai-durgha-tej',        'SAI DURGHA TEJ',        'SDT', '', 21, '#B3261E'),
    ('kalyan-ram',            'KALYAN RAM',            'KR',  '', 22, '#0E5E5C'),
    ('nithiin',               'NITHIIN',               'NIT', '', 23, '#B3261E'),
    ('varun-tej',             'VARUN TEJ',             'VT',  '', 24, '#0E5E5C'),
    ('akhil-akkineni',        'AKHIL AKKINENI',        'AAK', '', 25, '#B3261E'),
    ('gopichand',             'GOPICHAND',             'GPI', '', 26, '#0E5E5C'),
    ('sharwanand',            'SHARWANAND',            'SHW', '', 27, '#B3261E'),
    ('vishwak-sen',           'VISHWAK SEN',           'VS',  '', 28, '#0E5E5C'),
    ('kiran-abbavaram',       'KIRAN ABBAVARAM',       'KA',  '', 29, '#B3261E'),
    ('sree-vishnu',           'SREE VISHNU',           'SV',  '', 30, '#0E5E5C'),
    ('bellamkonda-sreenivas', 'BELLAMKONDA SREENIVAS', 'BS',  '', 31, '#B3261E'),
    ('priyadarshi',           'PRIYADARSHI',           'PD',  '', 32, '#0E5E5C'),
    ('sundeep-kishan',        'SUNDEEP KISHAN',        'SK',  '', 33, '#B3261E'),
    ('anand-deverakonda',     'ANAND DEVERAKONDA',     'AD',  '', 34, '#0E5E5C'),
    ('naga-shaurya',          'NAGA SHAURYA',          'NS',  '', 35, '#B3261E'),
    ('suhas',                 'SUHAS',                 'SUH', '', 36, '#0E5E5C'),
    ('raj-tarun',             'RAJ TARUN',             'RTN', '', 37, '#B3261E'),
    ('santosh-sobhan',        'SANTOSH SOBHAN',        'SSB', '', 38, '#0E5E5C'),
    ('rashmika-mandanna',     'RASHMIKA MANDANNA',     'RSM', '', 39, '#B3261E'),
    ('sai-pallavi',           'SAI PALLAVI',           'SP',  '', 40, '#0E5E5C'),
    ('anushka-shetty',        'ANUSHKA SHETTY',        'ANS', '', 41, '#B3261E'),
    ('samantha',              'SAMANTHA',              'SAM', '', 42, '#0E5E5C')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM heroes WHERE slug IN (
    'naveen-polishetty', 'siddhu-jonnalagadda', 'adivi-sesh', 'nikhil-siddhartha',
    'sai-durgha-tej', 'kalyan-ram', 'nithiin', 'varun-tej',
    'akhil-akkineni', 'gopichand', 'sharwanand', 'vishwak-sen',
    'kiran-abbavaram', 'sree-vishnu', 'bellamkonda-sreenivas', 'priyadarshi',
    'sundeep-kishan', 'anand-deverakonda', 'naga-shaurya', 'suhas',
    'raj-tarun', 'santosh-sobhan',
    'rashmika-mandanna', 'sai-pallavi', 'anushka-shetty', 'samantha'
);
-- +goose StatementEnd