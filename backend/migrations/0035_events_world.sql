-- ev:world (docs/superpowers/specs/2026-12-14-events-design.md): the clock's projections as they
-- were before its first event. Turf's ticks (zone_days, weeks, seasons) and handicaps, and the
-- daily spy's targets. A replay starts from these.
CREATE TABLE genesis_ticks AS TABLE ticks;
CREATE TABLE genesis_zone_days AS TABLE zone_days;
CREATE TABLE genesis_weeks AS TABLE weeks;
CREATE TABLE genesis_seasons AS TABLE seasons;
CREATE TABLE genesis_turf_handicaps AS TABLE turf_handicaps;
CREATE TABLE genesis_spy_targets AS TABLE spy_targets;
