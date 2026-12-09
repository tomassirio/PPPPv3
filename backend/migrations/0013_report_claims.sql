-- The daily report's reward (4c). One claim per Pib per tick, paid once (the primary key). day_n is
-- the calendar day (the Pib's claims so far + 1), streak the ticks claimed in a row with this one;
-- rank and title are the Pib's when they claimed, so the next report can say what changed.
CREATE TABLE daily_claims (
    pib_id     bigint NOT NULL REFERENCES pibs (id),
    tick       timestamptz NOT NULL,
    day_n      int NOT NULL,
    streak     int NOT NULL,
    item       int NOT NULL,
    qty        int NOT NULL,
    bonus_item int,
    bonus_qty  int,
    rank       int, -- NULL: no Trainer Score yet
    title      text NOT NULL DEFAULT '',
    claimed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (pib_id, tick)
);

-- Items on their way into a Pib's PC: a claim writes its gifts, the brain's delivery sets
-- delivered_at once the worker wrote them into the running game.
CREATE TABLE gifts (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id       bigint NOT NULL REFERENCES pibs (id),
    tick         timestamptz NOT NULL, -- the claim that paid it
    item         int NOT NULL,
    qty          int NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    delivered_at timestamptz
);
CREATE INDEX gifts_pending ON gifts (pib_id) WHERE delivered_at IS NULL;
