-- The daily spy (team watch): at each daily tick each side gets one target from the other side.
-- day: that tick. No row: nobody qualified that day.
CREATE TABLE spy_targets (
    day        timestamptz NOT NULL,
    side       text NOT NULL CHECK (side IN ('magma', 'aqua')),
    target_pib bigint NOT NULL REFERENCES pibs (id),
    PRIMARY KEY (day, side)
);
