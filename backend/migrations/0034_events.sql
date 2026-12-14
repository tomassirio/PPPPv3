-- Events (docs/superpowers/specs/2026-12-14-events-design.md). Where each projection is in each
-- Redis stream: the last event id it applied, written in the same transaction as its tables.
CREATE TABLE event_offsets (
    reader text NOT NULL,
    topic  text NOT NULL,
    id     text NOT NULL DEFAULT '0-0',
    PRIMARY KEY (reader, topic)
);

-- Turf's handicap from at on (Refresh: the tick, the brain's start): a report pays with the one in
-- force at its own time.
CREATE TABLE turf_handicaps (
    at    timestamptz PRIMARY KEY,
    magma double precision NOT NULL,
    aqua  double precision NOT NULL
);

-- Genesis: ev:game's projections as they were before its first event. A replay starts from these.
CREATE TABLE genesis_game_events AS TABLE game_events;
CREATE TABLE genesis_progress AS TABLE progress;
CREATE TABLE genesis_turf_points AS TABLE turf_points;
CREATE TABLE genesis_turf_pibs AS TABLE turf_pibs;
CREATE TABLE genesis_scores AS TABLE scores;
CREATE TABLE genesis_trainer_points AS TABLE trainer_points;
CREATE TABLE genesis_achievements AS TABLE achievements;
CREATE TABLE genesis_achievement_checks AS TABLE achievement_checks;
CREATE TABLE genesis_records AS TABLE records;
CREATE TABLE genesis_dex_owners AS TABLE dex_owners;
-- The veterans' progress and milestones (vet_collections, vet_mons, vet_v1_players are imports, not
-- ev:game's; withdrawals and Pokédexes written are deliveries: ev:delivery, later).
CREATE TABLE genesis_vet_progress AS TABLE vet_progress;
CREATE TABLE genesis_vet_milestones AS TABLE vet_milestones;
