-- Veterans (docs/superpowers/specs/2026-12-14-veterans-design.md): what PPPPv1 and v2 left behind,
-- read once from their saves (pppp3 import-veterans-v1, import-veterans-v2). These two tables are
-- imports, like the v2 Trainer Scores: reset-world keeps them.
-- A collection: v1's one Red (email '': everyone's) or a v2 veteran's Gold, Silver or Crystal.
CREATE TABLE vet_collections (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    source      text NOT NULL CHECK (source IN ('v1', 'v2')),
    email       text NOT NULL, -- the v2 veteran's, lower case; '' for v1
    game        text NOT NULL, -- red, gold, silver, crystal
    trainer     text NOT NULL,
    seen        bytea NOT NULL, -- the old Pokédex: bit n-1 = National Dex n
    caught      bytea NOT NULL,
    imported_at timestamptz NOT NULL,
    UNIQUE (source, email)
);

-- Its Pokémon where the old save kept them (box 0: the party), as Gen 3 will hold them (gen3.Foreign).
-- An egg is listed and never comes over.
CREATE TABLE vet_mons (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    collection bigint NOT NULL REFERENCES vet_collections (id),
    box        int NOT NULL,
    slot       int NOT NULL,
    egg        boolean NOT NULL,
    mon        jsonb NOT NULL,
    UNIQUE (collection, box, slot)
);

-- A run's milestones, recorded once at or after its Hall of Fame (the Nuzlocke rules end there).
CREATE TABLE vet_milestones (
    run_id bigint NOT NULL REFERENCES runs (id),
    kind   text NOT NULL CHECK (kind IN ('hall_of_fame', 'tower21', 'hoenn_dex')),
    at     timestamptz NOT NULL,
    PRIMARY KEY (run_id, kind)
);

-- Withdrawals into a run's PC: delivered_at once the worker wrote it, full_at while the boxes had no
-- room at the last try.
CREATE TABLE vet_withdrawals (
    run_id       bigint NOT NULL REFERENCES runs (id),
    mon          bigint NOT NULL REFERENCES vet_mons (id),
    asked_at     timestamptz NOT NULL,
    full_at      timestamptz,
    delivered_at timestamptz,
    PRIMARY KEY (run_id, mon)
);
CREATE INDEX vet_withdrawals_pending ON vet_withdrawals (run_id) WHERE delivered_at IS NULL;

-- A collection's Pokédex written into a run's game, once.
CREATE TABLE vet_dex_imports (
    run_id     bigint NOT NULL REFERENCES runs (id),
    collection bigint NOT NULL REFERENCES vet_collections (id),
    at         timestamptz NOT NULL,
    PRIMARY KEY (run_id, collection)
);
