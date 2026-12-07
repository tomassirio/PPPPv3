CREATE TABLE cartridges (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game        text NOT NULL CHECK (game IN ('ruby', 'sapphire', 'emerald')),
    revision    text NOT NULL,
    sha1        text NOT NULL UNIQUE,
    uploaded_at timestamptz NOT NULL DEFAULT now()
);
