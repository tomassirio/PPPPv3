-- Trainer Score (4a). One row per run (only active runs get one): every part at its best ever, the
-- total and the title it gives, the title's requirements once met, when the total last rose (the
-- ranking's tie-break), and what the scoreboard shows from the latest report.
CREATE TABLE scores (
    run_id       bigint PRIMARY KEY REFERENCES runs (id),
    pib_id       bigint NOT NULL REFERENCES pibs (id),
    team_side    text NOT NULL, -- the run's side: magma or aqua
    story        int NOT NULL,
    pokedex      int NOT NULL,
    team         int NOT NULL,
    key_items    int NOT NULL,
    side_quests  int NOT NULL, -- the Side part
    rarities     int NOT NULL,
    total        int NOT NULL,
    title        text NOT NULL,
    grade        text NOT NULL,
    hall_of_fame boolean NOT NULL,
    full_dex     boolean NOT NULL,
    reached_at   timestamptz NOT NULL,
    game         text NOT NULL,
    badges       int NOT NULL, -- bit n-1 = badge n
    dex_owned    int NOT NULL,
    play_seconds int NOT NULL,
    party        jsonb NOT NULL, -- [{dex, level}]
    map_group    int NOT NULL,
    map_num      int NOT NULL,
    updated_at   timestamptz NOT NULL
);
CREATE INDEX scores_pib ON scores (pib_id);

-- Points: one row per award, each paid once per Pib (pib_id, source, ref); a server first once on
-- the whole server. Later items (4b-4e, achievements, link) add their own sources.
CREATE TABLE trainer_points (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id bigint NOT NULL REFERENCES pibs (id),
    run_id bigint NOT NULL REFERENCES runs (id),
    source text NOT NULL,
    ref    bigint NOT NULL,
    points int NOT NULL,
    at     timestamptz NOT NULL,
    UNIQUE (pib_id, source, ref)
);
CREATE UNIQUE INDEX trainer_points_first ON trainer_points (source, ref)
    WHERE source IN ('first_catch', 'first_badge', 'first_champion');
CREATE INDEX trainer_points_pib ON trainer_points (pib_id, at);
