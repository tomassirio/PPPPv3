-- What happened in each run (append-only; later features read this, not the consoles).
CREATE TABLE game_events (
    id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id  bigint NOT NULL REFERENCES runs (id),
    kind    text NOT NULL,
    payload jsonb NOT NULL,
    at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX game_events_run ON game_events (run_id, at);

-- The latest snapshot of each run.
CREATE TABLE progress (
    run_id       bigint PRIMARY KEY REFERENCES runs (id),
    trainer      text NOT NULL,
    badges       int NOT NULL,
    dex_seen     int NOT NULL,
    dex_owned    int NOT NULL,
    map_group    int NOT NULL,
    map_num      int NOT NULL,
    play_seconds int NOT NULL,
    party        jsonb NOT NULL,
    updated_at   timestamptz NOT NULL DEFAULT now()
);
