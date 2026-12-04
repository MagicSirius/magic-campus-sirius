
CREATE TABLE IF NOT EXISTS data.shop_names_pt_br_backup_20261201 (
  id integer PRIMARY KEY,
  name text NOT NULL
);

INSERT INTO data.shop_names_pt_br_backup_20261201 (id, name)
SELECT id, name
FROM data.data_tbl_shop
WHERE id IN (35,36,65,66,67,70,81,88,89)
ON CONFLICT (id) DO NOTHING;

UPDATE data.data_tbl_shop
SET name = CASE id
  WHEN 35 THEN 'Pergaminhos da Loja'
  WHEN 36 THEN 'Gemas da Loja'
  WHEN 65 THEN 'Tesouros da Loja'
  WHEN 66 THEN 'Materiais da Loja'
  WHEN 67 THEN 'Mascotes da Loja'
  WHEN 70 THEN 'Pontos da Loja'
  WHEN 81 THEN 'Livraria da Loja'
  WHEN 88 THEN 'Trajes da Loja'
  WHEN 89 THEN 'Montarias Voadoras da Loja'
  ELSE name
END
WHERE id IN (35,36,65,66,67,70,81,88,89);
