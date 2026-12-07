-- A Pib keeps one run per game (Ruby, Sapphire, Emerald); exactly one is active: the cartridge their
-- console boots and the side they fight for. The others keep their saves for a switch back.
ALTER TABLE runs ADD COLUMN game text;
UPDATE runs r SET game = c.game FROM cartridges c WHERE c.id = r.cartridge_id;
ALTER TABLE runs
    ALTER COLUMN game SET NOT NULL,
    ADD CONSTRAINT runs_game_check CHECK (game IN ('ruby', 'sapphire', 'emerald')),
    ADD COLUMN active boolean NOT NULL DEFAULT true,
    DROP CONSTRAINT runs_pib_id_key,
    ADD CONSTRAINT runs_pib_game_key UNIQUE (pib_id, game);
CREATE UNIQUE INDEX runs_one_active ON runs (pib_id) WHERE active;

-- v2_trainer_score: PPPPv2's Trainer Score, imported once (pppp3 import-v2), for team strength.
-- defected_at: when the Pib last switched sides (the Defector tag and the 4-week rule).
ALTER TABLE pibs ADD COLUMN v2_trainer_score int, ADD COLUMN defected_at timestamptz;
