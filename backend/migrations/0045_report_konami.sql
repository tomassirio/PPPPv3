-- The Konami code's gift (8f): once per Pib, ever. The report reader of ev:player writes it (kind
-- konami) with the gift into the PC's queue; a replay starts from the genesis copy.
CREATE TABLE konami (
    pib_id bigint PRIMARY KEY REFERENCES pibs (id),
    at     timestamptz NOT NULL
);
CREATE TABLE genesis_konami AS TABLE konami;
