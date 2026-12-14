-- Veterans, revised (docs/superpowers/specs/2026-12-14-veterans-design.md): v1's rewards are for v1's
-- players only, the page shows the old trainer card, and each lock shows the run's progress.
-- v1's players, lower-case emails (pppp3 import-veterans-v1 players): an import, reset-world keeps it.
CREATE TABLE vet_v1_players (
    email text PRIMARY KEY
);

-- The old trainer card: badges (bit n-1 = badge n; Gold/Silver/Crystal: Johto's 8, then Kanto's) and
-- play time. NULL: imported before these were read (import again to fill them).
ALTER TABLE vet_collections ADD COLUMN badges int, ADD COLUMN minutes int;

-- Each run's progress toward the milestones, from its latest report: what the locks show.
CREATE TABLE vet_progress (
    run_id       bigint PRIMARY KEY REFERENCES runs (id),
    badges       int NOT NULL,
    hall_of_fame boolean NOT NULL,
    tower        int NOT NULL, -- best Battle Tower streak, either level
    hoenn        int NOT NULL  -- Hoenn Pokédex caught, of the diploma's 200
);
