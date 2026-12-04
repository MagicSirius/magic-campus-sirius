-- Localização PT-BR dos NPCs adicionais.
-- Mantém intactos todos os campos de lógica, aparência, localização e interação.
UPDATE data.data_tbl_npc
SET name = CASE
 WHEN id=50 THEN 'Pirata'
 WHEN id=51 THEN 'Chefe dos Piratas'
 WHEN id=61 THEN 'Chefe da Guarda do Caminho Secreto'
 WHEN id BETWEEN 62 AND 87 THEN 'Mercador Misterioso'
 WHEN id=96 THEN 'Rei Demônio das Mil Faces'
 WHEN id=97 THEN 'Mercador Ferido'
 WHEN id=98 THEN 'Fada do Bosque de Bambu'
 WHEN id=99 THEN 'Dança Furiosa das Borboletas'
 WHEN id=100 THEN 'Gigante Kaos'
 ELSE name END,
on_service_text = CASE
 WHEN id=97 THEN 'Ai... Está doendo muito...'
 WHEN id=98 THEN 'Estou de guarda aqui há muito, muito tempo.'
 WHEN id=100 THEN '(O gigante olha para você com uma expressão hostil.)'
 ELSE on_service_text END
WHERE id IN (50,51,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,85,86,87,96,97,98,99,100);