-- PT-BR translation batch 05: title collection, login and interface achievements.
-- Preserve IDs, thresholds, requirement relations, reward amounts and enable flags.
update data.data_tbl_achievement as achievement
set
    name = translated.name,
    description = translated.description,
    detail = translated.detail
from (
    values
        (1048, 'Título de Destaque', 'Obtenha 5 títulos diferentes', null::text),
        (1049, 'Colecionador de Títulos', 'Obtenha 10 títulos diferentes', null::text),
        (1050, 'Mestre dos Títulos', 'Obtenha 15 títulos diferentes', null::text),
        (1051, 'Presença Frequente', 'Faça login no jogo durante 8 dias', null::text),
        (1052, 'Presença Constante', 'Faça login no jogo durante 28 dias', null::text),
        (1053, 'Sempre Presente', 'Faça login no jogo durante 88 dias', null::text),
        (1054, 'Veterano Conectado', 'Faça login no jogo durante 218 dias', null::text),
        (1055, 'Mochila Organizada', 'Abra a interface da mochila pelo menos uma vez', null::text),
        (1056, 'Banco Seguro', 'Abra a interface do armazém pelo menos uma vez', null::text)
) as translated(id, name, description, detail)
where achievement.id = translated.id;
