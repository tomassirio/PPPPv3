-- A line the server posts (a gold achievement on Everyone): pib_id is who it is about, the text says
-- it all, nobody sent it.
ALTER TABLE messages ADD COLUMN system boolean NOT NULL DEFAULT false;
