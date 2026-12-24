-- An admin's Start over (ev:game's progress_reset) ends a run too.
ALTER TABLE runs DROP CONSTRAINT runs_end_reason_check;
ALTER TABLE runs ADD CONSTRAINT runs_end_reason_check CHECK (end_reason IN ('nuzlocke', 'reset'));
