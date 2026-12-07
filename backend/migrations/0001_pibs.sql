CREATE TABLE pibs (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email        text NOT NULL UNIQUE CHECK (email = lower(email)),
    name         text NOT NULL,
    role         text NOT NULL DEFAULT 'pib' CHECK (role IN ('pib', 'admin')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz
);

CREATE TABLE access_requests (
    email      text PRIMARY KEY CHECK (email = lower(email)),
    name       text NOT NULL,
    status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'denied')),
    created_at timestamptz NOT NULL DEFAULT now()
);
