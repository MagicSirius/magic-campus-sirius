-- PT-BR translation batch 04: training attributes and currency achievements.
-- Preserve IDs, thresholds, requirement relations, reward amounts, enable flags and reward metadata.
update data.data_tbl_achievement as achievement
set
    name = translated.name,
    description = translated.description,
    detail = translated.detail,
    "desc" = translated.reward_description
from (
    values
        (1009, 'Aprimoramento de Atributos', 'Aprenda o treinamento básico de um dos 4 atributos', 'Defesa física, defesa mágica, vida e velocidade.', null::text),
        (1010, 'Corpo de Ferro', 'Eleve a defesa física básica ao nível 5', null::text, null::text),
        (1011, 'Mestre da Magia', 'Eleve a defesa mágica básica ao nível 5', null::text, null::text),
        (1012, 'Vitalidade Infinita', 'Eleve a vida básica ao nível 5', null::text, null::text),
        (1013, 'Velocidade Sônica', 'Eleve a velocidade básica ao nível 5', null::text, null::text),
        (1014, 'Treinamento Contínuo', 'Eleve qualquer um dos atributos básicos ao nível 8', 'Defesa física, defesa mágica, vida e velocidade.', null::text),
        (1015, 'Atributos Extraordinários', 'Eleve os 4 atributos básicos ao nível 10', 'Defesa física, defesa mágica, vida e velocidade.', 'Recompensa: Insígnia da Experiência.'),
        (1016, 'Poder Sobrenatural', 'Eleve todas as habilidades de treinamento ao nível 10', null::text, null::text),
        (1017, 'Carteira Recheada', 'Tenha 8.888 notas de prata', null::text, null::text),
        (1018, 'Bolso Transbordando', 'Tenha 888.888 notas de prata', null::text, null::text),
        (1019, 'Grande Milionário', 'Tenha 888.888.888 notas de prata', null::text, null::text),
        (1020, 'Deus da Fortuna', 'Tenha 28.888 notas de ouro', null::text, null::text),
        (1021, 'Riqueza de Prestígio', 'Gaste mais de 8.888 ouros/notas de ouro em uma única compra na Shop', null::text, 'Recompensa: título Magnata.'),
        (1022, 'Pobreza Extrema', 'Esteja acima do nível 60 e tenha saldo zero em todas as moedas', null::text, null::text)
) as translated(id, name, description, detail, reward_description)
where achievement.id = translated.id;
