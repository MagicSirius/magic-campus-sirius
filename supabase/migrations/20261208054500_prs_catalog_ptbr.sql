-- Localização PRS: somente nomes, sem alterar atributos ou requisitos.
UPDATE data.data_tbl_prs_show AS t SET name = v.name FROM (VALUES
  (1, 'Deusa da Música Rust'),
  (2, 'Deusa da Lua El'),
  (3, 'Deusa da Liberdade Dios'),
  (4, 'Deusa das Chamas Sid'),
  (5, 'Deusa Guerreira L'),
  (6, 'Deusa da Paz Sha'),
  (7, 'Deusa do Amor Sei'),
  (8, 'Deusa da Pureza'),
  (9, 'Deusa da Justiça Cher'),
  (10, 'Rainha Divina Gabriel'),
  (11, 'Espantalho Alegre'),
  (12, 'Coelho Peter'),
  (13, 'Kagemusha'),
  (14, 'Guarda Imperial'),
  (15, 'Pasar Alado'),
  (16, 'Cute Perdido'),
  (17, 'Cute Perdido'),
  (18, 'Himegami Aisa'),
  (19, 'Himegami Aisa (15 dias)'),
  (20, 'Thumbelina'),
  (21, 'Espírito'),
  (22, 'Thumbelina (15 dias)')
) AS v(id,name) WHERE t.id = v.id AND t.name IS DISTINCT FROM v.name;
UPDATE data.data_tbl_prs_chip AS t SET name = v.name FROM (VALUES
  (1, 'Fragmento da Deusa da Música'),
  (2, 'Fragmento da Deusa da Lua'),
  (3, 'Fragmento da Deusa da Liberdade'),
  (4, 'Fragmento da Deusa das Chamas'),
  (5, 'Fragmento da Deusa Guerreira'),
  (6, 'Fragmento da Deusa da Paz'),
  (7, 'Fragmento da Deusa do Amor'),
  (8, 'Fragmento da Deusa da Pureza'),
  (9, 'Fragmento da Deusa da Justiça'),
  (10, 'Fragmento da Rainha Divina Gabriel')
) AS v(id,name) WHERE t.id = v.id AND t.name IS DISTINCT FROM v.name;
