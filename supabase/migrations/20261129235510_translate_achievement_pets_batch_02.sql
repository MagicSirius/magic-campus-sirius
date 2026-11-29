-- PT-BR translation batch 02: pet collection and progression achievements.
-- Preserve IDs, thresholds, rewards, flags, and requirement type/relations.
update data.data_tbl_achievement as achievement
set
    name = translated.name,
    description = translated.description,
    detail = translated.detail
from (
    values
        (2001, 'Colecionador de Mascotes', 'Possua 30 espécies diferentes de mascotes', 'Para contar, o mascote precisa estar bloqueado.'),
        (2002, 'Parque dos Dragões', 'Possua 10 espécies diferentes de mascotes do tipo Dragão', 'Para contar, o mascote precisa estar bloqueado.'),
        (2003, 'Exército Mecânico', 'Possua 10 espécies diferentes de mascotes do tipo Máquina', 'Para contar, o mascote precisa estar bloqueado.'),
        (2004, 'Companhia Humana', 'Possua 15 espécies diferentes de mascotes do tipo Humano', 'Para contar, o mascote precisa estar bloqueado.'),
        (2005, 'Fúria das Feras', 'Possua 15 espécies diferentes de mascotes do tipo Fera', 'Para contar, o mascote precisa estar bloqueado.'),
        (2006, 'Floresta Viva', 'Possua 15 espécies diferentes de mascotes do tipo Planta', 'Para contar, o mascote precisa estar bloqueado.'),
        (2007, 'Festival das Sombras', 'Possua 15 espécies diferentes de mascotes do tipo Demônio', 'Para contar, o mascote precisa estar bloqueado.'),
        (2008, 'Arco-Íris de Mascotes', 'Tenha ao mesmo tempo 5 mascotes de qualidades diferentes', 'Para contar, os mascotes precisam estar bloqueados.'),
        (2009, 'Diversidade de Cores', 'Possua mascotes dos 6 tipos, com 5 qualidades diferentes em cada tipo', 'Para contar, os mascotes precisam estar bloqueados.'),
        (2010, 'Brilho Lendário', 'Possua 1 mascote de qualidade laranja', 'Para contar, o mascote precisa estar bloqueado.'),
        (2011, 'Companheiro Divino', 'Possua 1 mascote divino de qualidade laranja', 'Para contar, o mascote precisa estar bloqueado.'),
        (2012, 'A Força dos Seis Deuses', 'Possua 6 mascotes divinos de qualidade laranja, um de cada tipo', 'Tipos: Dragão, Máquina, Humano, Fera, Planta e Demônio.'),
        (2013, 'Proteção Sagrada', 'Possua todos os mascotes da lista desta conquista', null::text),
        (2014, 'Galo de Sete Estrelas', 'Possua 1 mascote Galo de Sete Estrelas de qualidade laranja', 'Para contar, o mascote precisa estar bloqueado.'),
        (2015, 'Único e Incomparável', 'Possua 1 mascote roxo com o maior multiplicador de qualidade (2,0)', null::text),
        (2016, 'Primeira Captura', 'Capture 1 mascote com sucesso', null::text)
) as translated(id, name, description, detail)
where achievement.id = translated.id;

update data.data_tbl_achievement_require as requirement
set name = translated.name
from (
    values
        (59, 'Quantidade de mascotes'),
        (60, 'Mascotes do tipo Dragão'),
        (61, 'Mascotes do tipo Máquina'),
        (62, 'Mascotes do tipo Humano'),
        (63, 'Mascotes do tipo Fera'),
        (64, 'Mascotes do tipo Planta'),
        (65, 'Mascotes do tipo Demônio'),
        (307, 'Y Tá MM'),
        (308, 'Tiểu Lương Tử'),
        (309, 'Kim Hổ'),
        (310, 'Kim Ngưu'),
        (311, 'Dứa Mật'),
        (312, 'Nhím Xanh'),
        (313, 'Tinh Linh Hộ Thú'),
        (314, 'Momo'),
        (315, 'Hoàng Tử Thiên Sứ'),
        (316, 'Thiên Sứ Mít Ướt'),
        (317, 'Công Chúa Ác Ma'),
        (318, 'Đinh Long'),
        (319, 'Thần Long Viễn Cổ'),
        (343, 'Thỏ Baby')
) as translated(id, name)
where requirement.id = translated.id;
