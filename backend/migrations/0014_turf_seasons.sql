-- Seasons (4d): the war runs in seasons of PPPP_SEASON_TICKS ticks. One row per closed season, written
-- by the tick that closes it, in its transaction: n is unique, so a season closes once.
CREATE TABLE seasons (
    n           int PRIMARY KEY,
    cycle       int NOT NULL,
    pos         int NOT NULL, -- 1 .. PPPP_SEASON_CYCLE: which prize, the Grand Champion at the last
    first_tick  timestamptz NOT NULL, -- the tick that opened it (the map emptied); points count after it
    last_tick   timestamptz NOT NULL REFERENCES ticks (at), -- the tick that closed it
    magma_share double precision NOT NULL, -- map share at the close: the zone weight held ÷ 82
    aqua_share  double precision NOT NULL,
    winner      text CHECK (winner IN ('magma', 'aqua')), -- NULL: a draw
    grand       text CHECK (grand IN ('magma', 'aqua', 'both')), -- the cycle's Grand Champion, at its last season
    closed_at   timestamptz NOT NULL DEFAULT now()
);
