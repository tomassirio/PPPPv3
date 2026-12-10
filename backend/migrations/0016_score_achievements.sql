-- Achievements (4e): one row per badge a Pib unlocked, once. id is the Go table's (score.Entries);
-- its Points are trainer_points rows with source 'achievement'.
CREATE TABLE achievements (
    pib_id      bigint NOT NULL REFERENCES pibs (id),
    id          text NOT NULL,
    unlocked_at timestamptz NOT NULL,
    PRIMARY KEY (pib_id, id)
);
CREATE INDEX achievements_id ON achievements (id);

-- A Pib's latest report check: what the snapshot said for each achievement that reads one (the
-- tick's checks and the list have no snapshot). No row yet: the next check unlocks quietly.
CREATE TABLE achievement_checks (
    pib_id bigint PRIMARY KEY REFERENCES pibs (id),
    have   jsonb NOT NULL, -- {"own100": 63, ...}
    at     timestamptz NOT NULL
);
