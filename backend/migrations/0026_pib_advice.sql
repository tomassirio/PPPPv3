-- Battle advice (roadmap 5): Rookies see move matchups in a battle unless they turn it off.
ALTER TABLE pibs ADD COLUMN IF NOT EXISTS advice boolean NOT NULL DEFAULT true;
