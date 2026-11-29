-- Beginner Wing Gift Pack (database item template 2829).
-- It grants exactly one of the three wings sold by NPC 1571, at blue quality.
-- The client resource key event:L_IT|803 is a localization key, not the item template ID.
INSERT INTO data.data_tbl_item_award
    (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES
    (2829001, 2829, 1676, 19, 1, 100, 10, 0, '{}'::jsonb), -- Cánh Thiên Sứ
    (2829002, 2829, 1677, 19, 1, 100, 10, 0, '{}'::jsonb), -- Cánh Ác Ma
    (2829003, 2829, 1678, 19, 1, 100, 10, 0, '{}'::jsonb)  -- Cánh Bích Không
ON CONFLICT (id) DO UPDATE SET
    item_id = EXCLUDED.item_id,
    award_id = EXCLUDED.award_id,
    type = EXCLUDED.type,
    count = EXCLUDED.count,
    rate = EXCLUDED.rate,
    quality = EXCLUDED.quality,
    pre_name_type = EXCLUDED.pre_name_type,
    payload = EXCLUDED.payload;

-- NPC 1571's shop rows were still white in the live data despite the old seed fix.
UPDATE data.data_tbl_shop_slot
SET quality = 10
WHERE sid = 87
  AND type = 19
  AND item_id IN (1676, 1677, 1678);

-- Keep the item's description consistent with its actual three-outcome reward pool.
UPDATE data.data_tbl_item_template
SET description = 'Ngẫu nhiên nhận được 1 trong 3 loại cánh (Thiên Sứ, Ác Ma hoặc Bích Không), phẩm chất màu xanh lam, cấp độ sử dụng 70.'
WHERE id = 2829;
