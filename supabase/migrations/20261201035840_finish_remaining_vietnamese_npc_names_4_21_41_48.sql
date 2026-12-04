UPDATE data.data_tbl_npc
SET name = CASE
 WHEN id=4 THEN 'Investigador de Abastecimento de Água'
 WHEN id=21 THEN 'Cogumelo Fresco'
 WHEN id IN (41,43,45) THEN 'Comerciante de Ferramentas'
 WHEN id=48 THEN 'Ancião de Quangu'
 ELSE name END,
on_service_text = CASE
 WHEN id=4 THEN 'Estou investigando a causa da escassez de água.'
 WHEN id=21 THEN 'Que cogumelo enorme! (Ouvi dizer que o restaurante Ouyang, na Cidade de Dongxuan, está comprando!)'
 WHEN id IN (41,43,45) THEN 'Ha ha! Meu negócio está prosperando cada vez mais. Acabei de receber uma nova remessa de mercadorias. Vendo apenas por prata, a preços muito baixos e em quantidade limitada. Aproveite, pois não encontrará esses produtos em outro lugar!'
 WHEN id=48 THEN 'As missões recorrentes incluem encontrar pessoas, capturar mascotes, derrotar monstros e procurar itens.'
 ELSE on_service_text END
WHERE id IN (4,21,41,43,45,48);