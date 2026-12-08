-- Notes left on tiles (social plan 4): a phrase and a word from the lists, rendered once. One public
-- note per tile, one team note per side per tile. handle: the author's tag when they wrote it.
CREATE TABLE notes (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id bigint NOT NULL REFERENCES pibs (id),
    handle text NOT NULL,
    map    text NOT NULL,
    x      smallint NOT NULL,
    y      smallint NOT NULL,
    scope  text NOT NULL CHECK (scope IN ('public', 'team')),
    side   text NOT NULL CHECK (side IN ('magma', 'aqua')),
    text   text NOT NULL,
    at     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX notes_public_tile ON notes (map, x, y) WHERE scope = 'public';
CREATE UNIQUE INDEX notes_team_tile ON notes (map, x, y, side) WHERE scope = 'team';
CREATE INDEX notes_map ON notes (map);
CREATE INDEX notes_pib ON notes (pib_id, id);
CREATE INDEX notes_at ON notes (at);

-- "Good": once per Pib per note, gone with the note.
CREATE TABLE note_goods (
    note_id bigint NOT NULL REFERENCES notes (id) ON DELETE CASCADE,
    pib_id  bigint NOT NULL REFERENCES pibs (id),
    PRIMARY KEY (note_id, pib_id)
);
