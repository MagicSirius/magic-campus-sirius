-- Quest 3983: "Trấn Ma Tháp Tầng 1 (4)" requires defeating
-- "Nấm Vương Tiền Nhiệm". Creature 666 is absent from TBL_CREATURE;
-- creature 684 is the exact matching template and is used by the quest-battle NPC 1047.
UPDATE data.data_tbl_quest_require
SET item_id = 684
WHERE id = 3865
  AND qid = 3983
  AND kind = 2
  AND type = 12
  AND item_id = 666;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM data.data_tbl_quest_require
    WHERE id = 3865
      AND qid = 3983
      AND kind = 2
      AND type = 12
      AND item_id = 684
  ) THEN
    RAISE EXCEPTION 'Quest 3983 boss reference correction did not apply';
  END IF;
  IF NOT EXISTS (
    SELECT 1
    FROM data.data_tbl_creature
    WHERE id = 684
  ) THEN
    RAISE EXCEPTION 'Quest 3983 corrected creature 684 is missing';
  END IF;
END $$;
