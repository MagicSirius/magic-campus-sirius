-- PT-BR translation batch 06: pet equipment, growth, aptitude, skills and slots.
-- Preserve IDs, thresholds, requirement relations, reward amounts and enable flags.
update data.data_tbl_achievement as achievement
set
    name = translated.name,
    description = translated.description,
    detail = translated.detail,
    "desc" = translated.reward_description
from (
    values
        (2018, 'Equipamento Básico', 'Equipe um mascote com peças de equipamento de qualidade branca', 'Chifre, Colar, Sino, Asas, Armadura, Ombreiras, Atributo I e Atributo II.', null::text),
        (2019, 'Uniforme Verde', 'Equipe um mascote com todas as peças de qualidade verde', 'Chifre, Colar, Sino, Asas, Armadura, Ombreiras, Atributo I e Atributo II.', 'Recompensa: Insígnia da Infantaria.'),
        (2020, 'Armadura Azul', 'Equipe um mascote com todas as peças de qualidade azul', 'Chifre, Colar, Sino, Asas, Armadura, Ombreiras, Atributo I e Atributo II.', null::text),
        (2021, 'Equipamento Violeta', 'Equipe um mascote com todas as peças de qualidade roxa', 'Chifre, Colar, Sino, Asas, Armadura, Ombreiras, Atributo I e Atributo II.', null::text),
        (2022, 'Treinamento Avançado de Mascotes', 'Possua um mascote divino de nível 40 ou superior', null::text, null::text),
        (2023, 'Treinamento Profissional de Mascotes', 'Possua um mascote divino de nível 80 ou superior', null::text, null::text),
        (2024, 'Especialista em Treinamento de Mascotes', 'Possua um mascote divino de nível 140 ou superior', null::text, null::text),
        (2025, 'Aptidão Extraordinária', 'Possua um mascote de nível 80 ou superior com 1 aptidão básica no valor máximo', null::text, null::text),
        (2026, 'Aptidão Inigualável', 'Possua um mascote de nível 80 ou superior com 2 aptidões básicas no valor máximo', null::text, null::text),
        (2027, 'Três Aptidões Perfeitas', 'Possua um mascote de nível 80 ou superior com 3 aptidões básicas no valor máximo', null::text, null::text),
        (2028, 'Quatro Caminhos de Evolução', 'Possua um mascote de nível 80 ou superior com 4 aptidões básicas no valor máximo', null::text, null::text),
        (2029, 'Aptidão Suprema', 'Possua um mascote de nível 80 ou superior com 5 aptidões básicas no valor máximo', null::text, null::text),
        (2030, 'Cinco Técnicas de Defesa', 'Possua um mascote de nível 80 ou superior com 5 habilidades', null::text, null::text),
        (2031, 'Mestre das Dez Habilidades', 'Possua um mascote de nível 80 ou superior com 10 habilidades', null::text, null::text),
        (2033, 'Primeiro Espaço', 'Desbloqueie o primeiro espaço de mascote', null::text, null::text),
        (2034, 'Especialista em Mascotes', 'Desbloqueie 30 espaços de mascote', null::text, null::text),
        (2035, 'Negócio Arriscado', 'Compre um mascote verde com o Mercador Misterioso', null::text, null::text),
        (2036, 'Negócio Justo', 'Compre um mascote azul com o Mercador Misterioso', null::text, null::text),
        (2037, 'Lucro do Mercador', 'Compre um mascote roxo com o Mercador Misterioso', null::text, null::text)
) as translated(id, name, description, detail, reward_description)
where achievement.id = translated.id;
