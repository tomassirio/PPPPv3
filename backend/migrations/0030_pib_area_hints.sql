-- The Nuzlocke page's setting: a Never Taxi Pib may hide the area line ("First encounter
-- available", "Used: Wurmple") beside the screen on /play. The nickname box always shows.
ALTER TABLE pibs ADD COLUMN IF NOT EXISTS area_hints boolean NOT NULL DEFAULT true;
