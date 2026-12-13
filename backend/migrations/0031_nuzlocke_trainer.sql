-- The trainer a Never Taxi run's Nuzlocke belongs to (gen3.Snapshot.OTID: the trainer id and the
-- secret id). A report with another one is a new game in the cartridge: the run's Nuzlocke starts over.
CREATE TABLE IF NOT EXISTS nuzlocke_trainer (
    run_id bigint PRIMARY KEY REFERENCES runs (id),
    otid   bigint NOT NULL
);

-- Runs from before: a caught encounter carries the player's id.
INSERT INTO nuzlocke_trainer (run_id, otid)
SELECT DISTINCT ON (run_id) run_id, caught_otid FROM nuzlocke_areas WHERE caught_otid IS NOT NULL ORDER BY run_id, at
ON CONFLICT DO NOTHING;
