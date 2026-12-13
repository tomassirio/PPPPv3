-- Nuzlocke rules (Never Taxi) and game clear. A run ends (ended_at, end_reason) when a Never Taxi
-- Pib has no living Pokémon left; the Pib starts a new run on the same side. cleared_at: the run
-- entered the Hall of Fame, once; cleared_mode: the Pib's mode then (it sets the rates afterwards).
ALTER TABLE runs
    ADD COLUMN IF NOT EXISTS ended_at timestamptz,
    ADD COLUMN IF NOT EXISTS end_reason text CHECK (end_reason IN ('nuzlocke')),
    ADD COLUMN IF NOT EXISTS cleared_at timestamptz,
    ADD COLUMN IF NOT EXISTS cleared_mode text CHECK (cleared_mode IN ('rookie', 'experienced', 'nuzlocke'));

-- Each area's (region map section's) first encounter: the species (National Dex) and, once caught,
-- the Pokémon credited with it (personality, OT id).
CREATE TABLE IF NOT EXISTS nuzlocke_areas (
    run_id      bigint NOT NULL REFERENCES runs (id),
    area        smallint NOT NULL,
    species     smallint NOT NULL,
    caught_pid  bigint,
    caught_otid bigint,
    at          timestamptz NOT NULL,
    PRIMARY KEY (run_id, area)
);

-- Pokémon gone for good: fainted (the Graveyard) or released (an illegal catch). Removed from the
-- game whenever they show up in the party or the PC.
CREATE TABLE IF NOT EXISTS nuzlocke_dead (
    run_id       bigint NOT NULL REFERENCES runs (id),
    personality  bigint NOT NULL,
    otid         bigint NOT NULL,
    cause        text NOT NULL CHECK (cause IN ('fainted', 'released')),
    nickname     text NOT NULL,
    species      smallint NOT NULL, -- National Dex
    species_name text NOT NULL,
    level        smallint NOT NULL,
    area         text NOT NULL,
    at           timestamptz NOT NULL,
    PRIMARY KEY (run_id, personality, otid)
);

-- Beating the Champion rings the bell (ref: the run's id).
ALTER TABLE alerts DROP CONSTRAINT alerts_kind_check,
    ADD CONSTRAINT alerts_kind_check CHECK (kind IN ('dm', 'mention', 'flip', 'stain', 'achievement', 'help', 'mentor', 'champion'));
