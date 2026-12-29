-- Push notifications (alerts/push.go): the site's own key, made once at the first boot (the browsers' push
-- services know the site by it, so losing it loses every subscription), and the browsers that asked.
CREATE TABLE push_key (
    one     boolean PRIMARY KEY DEFAULT true CHECK (one),
    private bytea NOT NULL
);
CREATE TABLE push_subs (
    endpoint text PRIMARY KEY,
    pib      bigint NOT NULL REFERENCES pibs (id) ON DELETE CASCADE,
    p256dh   bytea NOT NULL,
    auth     bytea NOT NULL,
    at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX push_subs_pib ON push_subs (pib, at);
