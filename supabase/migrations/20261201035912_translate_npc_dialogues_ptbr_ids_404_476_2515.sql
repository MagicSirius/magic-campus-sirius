UPDATE data.data_tbl_npc
SET on_service_text = CASE
 WHEN id=404 THEN 'Quer ir à arena? A arena é um lugar onde os membros podem aprender uns com os outros. Antes de entrar, ajuste seus equipamentos e leve alguns medicamentos caso se machuque. Tenha cuidado: ataques excessivamente fortes podem resultar em punição.'
 WHEN id=476 THEN 'A vida de todos no Continente Wuyou está intimamente ligada a Xuelian. Seu nome significa flor de lótus que desabrocha na neve e combina perfeitamente com a princesa. Ela enfrenta todas as calamidades com a firmeza de uma deusa. Seu poder espiritual nos trouxe a liberdade.'
 WHEN id=2515 THEN 'Dongxuan é meu lar, e Bối Tư é a pessoa mais grandiosa!'
 ELSE on_service_text END
WHERE id IN (404,476,2515);