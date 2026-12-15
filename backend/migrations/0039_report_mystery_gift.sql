-- An admin's Mystery Gift (ev:admin's mystery_gift) on its way into a Pib's PC: the toast names it.
-- Its tick is the gift's time (no claim paid it). genesis_gifts has no such column: its rows were none.
ALTER TABLE gifts ADD COLUMN mystery boolean NOT NULL DEFAULT false;
