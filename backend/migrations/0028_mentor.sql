-- Mentors (roadmap 6): an Experienced or Never Taxi Pib's one pupil, a Rookie on their side. The row
-- stays when the pupil drops them (pupil_id NULL): picked_at is when they may pick again (7 days on).
-- The runs are the pair's when picked: the pair ends with either run.
CREATE TABLE mentors (
    mentor_id  bigint PRIMARY KEY REFERENCES pibs (id),
    mentor_run bigint NOT NULL REFERENCES runs (id),
    pupil_id   bigint REFERENCES pibs (id),
    pupil_run  bigint REFERENCES runs (id),
    picked_at  timestamptz NOT NULL
);
CREATE INDEX mentors_pupil ON mentors (pupil_id);

-- A mentor's gifts from the weekly allowance, on their way into the pupil's PC: delivered_at once the
-- worker wrote them, full_at while the PC had no room at the last try. gift is the list's id.
CREATE TABLE mentor_gifts (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    mentor_id    bigint NOT NULL REFERENCES pibs (id),
    pupil_id     bigint NOT NULL REFERENCES pibs (id),
    gift         text NOT NULL,
    item         int NOT NULL,
    qty          int NOT NULL,
    sent_at      timestamptz NOT NULL,
    full_at      timestamptz,
    delivered_at timestamptz
);
CREATE INDEX mentor_gifts_mentor ON mentor_gifts (mentor_id, sent_at);
CREATE INDEX mentor_gifts_pending ON mentor_gifts (pupil_id) WHERE delivered_at IS NULL;
-- Exp. Share and Lucky Egg: once per mentor and pupil.
CREATE UNIQUE INDEX mentor_gifts_once ON mentor_gifts (mentor_id, pupil_id, gift) WHERE gift IN ('exp-share', 'lucky-egg');

-- A gift that reached its pupil rings both bells (ref: "gift:<mentor>" for the pupil, "reached:<pupil>" for the mentor).
ALTER TABLE alerts DROP CONSTRAINT alerts_kind_check,
    ADD CONSTRAINT alerts_kind_check CHECK (kind IN ('dm', 'mention', 'flip', 'stain', 'achievement', 'help', 'mentor'));
