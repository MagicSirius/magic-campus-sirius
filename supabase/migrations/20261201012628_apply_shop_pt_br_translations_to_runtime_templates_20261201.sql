
CREATE TABLE IF NOT EXISTS data.shop_item_template_pt_br_backup_20261201 (
  id integer PRIMARY KEY, name text, description text
);
INSERT INTO data.shop_item_template_pt_br_backup_20261201 (id, name, description)
SELECT DISTINCT i.id, i.name, i.description
FROM data.data_tbl_item_template i
JOIN data.data_tbl_shop_slot s ON s.item_id = i.id AND s.type <> 19
WHERE EXISTS (SELECT 1 FROM data.item_translations_pt_br t WHERE t.item_id = i.id)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS data.shop_equipt_template_pt_br_backup_20261201 (
  id integer PRIMARY KEY, name text, description text
);
INSERT INTO data.shop_equipt_template_pt_br_backup_20261201 (id, name, description)
SELECT DISTINCT e.id, e.name, e.description
FROM data.data_tbl_equipt_template e
JOIN data.data_tbl_shop_slot s ON s.item_id = e.id AND s.type = 19
WHERE EXISTS (SELECT 1 FROM data.equipt_translations_pt_br t WHERE t.equipt_id = e.id)
ON CONFLICT (id) DO NOTHING;

UPDATE data.data_tbl_item_template i
SET name = t.name_pt,
    description = COALESCE(t.description_pt, i.description)
FROM data.item_translations_pt_br t
WHERE t.item_id = i.id
  AND EXISTS (
    SELECT 1 FROM data.data_tbl_shop_slot s
    WHERE s.item_id = i.id AND s.type <> 19
  )
  AND NULLIF(BTRIM(t.name_pt), '') IS NOT NULL
  AND NULLIF(BTRIM(t.description_pt), '') IS NOT NULL;

UPDATE data.data_tbl_equipt_template e
SET name = t.name_pt,
    description = COALESCE(t.description_pt, e.description)
FROM data.equipt_translations_pt_br t
WHERE t.equipt_id = e.id
  AND EXISTS (
    SELECT 1 FROM data.data_tbl_shop_slot s
    WHERE s.item_id = e.id AND s.type = 19
  )
  AND NULLIF(BTRIM(t.name_pt), '') IS NOT NULL
  AND NULLIF(BTRIM(t.description_pt), '') IS NOT NULL;
