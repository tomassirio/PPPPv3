-- Social plan 3: the alerts bell and its email digest.
-- Email alerts are opt-in per Pib (Settings).
ALTER TABLE pibs ADD COLUMN email_alerts boolean NOT NULL DEFAULT false;

-- One row per alert a Pib gets: a DM, a mention, a zone their side lost, a reaction to their stain.
-- ref: the message id, zone id or stain id. emailed_at: the digest that carried it.
CREATE TABLE alerts (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib        bigint NOT NULL REFERENCES pibs (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('dm', 'mention', 'flip', 'stain')),
    text       text NOT NULL,
    ref        text NOT NULL DEFAULT '',
    at         timestamptz NOT NULL,
    read_at    timestamptz,
    emailed_at timestamptz
);
CREATE INDEX alerts_pib ON alerts (pib, id);
CREATE INDEX alerts_at ON alerts (at);
-- The digest's candidates: unread and not mailed yet.
CREATE INDEX alerts_unmailed ON alerts (pib, id) WHERE read_at IS NULL AND emailed_at IS NULL;
