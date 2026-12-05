-- Record the authenticated administrator account for new campaigns.
ALTER TABLE player.special_gift_campaign ADD COLUMN IF NOT EXISTS created_by_account_id bigint;
