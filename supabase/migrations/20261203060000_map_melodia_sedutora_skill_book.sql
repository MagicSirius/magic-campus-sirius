-- Map the Mê Mị Chi Âm skill book (template 150) directly to its
-- level-1 skill record. Name-based resolution is unreliable because the
-- localized item name is Portuguese while the skill catalog remains Vietnamese.
-- Inventory instance 2637 is a player item ID; its template_id is 150.
UPDATE data.data_tbl_item_template
SET skill_id = 2067
WHERE id = 150
  AND type = 505
  AND skill_id = 0;

-- Keep the migration safe to re-run and fail loudly if the catalog no longer
-- contains the expected item/skill relationship.
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM data.data_tbl_item_template
    WHERE id = 150 AND type = 505 AND skill_id = 2067
  ) THEN
    RAISE EXCEPTION 'Skill book template 150 is not mapped to Mê Mị Chi Âm skill 2067';
  END IF;
END $$;
