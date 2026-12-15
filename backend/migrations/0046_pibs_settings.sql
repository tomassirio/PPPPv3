-- Settings (8e) a Pib keeps on every device, from ev:player (the pibs reader): the avatar ('' the
-- Google picture or initials, 'spinda' a Spinda with the Pib's own spots) and the alert kinds they
-- turned off. Their genesis is the default: nobody had them before the first event.
ALTER TABLE pibs ADD COLUMN avatar text NOT NULL DEFAULT '',
    ADD COLUMN alerts_off text[] NOT NULL DEFAULT '{}';
ALTER TABLE genesis_pibs ADD COLUMN avatar text NOT NULL DEFAULT '',
    ADD COLUMN alerts_off text[] NOT NULL DEFAULT '{}';
