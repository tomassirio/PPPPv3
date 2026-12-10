-- How many notes each Pib ever left (achievements): notes expire and only the newest per Pib stay,
-- so the notes table cannot say. Starts from the notes on the map now.
CREATE TABLE notes_left (
    pib_id bigint PRIMARY KEY REFERENCES pibs (id),
    n      int NOT NULL
);
INSERT INTO notes_left (pib_id, n) SELECT pib_id, count(*) FROM notes GROUP BY pib_id;
