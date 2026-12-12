-- Points by mode: points is base × the mode's rate (at least 1); caps count base, so a rate never
-- changes how many awards a cap allows. Rows before modes paid ×1.
ALTER TABLE trainer_points ADD COLUMN IF NOT EXISTS base int;
UPDATE trainer_points SET base = points WHERE base IS NULL;
ALTER TABLE trainer_points ALTER COLUMN base SET NOT NULL;
