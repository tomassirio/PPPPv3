-- Season prizes (4d). A gift is an item or a Pokémon: species (National Dex) at level into the PC
-- boxes; a Pokémon's item is 0 and its qty 1.
ALTER TABLE gifts
    ADD COLUMN kind text NOT NULL DEFAULT 'item' CHECK (kind IN ('item', 'pokemon')),
    ADD COLUMN species int,
    ADD COLUMN level int,
    ADD CONSTRAINT gifts_pokemon CHECK ((kind = 'pokemon') = (species IS NOT NULL AND level IS NOT NULL));

-- A Grand Champion's pack, picked once per cycle: the row is the pick. season_n is the cycle's last
-- season (turf's seasons.n; no foreign key across modules).
CREATE TABLE pack_picks (
    pib_id    bigint NOT NULL REFERENCES pibs (id),
    season_n  int NOT NULL,
    pack      text NOT NULL,
    picked_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (pib_id, season_n)
);
