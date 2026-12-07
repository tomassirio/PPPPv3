-- Every point earned in a zone, one row per earning (append-only). tick: the daily tick that counted
-- it, NULL until then (a row that commits after its tick ran is counted by the next one).
CREATE TABLE turf_points (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id     bigint NOT NULL REFERENCES pibs (id),
    run_id     bigint NOT NULL REFERENCES runs (id),
    side       text NOT NULL CHECK (side IN ('magma', 'aqua')),
    zone       text NOT NULL,
    source     text NOT NULL,
    base       double precision NOT NULL,
    multiplier double precision NOT NULL,
    points     double precision NOT NULL,
    at         timestamptz NOT NULL DEFAULT now(),
    tick       timestamptz,
    ref        bigint -- the trainer id of a trainer row
);
-- A trainer pays once per run, ever: a soft reset or restore fires the same flag again.
CREATE UNIQUE INDEX turf_points_trainer ON turf_points (run_id, ref) WHERE source = 'trainer';
CREATE INDEX turf_points_untallied ON turf_points (at) WHERE tick IS NULL;
CREATE INDEX turf_points_pib ON turf_points (pib_id, at);
CREATE INDEX turf_points_zone ON turf_points (zone, at);

-- One row per daily tick that ran: a tick never runs twice.
CREATE TABLE ticks (
    at     timestamptz PRIMARY KEY,
    ran_at timestamptz NOT NULL DEFAULT now()
);

-- Each zone after each tick: points per side (decayed, then the day's added) and who holds it.
CREATE TABLE zone_days (
    zone   text NOT NULL,
    tick   timestamptz NOT NULL REFERENCES ticks (at),
    magma  double precision NOT NULL,
    aqua   double precision NOT NULL,
    holder text CHECK (holder IN ('magma', 'aqua')),
    PRIMARY KEY (zone, tick)
);

-- Each Sunday tick: zones held per side and the week's winner (NULL: a draw).
CREATE TABLE weeks (
    tick   timestamptz PRIMARY KEY REFERENCES ticks (at),
    magma  int NOT NULL,
    aqua   int NOT NULL,
    winner text CHECK (winner IN ('magma', 'aqua'))
);

-- Each Pib's latest report, for strength: side, game, badges and top party level.
CREATE TABLE turf_pibs (
    pib_id     bigint PRIMARY KEY REFERENCES pibs (id),
    run_id     bigint NOT NULL REFERENCES runs (id),
    side       text NOT NULL CHECK (side IN ('magma', 'aqua')),
    game       text NOT NULL,
    badges     int NOT NULL,
    top_level  int NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
