-- ×10 zones (docs/superpowers/specs/2026-12-15-turf-tint-design.md): the zones a season's opening tick
-- made ×10, from ev:world's tick event (the clock picks them; replay never does). Empty for every
-- other tick, and for the ticks before the event carried them (the genesis copy too).
ALTER TABLE ticks ADD COLUMN jackpots text[] NOT NULL DEFAULT '{}';
ALTER TABLE genesis_ticks ADD COLUMN jackpots text[] NOT NULL DEFAULT '{}';
