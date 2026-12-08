-- The Pibs' Pokédex: who has seen and who has caught each species (National Dex number), from their
-- games' Pokédex flags. at is when the brain first read the flag; NULL "before records": a species a
-- Pib already had at their first report after 4b that no game event dates. Caught implies seen.
CREATE TABLE dex_owners (
    pib_id  bigint NOT NULL REFERENCES pibs (id),
    species int NOT NULL CHECK (species BETWEEN 1 AND 386),
    kind    text NOT NULL CHECK (kind IN ('seen', 'caught')),
    at      timestamptz,
    PRIMARY KEY (pib_id, species, kind)
);
-- Who was first: per species and kind, the earliest known time (NULLs last).
CREATE INDEX dex_owners_first ON dex_owners (species, kind, at);
