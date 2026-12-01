-- Magic Campus Sirius: traducoes PT-BR das missoes 51-60.
-- Fonte: arquivo enviado Magic_Campus_Sirius_TODAS_AS_MISSOES_5530.csv.
-- Somente nome, descricao e dialogos; nenhum dado estrutural e alterado.
BEGIN;
WITH t(id,name,info,start_text,complete_text) AS (VALUES
(51,'Relatório ao Chefe da Vila','Vá até a Vila das Nuvens Emergentes para encontrar o Chefe da Vila.','O Guarda realmente me recomendou um membro tão talentoso! Tenho certeza de que seu futuro será brilhante! Agora volte e informe ao Chefe da Vila sobre a confusão causada pelos Pequenos Monstros da Montanha nesta região.','Que bom encontrar você novamente.'),
(52,'A Gangue dos Dentes Grandes','Prepare-se para atacar a Gangue dos Dentes Grandes!','Então o poderoso Rei dos Cogumelos está trabalhando como subordinado da Gangue dos Dentes Grandes? Isso é um problema sério. A influência dessa gangue nesta região é bastante grande. Você tem coragem de enfrentá-los?','Tenho muito orgulho de você!'),
(53,'Elimine a Gangue dos Dentes Grandes','Derrote 3 Coelhos Fora da Lei nas proximidades do Leste das Nuvens Emergentes.','Muito bem! Você tem bastante coragem! Não vamos perder tempo conversando. Vá logo acabar com eles!','Por enquanto, não há mais nenhum problema grave.'),
(54,'A Conspiração da Gangue dos Dentes Grandes','Procure A Yu e pergunte se ele sabe de alguma informação.','Acredito que exista alguma conspiração por trás de tudo isso. Caso contrário, por que até mesmo o Rei dos Cogumelos estaria obedecendo às ordens deles? Pelo que sei, A Yu conhece muito bem os assuntos internos da Gangue dos Dentes Grandes. Vá conversar com ele e tente descobrir alguma coisa.','Muito bem! Agora vamos perguntar quais são os objetivos dele.'),
(55,'A Senha Misteriosa','Encontre o papel com a senha carregado por um Vagabundo no Leste das Nuvens Emergentes.','Então foi a Gangue dos Dentes Grandes, aquela que recebeu uma lição minha há alguns dias, que voltou para se vingar! Vieram na hora certa. Vamos acabar com essa organização criminosa. Não precisamos procurar o líder para descobrir a senha da gangue. Procure algum vagabundo que esteja carregando o papel com ela.','Parece que você encontrou a senha. Deixe-me dar uma olhada.'),
(56,'Derrote o Chefe da Gangue dos Dentes Grandes','Derrote o Chefe da Gangue dos Dentes Grandes no Leste das Nuvens Emergentes.','“Dentes bonitos fazem a comida ficar mais gostosa.” Que senha estranha! Não precisamos nos preocupar com isso agora. Nossa missão mais importante é derrotar o chefe da Gangue dos Dentes Grandes. Vamos agir imediatamente!','Ha ha! Preciso admitir que ele realmente tem dentes enormes.'),
(57,'O Último Cogumelo','Derrote 2 Cogumelos Vermelhos e 2 Cogumelos Borboleta Dourados na Terra da Serenidade.','Agora precisamos cuidar dos cogumelos. Na Terra da Serenidade existem principalmente dois tipos, mas, por algum motivo, sua população aumentou drasticamente nos últimos tempos, causando um grave desequilíbrio ecológico. Vá logo resolver esse problema.','Agradeço pela sua ajuda.'),
(58,'As Galinhas de Fogo Indefesas','Quando tudo estiver quase resolvido, descubra o que o Ancião Wuyou tem a dizer.','Depois de comerem esses cogumelos estranhos, as Galinhas de Fogo também ficaram completamente enlouquecidas. Receio que precisaremos novamente da sua ajuda para resolver essa situação.','Espero que tudo isso termine em breve.'),
(59,'Visite os Monumentos da Memória','Visite os monumentos históricos da Terra da Serenidade.','Talvez você já tenha reparado nestes monumentos. Eles representam as lembranças e o orgulho do nosso povo. Agora, concedo a você permissão para visitá-los.','(Este é o monumento em homenagem à estrela lendária.)'),
(60,'Transmitindo Coragem','Derrote o Guardião Grama.','(Você toca no monumento e, de repente, sente o mundo girar... Quando recupera os sentidos, percebe que há um enorme Guardião diante de você.)','Uma nova inscrição aparece no monumento, algo que não estava escrito antes: Quando encontrar dificuldades, lembre-se da coragem que demonstrou agora há pouco!')
)
UPDATE data.data_tbl_quest q
SET name=t.name, info=t.info, start_text=t.start_text, complete_text=t.complete_text
FROM t WHERE q.id=t.id;
DO $$
DECLARE n integer;
BEGIN
 SELECT count(*) INTO n FROM data.data_tbl_quest WHERE id BETWEEN 51 AND 60;
 IF n <> 10 THEN RAISE EXCEPTION 'Lote 51-60: esperadas 10 missoes; encontradas %', n; END IF;
END $$;
COMMIT;
