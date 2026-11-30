-- PT-BR translation batch 08: PvP, combat, boss and dungeon achievements.
-- Preserve IDs, thresholds, requirement relations, rewards, flags and availability.
update data.data_tbl_achievement as achievement
set
    name = translated.name,
    description = translated.description,
    detail = translated.detail
from (
    values
        (4001, 'Primeira Vitória na Arena', 'Vença 5 partidas na Arena de Gladiadores', null::text),
        (4002, 'Espírito de Combate', 'Vença 50 partidas na Arena de Gladiadores', null::text),
        (4003, 'Grande Triunfo', 'Vença 500 partidas na Arena de Gladiadores', null::text),
        (4004, 'Retorno Triunfante', 'Vença 1.000 partidas na Arena de Gladiadores', null::text),
        (4005, 'Iniciação na Arena', 'Participe de 1 partida na Arena de Gladiadores', null::text),
        (4006, 'Gladiador Amador', 'Participe de 5 partidas na Arena de Gladiadores', null::text),
        (4007, 'Gladiador Profissional', 'Participe de 10 partidas na Arena de Gladiadores', null::text),
        (4008, 'Lutador em Ascensão', 'Derrote 10 adversários em qualquer evento competitivo', 'Os eventos incluem arenas competitivas e batalhas entre servidores.'),
        (4009, 'Lutador Renomado', 'Derrote 50 adversários em qualquer evento competitivo', 'Os eventos incluem arenas competitivas e batalhas entre servidores.'),
        (4010, 'Lutador Implacável', 'Derrote 100 adversários em qualquer evento competitivo', 'Os eventos incluem arenas competitivas e batalhas entre servidores.'),
        (4011, 'Primeiro Contato com os Espinhos', 'Use o Espinho de Aquiles para atacar uma vez', null::text),
        (4012, 'Especialista em Espinhos', 'Derrote 10 adversários na Arena de Aquiles', 'Desafios perdidos não contam para a conquista.'),
        (4013, 'Mestre dos Espinhos', 'Derrote 100 adversários na Arena de Aquiles', 'Desafios perdidos não contam para a conquista.'),
        (4014, 'Derrota na Arena', 'Seja derrotado uma vez na Arena de Aquiles', null::text),
        (4015, 'Derrotas Consecutivas', 'Seja derrotado 10 vezes na Arena de Aquiles', null::text),
        (4016, 'Arena da Conquista', 'Vença uma partida na Arena do Tesouro', null::text),
        (4017, 'Sorte na Caça ao Tesouro', 'Obtenha um mascote roxo ou um equipamento laranja na Arena do Tesouro', null::text),
        (4018, 'Vitória Perfeita', 'Vença uma partida na arena ao obter 100 pontos nos dados', null::text),
        (4019, 'Caçador de Clãs', 'Na arena, derrote jogadores de 5 clãs diferentes que tenham nível superior ao seu', null::text),
        (4020, 'Espírito Indomável I', 'Obtenha o Espírito Indomável de nível 1', null::text),
        (4021, 'Espírito Indomável II', 'Obtenha o Espírito Indomável de nível 2', null::text),
        (4022, 'Espírito Indomável III', 'Obtenha o Espírito Indomável de nível 3', null::text),
        (4023, 'Espírito Indomável IV', 'Obtenha o Espírito Indomável de nível 4', null::text),
        (4024, 'Espírito Destemido I', 'Obtenha o Espírito Destemido de nível 1', null::text),
        (4025, 'Espírito Destemido II', 'Obtenha o Espírito Destemido de nível 2', null::text),
        (4026, 'Espírito Destemido III', 'Obtenha o Espírito Destemido de nível 3', null::text),
        (4027, 'Espírito Dominador I', 'Obtenha o Espírito Dominador de nível 1', null::text),
        (4028, 'Espírito Dominador II', 'Obtenha o Espírito Dominador de nível 2', null::text),
        (4029, 'Espírito Dominador III', 'Obtenha o Espírito Dominador de nível 3', null::text),
        (4030, 'Espírito de Bravura I', 'Obtenha o Espírito de Bravura de nível 1', null::text),
        (4031, 'Espírito de Bravura II', 'Obtenha o Espírito de Bravura de nível 2', null::text),
        (4032, 'Espírito de Bravura III', 'Obtenha o Espírito de Bravura de nível 3', null::text),
        (4033, 'Procurado', 'Acumule pontos de PK até que seu nome fique laranja', null::text),
        (4034, 'Aura Assassina', 'Acumule pontos de PK até que seu nome fique vermelho', null::text),
        (4035, 'Primeira Vitória em Batalha', 'Vença sua primeira batalha', null::text),
        (4036, 'Dez Vitórias em Batalha', 'Vença 10 batalhas', null::text),
        (4037, 'Cem Vitórias em Batalha', 'Vença 100 batalhas', null::text),
        (4038, 'Mil Vitórias em Batalha', 'Vença 1.000 batalhas', null::text),
        (4039, 'Dez Mil Vitórias em Batalha', 'Vença 10.000 batalhas', null::text),
        (5001, 'Derrote o Deus Maligno', 'Derrote o Deus Maligno', null::text),
        (5002, 'Derrube o Deus da Morte', 'Derrote o Deus da Morte', null::text),
        (5003, 'Batalha Mortal', 'Derrote o Deus da Guerra', null::text),
        (5004, 'Conflito entre Deuses e Demônios', 'Derrote o Deus Demônio', null::text),
        (5005, 'Derrote as Quatro Divindades', 'Derrote as quatro divindades', null::text),
        (5006, 'Quebre a Rocha', 'Derrote o Demônio de Pedra', null::text),
        (5007, 'Esmague a Erva Maligna', 'Derrote o Espírito das Cem Ervas', null::text),
        (5008, 'Destrua o Machado', 'Derrote o Demônio do Machado', null::text),
        (5009, 'Campanha contra a Corrupção', 'Derrote o Demônio da Guerra', null::text),
        (5010, 'Derrote os Quatro Demônios', 'Derrote os quatro demônios', null::text),
        (5011, 'Derrube o Deus Maléfico', 'Derrote o Deus Maléfico', null::text),
        (5012, 'Enfrente o Rei Demônio', 'Derrote o Rei dos Fantasmas', null::text),
        (5013, 'Supere Todas as Ameaças', 'Derrote as quatro divindades, os quatro demônios e o Deus Maléfico', null::text),
        (5014, 'Punição ao Rei', 'Derrote o Rei Asura', null::text),
        (5015, 'O Rei Oculto', 'Derrote Solomon', null::text),
        (5016, 'Planeta Azul', 'Derrote Avatar', null::text),
        (5017, 'A Queda dos Deuses e Demônios', 'Derrote todos os chefes listados nesta conquista', null::text),
        (5018, 'Cenário Imortal Verdejante', 'Conclua a masmorra Reino dos Imortais', null::text),
        (5019, 'Lenda do Tesouro do Deserto', 'Conclua a masmorra Tesouro do Grande Deserto', null::text),
        (5020, 'A Ira dos Lobos', 'Conclua a masmorra Retorno à Toca dos Lobos', 'Você precisa liderar o grupo e concluir a masmorra.'),
        (5021, 'Desbravador da Torre', 'Conclua 20 andares no modo normal da Torre da Ilusão', null::text),
        (5022, 'Guerreiro da Ilusão', 'Conclua 50 andares no modo normal da Torre da Ilusão', null::text),
        (5023, 'Desafio da Torre', 'Conclua 100 andares no modo normal da Torre da Ilusão', null::text),
        (5024, 'Talento para Superar a Torre', 'Conclua 150 andares no modo normal da Torre da Ilusão', null::text),
        (5025, 'Conquistador do Topo', 'Conclua 180 andares no modo normal da Torre da Ilusão', null::text),
        (5026, 'Caçador de Ladrões', 'Conclua uma missão de Caça aos Ladrões', null::text),
        (5027, 'Treinamento de Mascotes', 'Conclua uma missão de treinamento de mascotes', null::text),
        (5028, 'Jornada de Aperfeiçoamento', 'Conclua uma missão de cultivo', null::text)
) as translated(id, name, description, detail)
where achievement.id = translated.id;


-- Translate reward-description metadata without changing reward IDs or quantities.
update data.data_tbl_achievement
set "desc" = case id
    when 4004 then 'Ao concluir a conquista, receba 2 Frutos da Alma Estelar.'
    when 4013 then 'Recompensa: título Disco Sugador de Sangue.'
    else "desc"
end
where id in (4004, 4013);
