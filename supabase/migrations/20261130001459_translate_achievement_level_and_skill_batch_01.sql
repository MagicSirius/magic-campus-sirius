-- PT-BR translation batch 01: level and core-skill achievements.
-- Preserve all IDs, thresholds, rewards, enable flags and requirement relations.
update data.data_tbl_achievement as achievement
set
    name = translated.name,
    description = translated.description,
    detail = translated.detail,
    "desc" = translated.reward_description
from (
    values
        (1001, 'Primeiros Passos', 'O personagem alcança o nível 10', null::text, null::text),
        (1002, 'Talento em Ascensão', 'O personagem alcança o nível 50', null::text, null::text),
        (1003, 'Sucesso Consagrado', 'O personagem alcança o nível 100', null::text, null::text),
        (1004, 'Fama Mundial', 'O personagem alcança o nível 140', null::text, null::text),
        (1005, 'Conhecimento de Habilidades', 'Eleve uma habilidade principal ao nível 2', null::text, null::text),
        (1006, 'Mestre das Habilidades', 'Eleve 3 habilidades principais ao nível 5', null::text, null::text),
        (1007, 'Perito em Habilidades', 'Eleve 5 habilidades principais ao nível 9', null::text, null::text),
        (1008, 'Grão-Mestre', 'Eleve todas as habilidades de família ao nível 10', null::text, 'Ao concluir a conquista, receba 2 Frutos da Alma Estelar.')
) as translated(id, name, description, detail, reward_description)
where achievement.id = translated.id;
