-- Lote 4: localização inicial de nomes e falas de NPCs para pt-BR.
-- Atualiza somente os campos textuais; IDs, mapas, posições, scripts e recursos permanecem intactos.

UPDATE data.data_tbl_npc
SET name = CASE id
    WHEN 2 THEN 'Morte'
    WHEN 4 THEN 'Procurador de Água'
    WHEN 5 THEN 'Demônio Mascarado'
    WHEN 6 THEN 'Senhor das Serpentes'
    WHEN 9 THEN 'Metal Raro'
    WHEN 10 THEN 'Pele de Fera'
    WHEN 12 THEN 'Mensageiro do Clã dos Dragões'
    WHEN 21 THEN 'Cogumelo Fresco'
    WHEN 27 THEN 'Frutas Frescas'
    ELSE name
END,
on_service_text = CASE id
    WHEN 2 THEN 'Eu lhe concedo mais três minutos de vida; nem assim você conseguirá viver por cinco!'
    WHEN 4 THEN 'Estou investigando as causas da escassez de água.'
    WHEN 5 THEN 'Você já assistiu a Silent Hill?'
    WHEN 6 THEN 'Neste território, quem manda sou eu!'
    WHEN 12 THEN 'Reúna as sete Esferas do Dragão e venha falar comigo para trocá-las por um pacote misterioso! O(∩_∩)O'
    WHEN 21 THEN 'Que cogumelo enorme! (Ouvi dizer que o restaurante Ouyang, na Cidade de Dongxuan, está comprando cogumelos!)'
    WHEN 27 THEN 'Frutas fresquinhas! (Ouvi dizer que o restaurante Ouyang, na Cidade de Dongxuan, está comprando frutas!)'
    ELSE on_service_text
END
WHERE id IN (2, 4, 5, 6, 9, 10, 12, 21, 27);
