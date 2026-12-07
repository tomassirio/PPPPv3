CREATE TABLE runs (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id       bigint NOT NULL UNIQUE REFERENCES pibs (id),
    cartridge_id bigint NOT NULL REFERENCES cartridges (id),
    side         text NOT NULL CHECK (side IN ('magma', 'aqua')),
    started_at   timestamptz NOT NULL DEFAULT now()
);
