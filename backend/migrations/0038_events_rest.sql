-- ev:link, ev:social, ev:admin and the Nuzlocke reader (docs/superpowers/specs/2026-12-14-events-design.md,
-- phase 5): their projections as they were before the first event. A replay starts from these.

-- A reader that came after its topic had events (the Nuzlocke reader on ev:game) starts at the topic's
-- head, and so does its replay: genesis is that id (its tables' genesis copies are their state then).
ALTER TABLE event_offsets ADD COLUMN genesis text NOT NULL DEFAULT '0-0';

-- The Nuzlocke rules' memory of a run's reports (known Pokémon, the last foe, the link window, the
-- spared): in memory before, so a restart or a replay forgot it. New: empty before the first event.
CREATE TABLE nuzlocke_memory (
    run_id bigint PRIMARY KEY REFERENCES runs (id),
    memo   jsonb NOT NULL
);
CREATE TABLE genesis_nuzlocke_areas AS TABLE nuzlocke_areas;
CREATE TABLE genesis_nuzlocke_dead AS TABLE nuzlocke_dead;
CREATE TABLE genesis_nuzlocke_balls AS TABLE nuzlocke_balls;
CREATE TABLE genesis_nuzlocke_trainer AS TABLE nuzlocke_trainer;

-- ev:social: chat lines, notes on tiles and who found them good.
CREATE TABLE genesis_messages AS TABLE messages;
CREATE TABLE genesis_notes AS TABLE notes;
CREATE TABLE genesis_note_goods AS TABLE note_goods;
CREATE TABLE genesis_notes_left AS TABLE notes_left;

-- ev:admin: the veterans' imports, mutes and v2 Trainer Scores (the pibs reader's columns now).
CREATE TABLE genesis_vet_collections AS TABLE vet_collections;
CREATE TABLE genesis_vet_mons AS TABLE vet_mons;
CREATE TABLE genesis_vet_v1_players AS TABLE vet_v1_players;
UPDATE genesis_pibs g SET muted_until = p.muted_until, v2_trainer_score = p.v2_trainer_score FROM pibs p WHERE p.id = g.id;

-- ev:link: invasion points were kept out of turf's replay; from now on they are events. Those paid
-- before are genesis.
INSERT INTO genesis_turf_points SELECT * FROM turf_points
WHERE source = 'invasion' AND id NOT IN (SELECT id FROM genesis_turf_points);
