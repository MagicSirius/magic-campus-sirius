-- The original expansion book now unlocks the seventh backpack page.
UPDATE data.data_tbl_item_template
SET description = 'Tăng thêm 1 ngăn không gian sử dụng túi đồ, tối đa có thể mở rộng 7 ngăn.'
WHERE id = 325;
