-- NPC 1571 (Sứ Giả Đôi Cánh): the three featured wings are blue quality.
-- Shop-slot quality is the Flash quality scale; 10 maps to blue (ceil(10 / 5) = 2).
UPDATE data.data_tbl_shop_slot
SET quality = 10
WHERE sid = 87
  AND type = 19
  AND item_id IN (1676, 1677, 1678);
