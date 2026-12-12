-- Name tones: each active run gets the lowest tone number free on its side, so no two players on a
-- side share a shade of their colour. The tone stays with the run for the whole playthrough.
ALTER TABLE runs ADD COLUMN IF NOT EXISTS tone smallint;
UPDATE runs r SET tone = n.tone FROM (
	SELECT id, (row_number() OVER (PARTITION BY side ORDER BY started_at, id) - 1)::smallint AS tone
	FROM runs WHERE active
) n WHERE r.id = n.id AND r.tone IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS runs_side_tone ON runs (side, tone) WHERE active;
