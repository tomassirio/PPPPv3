-- A Never Taxi run's first Poké Ball: its wild battles use areas only from then on, for good (running
-- out later frees nothing).
CREATE TABLE IF NOT EXISTS nuzlocke_balls (
    run_id bigint PRIMARY KEY REFERENCES runs (id),
    at     timestamptz NOT NULL
);
