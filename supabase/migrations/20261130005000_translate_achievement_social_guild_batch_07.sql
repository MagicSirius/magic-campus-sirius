-- PT-BR translation batch 07: friends, guilds, marriage and social reputation.
-- Preserve IDs, thresholds, requirement relations, rewards, flags and availability.
update data.data_tbl_achievement as achievement
set
    name = translated.name,
    description = translated.description,
    detail = translated.detail
from (
    values
        (3001, 'Novas Amizades', 'Adicione pelo menos 1 amigo', null::text),
        (3002, 'Amizades pelo Mundo', 'Tenha 80 amigos', null::text),
        (3003, 'Primeiro Aprendiz', 'Tenha pelo menos 1 discípulo', null::text),
        (3004, 'Mestre de Muitos', 'Tenha 30 discípulos', null::text),
        (3005, 'União de Ideais', 'Entre em uma guilda com sucesso', null::text),
        (3006, 'Membro Dedicado', 'Alcance 100.000 pontos de contribuição na guilda', null::text),
        (3007, 'Membro Exemplar', 'Alcance 1.000.000 de pontos de contribuição na guilda', null::text),
        (3008, 'Ídolo da Guilda', 'Alcance 10.000.000 de pontos de contribuição na guilda', null::text),
        (3009, 'Generosidade com a Guilda', 'Doe 1 material especial para a guilda', null::text),
        (3010, 'Contribuição à Guilda', 'Doe 50 materiais especiais para a guilda', null::text),
        (3011, 'Pilar da Guilda', 'Doe 100 materiais especiais para a guilda', null::text),
        (3012, 'Tarefas da Guilda', 'Conclua 1 rodada de missões da guilda', null::text),
        (3013, 'Dever com a Guilda', 'Conclua 7 rodadas de missões da guilda', null::text),
        (3014, 'Responsabilidade com a Guilda', 'Conclua 30 rodadas de missões da guilda', null::text),
        (3015, 'Presença Diária', 'Conclua 1 missão diária de presença da guilda', null::text),
        (3016, 'Relatório Diário', 'Conclua 50 missões diárias de presença da guilda', null::text),
        (3017, 'Presença Constante', 'Conclua 200 missões diárias de presença da guilda', null::text),
        (3018, 'Presença Impecável', 'Conclua 400 missões diárias de presença da guilda', null::text),
        (3019, 'Treinamento Físico', 'Derrote 1 Emissário de Treinamento da Guilda', null::text),
        (3020, 'Corpo Fortalecido', 'Derrote 100 Emissários de Treinamento da Guilda', null::text),
        (3021, 'Felicidade Simples', 'Realize 1 casamento comum', null::text),
        (3022, 'Casamento Nobre', 'Realize 1 casamento de luxo', null::text),
        (3023, 'Grande Celebração', 'Realize 1 casamento suntuoso', null::text),
        (3024, 'Especialista em Confrontos', 'Alcance 10.000 pontos de mérito de combate', null::text),
        (3025, 'Combate Constante', 'Alcance 30.000 pontos de mérito de combate', null::text),
        (3026, 'Inimigo Temido', 'Alcance 100.000 pontos de mérito de combate', null::text),
        (3027, 'Deus Supremo da Guerra', 'Alcance 200.000 pontos de mérito de combate', null::text),
        (3028, 'Aprendiz de Fora da Lei', 'Alcance 10 pontos de PK', null::text),
        (3029, 'Bandido Conhecido', 'Alcance 25 pontos de PK', null::text),
        (3030, 'Vida de Crimes', 'Alcance 100 pontos de PK', null::text),
        (3031, 'Crimes Sem Limites', 'Alcance 200 pontos de PK', null::text),
        (3032, 'Um Pouco de Fama', 'Alcance 500 pontos de popularidade', null::text),
        (3033, 'Conhecido por Todos', 'Alcance 2.000 pontos de popularidade', null::text),
        (3034, 'Brilho Estelar', 'Alcance 5.000 pontos de popularidade', null::text),
        (3035, 'Estrela Famosa', 'Alcance 10.000 pontos de popularidade', null::text),
        (3036, 'Pessoa de Bem', 'Alcance 500 pontos de reputação', null::text),
        (3037, 'Benfeitor Reconhecido', 'Alcance 2.000 pontos de reputação', null::text),
        (3038, 'Benfeitor Renomado', 'Alcance 5.000 pontos de reputação', null::text),
        (3039, 'Especialista em Caridade', 'Alcance 10.000 pontos de reputação', null::text),
        (3040, 'Uma Nova Identidade', 'Use um Cartão de Mudança de Nome uma vez', null::text),
        (6029, 'Três Casamentos', 'Realize 3 casamentos', null::text),
        (6033, 'Casamento Grandioso', 'Convide 15 amigos diferentes para uma cerimônia de casamento', null::text)
) as translated(id, name, description, detail)
where achievement.id = translated.id;
