-- The first day tour (docs/superpowers/specs/2026-12-14-onboarding-8c-design.md): when the Pib saw
-- or skipped it, from ev:player's toured. Nobody before the event: the genesis copy is all NULL.
ALTER TABLE pibs ADD COLUMN toured_at timestamptz;
ALTER TABLE genesis_pibs ADD COLUMN toured_at timestamptz;
