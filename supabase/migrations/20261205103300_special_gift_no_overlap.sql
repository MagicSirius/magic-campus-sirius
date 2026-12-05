-- Prevent overlapping campaigns, including concurrent inserts.
ALTER TABLE player.special_gift_campaign
ADD CONSTRAINT special_gift_campaign_no_overlap
EXCLUDE USING gist (tstzrange(available_at, expires_at, '[)') WITH &&);
