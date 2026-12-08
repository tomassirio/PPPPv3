-- One run per Pib (Trainer Score, 4a): no more switching. A Pib with several runs keeps the one with
-- the most progress: badges, then Pokédex caught, then play time, then the active one, then the
-- newest. The others become inactive rows, the archive: their game_events, progress and
-- turf_points keep pointing at them (history; turf points stay with the side that earned them).
-- turf_pibs follows the kept run (badges and top level: the next report). runs_one_active keeps
-- one active run per Pib and runs.Start makes no second run. The brain moves the archived runs'
-- saves and states to <data>/archive/ (app/archive.go). Re-runnable: runs_test.go runs it again.
ALTER TABLE runs DROP CONSTRAINT IF EXISTS runs_pib_game_key;

CREATE TEMP TABLE kept ON COMMIT DROP AS
    SELECT DISTINCT ON (r.pib_id) r.id, r.pib_id, r.side, r.game
    FROM runs r LEFT JOIN progress p ON p.run_id = r.id
    ORDER BY r.pib_id, coalesce(p.badges, 0) DESC, coalesce(p.dex_owned, 0) DESC,
        coalesce(p.play_seconds, 0) DESC, r.active DESC, r.started_at DESC, r.id DESC;

-- Two statements: runs_one_active is checked row by row.
UPDATE runs SET active = false WHERE active AND id NOT IN (SELECT id FROM kept);
UPDATE runs SET active = true WHERE NOT active AND id IN (SELECT id FROM kept);
UPDATE turf_pibs t SET run_id = k.id, side = k.side, game = k.game, updated_at = now()
    FROM kept k WHERE t.pib_id = k.pib_id AND t.run_id <> k.id;
