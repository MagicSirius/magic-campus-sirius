-- Localização dos materiais PRS. Somente campos textuais.
UPDATE data.data_tbl_item_template AS t
SET name = v.name, description = v.description,
    info = CASE WHEN t.id = 6980 THEN 'Use no painel Alma Verdadeira do Mascote.' ELSE t.info END
FROM (VALUES
  (5303, 'Alma do Espantalho', 'Ativa a forma Espantalho Alegre por 7 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (5304, 'Alma do Coelho Peter', 'Ativa a forma Coelho Peter por 15 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (5305, 'Alma de Kagemusha', 'Ativa a forma Kagemusha por 15 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (5342, 'Alma do Guarda Imperial', 'Ativa a forma Guarda Imperial por 15 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (5351, 'Fragmento de Pasar', 'Reúna 30 fragmentos para ativar a forma Pasar Alado por 30 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (6187, 'Alma Verdadeira de Cute Perdido', 'Ativa a forma Cute Perdido por 15 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (6201, 'Cute Perdido (7 dias)', 'Ativa a forma Cute Perdido por 7 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (6196, 'Alma de Himegami Aisa', 'Ativa a forma Himegami Aisa por 7 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (6295, 'Himegami Aisa (15 dias)', 'Ativa a forma Himegami Aisa por 15 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (6527, 'Thumbelina (7 dias)', 'Ativa a forma Thumbelina por 7 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (6528, 'Alma Verdadeira do Espírito (7 dias)', 'Ativa a forma Espírito por 7 dias. Use no sistema Alma Verdadeira do Mascote.'),
  (6980, 'Thumbelina (15 dias)', 'Ativa a forma Thumbelina por 15 dias. Use no sistema Alma Verdadeira do Mascote.')
) AS v(id, name, description)
WHERE t.id = v.id;
