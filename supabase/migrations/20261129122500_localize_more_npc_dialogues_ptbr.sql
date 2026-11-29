-- Lote 5: falas e nomes adicionais de NPCs para pt-BR.
-- Somente campos de apresentação; IDs, scripts, recursos e posições não são modificados.

UPDATE data.data_tbl_npc
SET name = CASE id
    WHEN 387 THEN 'Árvore dos Desejos'
    WHEN 1120 THEN 'Portal da Torre de Supressão Demoníaca'
    WHEN 1121 THEN 'Recompensa da Torre de Supressão Demoníaca'
    WHEN 2477 THEN 'Abalo'
    WHEN 2478 THEN 'Incrustação'
    WHEN 48 THEN 'Ancião de Quangu'
    WHEN 41 THEN 'Mercador de Itens'
    WHEN 43 THEN 'Mercador de Itens'
    WHEN 45 THEN 'Mercador de Itens'
    ELSE name
END,
on_service_text = CASE id
    WHEN 387 THEN 'Esta roseira cresceu e agora está florescendo.'
    WHEN 1120 THEN 'A Torre de Supressão Demoníaca é apenas uma lenda!'
    WHEN 1121 THEN 'A Torre de Supressão Demoníaca é apenas uma lenda!'
    WHEN 2477 THEN 'Parece que está faltando alguma coisa nesta estela.'
    WHEN 2478 THEN 'Parece que está faltando alguma coisa nesta estela.'
    WHEN 48 THEN 'As missões em sequência incluem encontrar pessoas, capturar mascotes, derrotar monstros e procurar itens.'
    WHEN 41 THEN 'Ha ha! Meus negócios estão cada vez melhores. A loja acabou de receber uma nova remessa de mercadorias, vendidas apenas por prata e a preços muito baixos. O estoque é limitado; depois que você deixar esta vila, não encontrará outra loja com essas ofertas!'
    WHEN 43 THEN 'Ha ha! Meus negócios estão cada vez melhores. A loja acabou de receber uma nova remessa de mercadorias, vendidas apenas por prata e a preços muito baixos. O estoque é limitado; depois que você deixar esta vila, não encontrará outra loja com essas ofertas!'
    WHEN 45 THEN 'Ha ha! Meus negócios estão cada vez melhores. A loja acabou de receber uma nova remessa de mercadorias, vendidas apenas por prata e a preços muito baixos. O estoque é limitado; depois que você deixar esta vila, não encontrará outra loja com essas ofertas!'
    ELSE on_service_text
END
WHERE id IN (41, 43, 45, 48, 387, 1120, 1121, 2477, 2478);
