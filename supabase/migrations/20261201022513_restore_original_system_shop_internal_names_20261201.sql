
UPDATE data.data_tbl_shop s
SET name = b.name
FROM data.shop_names_pt_br_backup_20261201 b
WHERE s.id = b.id;
