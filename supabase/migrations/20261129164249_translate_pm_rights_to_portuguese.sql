UPDATE data.data_tbl_pm_right AS r
SET "desc" = v.description,
    desc2 = v.short_description
FROM (VALUES
(1, $pt$Receba diariamente experiência equivalente a {num} vezes a experiência necessária para o próximo nível$pt$, $pt$Experiência diária VIP$pt$),
(2, $pt$Receba diariamente <font color="#00FF00">{num}</font> cupons de ouro vinculados$pt$, $pt$Cupons de ouro diários$pt$),
(3, $pt$Aumente diariamente <font color="#00FF00">{num}</font>% de ataque, defesa e HP$pt$, $pt$Bônus diário de atributos$pt$),
(4, $pt$Ganhe experiência adicional ao derrotar monstros em grupo$pt$, $pt$Bônus de experiência em grupo$pt$),
(5, $pt$Aumente permanentemente em <font color="#00FF00">{num}</font> os espaços da Bolsa de Conveniência$pt$, $pt$Espaços extras na bolsa$pt$),
(6, $pt$Aumente em <font color="#00FF00">{num}</font>% a chance de fusão de mascotes comuns de qualidade laranja$pt$, $pt$Bônus de fusão de mascotes$pt$),
(7, $pt$Receba diariamente <font color="#00FF00">{num}</font> livros de conclusão automática de masmorras$pt$, $pt$Livros de masmorra automáticos$pt$),
(8, $pt$Aumente em <font color="#00FF00">{num}</font>% a chance de sucesso na fusão de materiais de nível 6$pt$, $pt$Bônus de fusão de materiais$pt$),
(9, $pt$Aumente em <font color="#00FF00">{num}</font>% a chance de fusão de asas comuns de qualidade laranja$pt$, $pt$Bônus de fusão de asas$pt$),
(10, $pt$Receba uma bolsa de presentes VIP por mês$pt$, $pt$Presente VIP mensal$pt$),
(11, $pt$Acesso às compras da Loja VIP$pt$, $pt$Acesso à Loja VIP$pt$),
(12, $pt$Desbloqueie a invocação da Fera Divina roxa$pt$, $pt$Invocação da Fera Divina$pt$),
(13, $pt$Receba uma transformação gratuita por dia$pt$, $pt$Transformação diária$pt$),
(14, $pt$Desbloqueie a função avançada de adivinhação$pt$, $pt$Adivinhação avançada$pt$),
(15, $pt$Exiba o emblema VIP$pt$, $pt$Emblema VIP$pt$),
(16, $pt$Use a busca rápida por Piratas$pt$, $pt$Busca rápida por Piratas$pt$),
(17, $pt$Desbloqueie as funções de coleta e desmontagem rápidas na Adivinhação$pt$, $pt$Ações rápidas na Adivinhação$pt$),
(18, $pt$Desbloqueie a troca gratuita de gemas$pt$, $pt$Troca gratuita de gemas$pt$),
(19, $pt$Desbloqueie a função de leilão em lote$pt$, $pt$Leilão em lote$pt$),
(20, $pt$Aumente diariamente em <font color="#00FF00">{num}</font> o número de distribuições da Carta de Cristal$pt$, $pt$Tentativas extras da Carta de Cristal$pt$),
(21, $pt$Desbloqueie a Roleta VIP$pt$, $pt$Roleta VIP$pt$),
(22, $pt$Permita a ativação direta pelo Livro de Evolução$pt$, $pt$Ativação direta pelo Livro de Evolução$pt$),
(23, $pt$Desbloqueie melhorias rápidas e múltiplas no sistema de Ascensão$pt$, $pt$Melhorias rápidas de Ascensão$pt$),
(24, $pt$Recupere automaticamente privilégios VIP diários que não foram resgatados$pt$, $pt$Recuperação de benefícios VIP$pt$),
(25, $pt$Desbloqueie a troca gratuita no Palácio Estelar$pt$, $pt$Troca gratuita no Palácio Estelar$pt$),
(26, $pt$Desbloqueie a abertura rápida de tesouros$pt$, $pt$Abertura rápida de tesouros$pt$),
(27, $pt$Permita aprimorar a Arma da Alma em lotes de 10 vezes$pt$, $pt$Aprimoramento de Arma da Alma$pt$),
(28, $pt$Aumente em <font color="#00FF00">{num}</font> as tentativas de criação de Tesouros Secretos$pt$, $pt$Tentativas extras de criação$pt$),
(29, $pt$Aumente em <font color="#00FF00">{num}</font> os usos do Manual de Feras Mágicas$pt$, $pt$Usos extras do Manual de Feras$pt$),
(30, $pt$Aumente em <font color="#00FF00">{num}</font> os pontos recebidos ao abrir a Carta de Cristal$pt$, $pt$Pontos extras da Carta de Cristal$pt$),
(31, $pt$Aumente em <font color="#00FF00">{num}</font> a quantidade de recompensas ao derrotar Soldados Demoníacos$pt$, $pt$Recompensas extras contra Soldados Demoníacos$pt$),
(32, $pt$Desbloqueie a delegação automática das masmorras de Exploração$pt$, $pt$Delegação automática de Exploração$pt$),
(33, $pt$Desbloqueie o cultivo divino automático$pt$, $pt$Cultivo divino automático$pt$),
(34, $pt$Aumente em <font color="#00FF00">{num}</font> o número de desafios no Espaço de Escultura$pt$, $pt$Desafios extras no Espaço de Escultura$pt$),
(35, $pt$Desbloqueie a desmontagem rápida de Almas Mágicas azuis$pt$, $pt$Desmontagem rápida de Almas Mágicas$pt$)
) AS v(id, description, short_description)
WHERE r.id = v.id;

DO $$
BEGIN
  IF (SELECT count(*) FROM data.data_tbl_pm_right WHERE id BETWEEN 1 AND 35) <> 35 THEN
    RAISE EXCEPTION 'Expected 35 VIP privilege rows (IDs 1-35) before localization';
  END IF;
END $$;
