-- Rookie mode (roadmap 5): NULL until the Pib picks on /mode.
ALTER TABLE pibs ADD COLUMN IF NOT EXISTS mode text CHECK (mode IN ('rookie', 'experienced', 'nuzlocke'));
