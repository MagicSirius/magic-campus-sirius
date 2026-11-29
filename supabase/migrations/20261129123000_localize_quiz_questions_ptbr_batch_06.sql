-- Lote 6: tradução das primeiras 20 perguntas do quiz para pt-BR.
-- As alternativas corretas (r) e os IDs são preservados.

UPDATE data.data_tbl_answer AS q
SET t = v.t,
    a = v.a,
    b = v.b,
    c = v.c,
    d = v.d
FROM (VALUES
  (4642, 'Qual banda interpreta a música “The Day You Went Away”?', 'Backstreet boys', 'Boy2men', 'M2M', 'The Beatles'),
  (4641, 'A música “Khóc Cho Người Đi” é interpretada por qual cantor?', 'Đàm Vĩnh Hưng', 'Wanbi Tuấn Anh', 'Cao Thái Sơn', 'Khánh Phương'),
  (4640, 'O Grammy é um prêmio de qual área artística?', 'Música', 'Cinema', 'Dança', 'Pintura'),
  (4639, 'Qual cantora interpreta a música “Mình Yêu Nhau Đi”?', 'Lệ Quyên', 'Bích Phương', 'Đông Nhi', 'Thu Minh'),
  (4638, 'Mai Hồng Ngọc é o nome verdadeiro de qual cantora?', 'Lương Bích Hữu', 'Quách An An', 'Đông Nhi', 'Hồ Ngọc Hà'),
  (4637, 'Qual é a cadeia de montanhas mais antiga da Europa?', 'Scandinavia', 'Pyrenees', 'Uran', 'Caucasus'),
  (4636, 'Em que ano os Estados Unidos e a União Soviética declararam o fim da Guerra Fria?', '1985', '1988', '1989', '1986'),
  (4635, 'Qual das músicas a seguir foi composta pelo músico Trịnh Công Sơn?', 'Lá Vermelha', 'Diễm Xưa', 'A Garota que Abriu Caminho', 'A Nação'),
  (4634, 'Qual banda interpreta a música “Đường Đến Đỉnh Vinh Quang”?', 'Atomega', 'Thuỷ Triều Đỏ', 'Bức Tường', 'Da Vàng'),
  (4633, 'Qual destes instrumentos é considerado o mais antigo?', 'Đàn Nhị (violino tradicional)', 'Violino', 'Đàn Bầu (instrumento de uma corda)', 'Đàn Đá (instrumento de pedra)'),
  (4632, 'Quem venceu e se tornou o ídolo da música vietnamita em 2008?', 'Phạm Trần Thanh Duy', 'Trần Quốc Thiên', 'Đinh Ứng Phi Trường', 'Nguyễn thị Duyên Anh'),
  (4631, 'Em que cidade nasceu o saudoso músico Trịnh Công Sơn?', 'Đắk Lắk', 'Saigon', 'Huế', 'Hanói'),
  (4630, 'Qual é o símbolo mais antigo do prêmio musical MTV?', 'Coroa de louros', 'Girassol', 'Astronauta', 'Aparelho de televisão'),
  (4629, 'Qual estilo musical Ricky Martin costuma interpretar?', 'Jazz', 'Rock', 'R&B', 'Latino'),
  (4628, 'Qual compositor escreveu o hino nacional do Vietnã?', 'Nam Cao', 'Trịnh Công Sơn', 'An Thuyên', 'Văn Cao'),
  (4627, 'Em qual frequência é transmitido o programa de rádio FM “Làng Sóng Xanh”?', '88.7 Mhz', '99.9 Mhz', '115.5 Mhz', '120 Mhz'),
  (4626, 'Qual estilo musical é tradicionalmente conhecido entre os agricultores do sul do Vietnã?', 'Hò (canto tradicional)', 'Chèo (teatro musical tradicional)', 'Ópera', 'Pop'),
  (4625, 'Qual instrumento vietnamita é conhecido como o “violino de uma corda”?', 'Đàn Cò (violino tradicional)', 'Đàn Nhị', 'Đàn Tơ-rưng', 'Piano'),
  (4624, 'Trần Mạnh Tuấn é um músico que toca qual instrumento?', 'Piano', 'Bateria', 'Flauta', 'Saxofone'),
  (4623, 'Qual dos instrumentos a seguir é tradicional do Vietnã?', 'Violino', 'Órgão', 'Đàn Tranh (cítara vietnamita)', 'Piano')
) AS v(id, t, a, b, c, d)
WHERE q.id = v.id;
