-- Account origin ('google', 'dev', 'seed') so admins can distinguish bots (dev-seed) and dev
-- logins from real Google OAuth trainers.
ALTER TABLE pibs ADD COLUMN origin text NOT NULL DEFAULT 'google'
    CHECK (origin IN ('google', 'dev', 'seed'));
ALTER TABLE genesis_pibs ADD COLUMN origin text NOT NULL DEFAULT 'google'
    CHECK (origin IN ('google', 'dev', 'seed'));

UPDATE pibs SET origin = 'seed' WHERE email LIKE 'seed-%@seed.invalid';
UPDATE pibs SET origin = 'dev'
WHERE origin = 'google'
  AND picture = ''
  AND NOT EXISTS (SELECT 1 FROM access_requests ar WHERE ar.email = pibs.email AND ar.status = 'approved');

UPDATE genesis_pibs SET origin = 'seed' WHERE email LIKE 'seed-%@seed.invalid';
UPDATE genesis_pibs SET origin = 'dev'
WHERE origin = 'google'
  AND picture = ''
  AND NOT EXISTS (SELECT 1 FROM access_requests ar WHERE ar.email = genesis_pibs.email AND ar.status = 'approved');
