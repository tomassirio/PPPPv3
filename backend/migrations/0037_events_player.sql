-- ev:player and ev:delivery (docs/superpowers/specs/2026-12-14-events-design.md): their projections as
-- they were before the first event. A replay starts from these.
-- Pibs and runs are never deleted by a replay (everything points at them): their readers put the
-- columns they write back from these copies.
CREATE TABLE genesis_pibs AS TABLE pibs;
CREATE TABLE genesis_access_requests AS TABLE access_requests;
CREATE TABLE genesis_runs AS TABLE runs;
-- The daily report's claims, pack picks and gifts; mentors and their gifts; the veterans' withdrawals
-- and Pokédexes written.
CREATE TABLE genesis_daily_claims AS TABLE daily_claims;
CREATE TABLE genesis_pack_picks AS TABLE pack_picks;
CREATE TABLE genesis_gifts AS TABLE gifts;
CREATE TABLE genesis_mentors AS TABLE mentors;
CREATE TABLE genesis_mentor_gifts AS TABLE mentor_gifts;
CREATE TABLE genesis_vet_withdrawals AS TABLE vet_withdrawals;
CREATE TABLE genesis_vet_dex_imports AS TABLE vet_dex_imports;
