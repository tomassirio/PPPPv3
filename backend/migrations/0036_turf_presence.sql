-- Turf presence (ev:game's turf reader): each run's active time not paid yet, written in the
-- transaction that stores the reader's offset, so a brain restart loses none of it and a replay
-- pays the same presence as live. Empty before the first event: a replay starts it from nothing.
CREATE TABLE turf_presence (
    run_id bigint PRIMARY KEY,
    last   timestamptz NOT NULL,
    secs   double precision NOT NULL
);
