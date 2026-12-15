-- Trainer tiers (docs/superpowers/specs/2026-12-15-trainer-tiers-design.md): the grade each run's
-- tier-up moment was last shown for, from ev:player's tier_seen. genesis_tiers is every run's grade
-- when this shipped, counted as seen (nobody replays the tiers they had): the runs reader starts each
-- run's tier_seen from it, live and on a replay.
ALTER TABLE runs ADD COLUMN tier_seen text NOT NULL DEFAULT '';
-- The copy keeps the table's shape; the reader takes tier_seen from genesis_tiers, not from it.
ALTER TABLE genesis_runs ADD COLUMN tier_seen text NOT NULL DEFAULT '';
CREATE TABLE genesis_tiers (run_id bigint PRIMARY KEY, grade text NOT NULL);
INSERT INTO genesis_tiers SELECT run_id, grade FROM scores;
UPDATE runs r SET tier_seen = g.grade FROM genesis_tiers g WHERE r.id = g.run_id;
