-- Translate Vietnamese map/destination labels embedded in NPC transport func_info.
-- Keep map IDs, costs, coordinates, delimiters and all NPC behavior unchanged.
BEGIN;
UPDATE data.data_tbl_npc
SET func_info = replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(func_info, 'Bàn Địa Tộc', 'Tribo Bandi'), 'Liêu Vân Tộc', 'Tribo Liaoyun'), 'Linh Vũ Tộc', 'Tribo Lingwu'), 'Thiên Khung Tộc', 'Tribo Tianqiong'), 'Huyền Lâm Tộc', 'Tribo Xuanlin'), 'Lưu Hỏa Tộc', 'Tribo Liuhuo'), 'Lê Dương Bắc', 'Beiliyang'), 'Đông Huyền Thành', 'Cidade de Dongxuan'), 'Quyến Cố Thành', 'Cidade de Quangu'), 'Điêu Linh Thôn', 'Vila Diaoling'), 'Tử Tức Đảo', 'Ilha Zixi'), 'Lê Dương Đảo', 'Ilha de Beiliyang'), 'Xuất Vân Thôn', 'Vila Xuyun'), 'Tinh Linh Thành', 'Cidade dos Elfos'), 'Tiên Lạp Thành', 'Cidade de Xianla'), 'Bàng Bối Thành', 'Cidade de Pangbei'), 'Trầm Thụy Lâm', 'Floresta Shenrui'), 'Nông Trường Số 1', 'Fazenda 1'), 'Nông Trường Số 2', 'Fazenda 2'), 'Tháp Khắc Nguyên', 'Torre Keyuan'), 'Thành Phố Chìm', 'Cidade Submersa'), 'Mị Hoặc Lâm', 'Floresta Encantada')
WHERE id = ANY(ARRAY[299,300,331,332,333,405,429,480,492,494,497,508,531,566,567,646,933,1164,1516,1848,2203,2405]::bigint[])
  AND func_info IS NOT NULL;
COMMIT;
