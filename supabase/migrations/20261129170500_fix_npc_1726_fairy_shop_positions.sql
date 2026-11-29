-- NPC 1726 / shop 96: give the Thần Chết fairy gift bag its own visible slot.
-- The original Luthebao row had a duplicate position (100) with item 3394.
UPDATE data.data_tbl_shop_slot
SET position = 105
WHERE id = 4469
  AND sid = 96
  AND item_id = 4030
  AND position = 100;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM data.data_tbl_shop_slot
    WHERE id = 4469 AND sid = 96 AND item_id = 4030 AND position = 105
  ) THEN
    RAISE EXCEPTION 'NPC 1726 fairy shop slot 4469 was not updated';
  END IF;

  IF EXISTS (
    SELECT 1
    FROM data.data_tbl_shop_slot
    WHERE sid = 96
    GROUP BY position
    HAVING count(*) > 1
  ) THEN
    RAISE EXCEPTION 'NPC 1726 fairy shop still contains overlapping positions';
  END IF;
END $$;
