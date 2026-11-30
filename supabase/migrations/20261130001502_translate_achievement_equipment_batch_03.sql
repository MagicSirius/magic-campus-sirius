-- PT-BR translation batch 03: equipment, fashion and combat-stat achievements.
-- Preserve IDs, requirement relations, thresholds, reward amounts, enable flags and reward metadata.
update data.data_tbl_achievement as achievement
set
    name = translated.name,
    description = translated.description,
    detail = translated.detail,
    "desc" = translated.reward_description
from (
    values
        (1023, 'Estilo em Destaque', 'Equipe 1 peça de roupa ou acessório de moda', null::text, null::text),
        (1025, 'Poder Semidivino', 'Equipe 3 artefatos secundários', null::text, null::text),
        (1026, 'Livre para Voar', 'Equipe 1 item de voo', null::text, null::text),
        (1027, 'Sonho Persa', 'Equipe o item de voo Tapete Mágico', null::text, null::text),
        (1029, 'Equipamento de Elite', 'Equipe pelo menos 5 peças de equipamento de qualidade verde', null::text, null::text),
        (1030, 'Equipamento Refinado', 'Equipe pelo menos 5 peças de equipamento de qualidade azul', null::text, null::text),
        (1031, 'Equipamento Épico', 'Equipe pelo menos 5 peças de equipamento de qualidade roxa', null::text, null::text),
        (1032, 'Equipamento Lendário', 'Equipe pelo menos 5 peças de equipamento de qualidade laranja', null::text, 'Recompensa: Insígnia da Sabedoria.'),
        (1033, 'Visual Impressionante', 'Equipe 1 peça de equipamento laranja com assinatura', null::text, null::text),
        (1034, 'Brilho das Estrelas', 'Equipe um conjunto completo de equipamentos Estrela Brilhante de qualidade laranja', null::text, null::text),
        (1035, 'Combatente Dourado', 'Equipe um conjunto completo de equipamentos Excelentes de qualidade laranja', null::text, 'Recompensa: Insígnia do Avanço.'),
        (1036, 'Ícone da Moda', 'Ative os 3 conjuntos: Descolado, Casal e Natal', null::text, null::text),
        (1037, 'Ferreiro Talentoso', 'Crie 1 peça de equipamento de qualidade Excelente, Épica ou superior', null::text, null::text),
        (1038, 'Mãos Habilidosas', 'Altere o elemento de 1 peça de equipamento de qualidade Excelente, Épica ou superior', null::text, null::text),
        (1039, 'Despertar da Constelação', 'Desbloqueie a alma de 1 conjunto de equipamentos de qualidade roxa Excelente ou superior', null::text, null::text),
        (1040, 'Gemas Brilhantes', 'Tenha pelo menos 1 Gema Perfeita incrustada em cada equipamento', null::text, null::text),
        (1041, 'Tesouro Reluzente', 'Tenha um total de 130 Gemas Perfeitas incrustadas nos equipamentos', null::text, null::text),
        (1042, 'Reciclagem de Luxo', 'Desmonte 1 peça de equipamento laranja', null::text, null::text),
        (1043, 'Golpe Devastador', 'Cause mais de 200.000 de dano físico em um único golpe', 'Os buffs ativos do personagem também contam.', null::text),
        (1044, 'Poder Mágico Ilimitado', 'Cause mais de 200.000 de dano mágico em um único golpe', 'Os buffs ativos do personagem também contam.', null::text),
        (1045, 'Imunidade Física', 'Alcance 40.000 de defesa física com o personagem', 'Os buffs ativos do personagem também contam.', null::text),
        (1046, 'Imunidade Mágica', 'Alcance 40.000 de defesa mágica com o personagem', 'Os buffs ativos do personagem também contam.', null::text),
        (1047, 'Velocidade Meteórica', 'Alcance 15.000 pontos de velocidade com o personagem', 'Os buffs ativos do personagem também contam.', null::text)
) as translated(id, name, description, detail, reward_description)
where achievement.id = translated.id;
