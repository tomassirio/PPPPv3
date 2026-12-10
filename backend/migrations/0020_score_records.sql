-- Records (4e): each Pib's personal bests, all time since the world reset. id is the Go table's
-- (score.RecordKinds); value only ever gets better (higher, or lower for the speed ones), at is when
-- it was set. Playtime is not stored: it is the run's clock in scores.
CREATE TABLE records (
    pib_id bigint NOT NULL REFERENCES pibs (id),
    id     text NOT NULL,
    value  double precision NOT NULL,
    at     timestamptz NOT NULL,
    PRIMARY KEY (pib_id, id)
);
