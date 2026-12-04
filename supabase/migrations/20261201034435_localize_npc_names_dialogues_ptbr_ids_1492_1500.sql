UPDATE data.data_tbl_npc
SET name = CASE
 WHEN id=1492 THEN 'Cidade de Dongxuan'
 WHEN id=1493 THEN 'Chefe da Tribo Bối Tư'
 WHEN id IN (1494,1496,1498,1500) THEN 'Madrinha'
 WHEN id IN (1495,1497,1499) THEN 'Padrinho'
 ELSE name END,
on_service_text = CASE WHEN id=1493 THEN 'Vocês foram feitos um para o outro! Hoje estão juntos; valorizem-se sempre e sejam muito felizes!' ELSE on_service_text END
WHERE id IN (1492,1493,1494,1495,1496,1497,1498,1499,1500);