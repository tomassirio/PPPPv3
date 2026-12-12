-- Help me: a Rookie's request for help rings their teammates' bells (ref: the Rookie's pib).
ALTER TABLE alerts DROP CONSTRAINT alerts_kind_check,
    ADD CONSTRAINT alerts_kind_check CHECK (kind IN ('dm', 'mention', 'flip', 'stain', 'achievement', 'help'));
