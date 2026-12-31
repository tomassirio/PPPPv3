-- Early / alpha access: lets invited testers pass the Coming Soon launch gate without admin rights.
ALTER TABLE pibs ADD COLUMN early_access boolean NOT NULL DEFAULT false;
ALTER TABLE genesis_pibs ADD COLUMN early_access boolean NOT NULL DEFAULT false;
