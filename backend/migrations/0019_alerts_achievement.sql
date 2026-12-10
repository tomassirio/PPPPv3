-- Achievements (4e) ring the bell: ref is the achievement id.
ALTER TABLE alerts DROP CONSTRAINT alerts_kind_check,
    ADD CONSTRAINT alerts_kind_check CHECK (kind IN ('dm', 'mention', 'flip', 'stain', 'achievement'));
