-- Social plan 2 (chat). Renumber to the next free number at merge if 0007 is taken by then: names,
-- not numbers, are what schema_migrations records, so only the order among unshipped files matters.

-- Handles: what @mentions and name tags use. Made from the first word of the name (ASCII letters,
-- digits, _), a number appended on a clash; a Pib changes theirs in Settings (pibs.SetHandle).
CREATE FUNCTION pib_handle(name text) RETURNS text LANGUAGE plpgsql AS $$
DECLARE
    base text := left(regexp_replace(split_part(btrim(name), ' ', 1), '[^A-Za-z0-9_]', '', 'g'), 14);
    h    text;
    n    int := 1;
BEGIN
    IF length(base) < 2 THEN
        base := 'Pib';
    END IF;
    h := base;
    WHILE lower(h) IN ('team', 'all') OR EXISTS (SELECT 1 FROM pibs WHERE lower(handle) = lower(h)) LOOP
        n := n + 1;
        h := base || n;
    END LOOP;
    RETURN h;
END $$;

ALTER TABLE pibs
    ADD COLUMN handle text,
    ADD COLUMN muted_until timestamptz;

DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT id, name FROM pibs ORDER BY id LOOP
        UPDATE pibs SET handle = pib_handle(r.name) WHERE id = r.id;
    END LOOP;
END $$;

ALTER TABLE pibs
    ALTER COLUMN handle SET NOT NULL,
    ADD CONSTRAINT pibs_handle_check CHECK (handle ~ '^[A-Za-z0-9_]{2,16}$' AND lower(handle) NOT IN ('team', 'all'));
CREATE UNIQUE INDEX pibs_handle_key ON pibs (lower(handle));

-- Every new Pib gets one, whoever inserts it (sign-up, the dev login, seeded admins).
-- ponytail: two sign-ups with the same first name at the same instant: the second fails its insert
-- on the unique index and signs in again; a retry loop if it ever happens.
CREATE FUNCTION pibs_handle() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.handle IS NULL THEN
        NEW.handle := pib_handle(NEW.name);
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER pibs_handle BEFORE INSERT ON pibs FOR EACH ROW EXECUTE FUNCTION pibs_handle();

-- Chat lines. side: the sender's side when sent (NULL without a run); team lines are read by it.
-- to_pib: a DM's receiver. map: where a say was said (kept for moderation, never read back).
CREATE TABLE messages (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id     bigint NOT NULL REFERENCES pibs (id),
    ch         text NOT NULL CHECK (ch IN ('team', 'all', 'dm', 'say')),
    side       text CHECK (side IN ('magma', 'aqua')),
    to_pib     bigint REFERENCES pibs (id),
    map        text,
    text       text NOT NULL,
    at         timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    deleted_by bigint REFERENCES pibs (id),
    CHECK (ch <> 'team' OR side IS NOT NULL),
    CHECK ((ch = 'dm') = (to_pib IS NOT NULL)),
    CHECK ((ch = 'say') = (map IS NOT NULL))
);
CREATE INDEX messages_team ON messages (side, id) WHERE ch = 'team';
CREATE INDEX messages_all ON messages (id) WHERE ch = 'all';
CREATE INDEX messages_dm ON messages (least(pib_id, to_pib), greatest(pib_id, to_pib), id) WHERE ch = 'dm';
CREATE INDEX messages_at ON messages (at);
