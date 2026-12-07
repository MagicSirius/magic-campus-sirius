# Aventura Secreta — auditoria do cronômetro, pontuação e auto-play

Status: análise documental dos fontes Flash e contratos já implementados no Sirius. Nenhuma regra de gameplay foi ativada nem alteração de produção realizada.

## 1. Confirmação do merge anterior

A PR #510 foi integrada à `main` pelo commit `e50f5d88851c7dc7e7250746262b608f637f003c`.

## 2. O que sabemos sobre a pontuação

A publicação histórica oficial MC.Lezi de 03/06/2015 descreve pontuação igual ao número de casas percorridas em cada movimento aceito. Isso sugere uma regra base de score por movimento, mas não esclarece:
- se existem bônus ou penalidades de score por baú, batalha, prata, EXP, armadilha ou transferência;
- se o score é acumulado em todas as tentativas ou somente na rodada concluída;
- como são tratados movimentos cancelados, falhas, derrota, retorno à casa inicial ou chegada à casa 103;
- se o score da classificação é total por período ou melhor resultado individual.

A tabela de conquistas 6401–6408 comprova categorias de ranking e tempos-alvo, mas os campos numéricos das linhas de requisito estão zerados. As descrições não fornecem fórmula nem limites de pontuação.

**Decisão:** usar “um ponto por casa percorrida” apenas como regra histórica documentada e critério futuro de teste. Não implementar bônus, descontos, reset de score ou regra de finalização sem fonte de servidor correspondente.

## 3. O que sabemos sobre o cronômetro

O ranking de velocidade usa o campo `time`, apresentado em segundos. As conquistas descrevem uma partida concluída em até 30, 20, 10 ou 5 minutos.

Não foi encontrado no painel Flash:
- timestamp de início de rodada;
- timestamp de conclusão;
- cronômetro de velocidade associado à rodada manual;
- regra de pausa durante batalha, imobilização ou desconexão.

O contador visível na janela de auto-play é outra coisa: não pode ser usado como cronômetro de velocidade de uma rodada, sem evidência que ligue os dois.

**Decisão:** medir o tempo no servidor entre eventos de ciclo de vida ainda não identificados. Não iniciar o tempo no momento em que o painel abre, nem finalizá-lo quando a animação local termina, até confirmar a definição de rodada.

## 4. Auto-play: cronômetro local versus autoridade do servidor

A classe `SecretTreasureHuntAutoPlay.as` contém:
- quantidade solicitada no NumericStepper: 1 a 10.000;
- estado visual inicial `leftTime=120` segundos;
- botão iniciar chama `autoPlaySecretTreasureHunt(count)`;
- botão parar chama `stopAutoPlaySecretTreasureHunt()`;
- quando o contador local chega a zero, chama `autoSecretTeasureHuntComplete()`;
- botão “Nhanh” (acelerar/concluir) solicita preço por `getSecretTreasureHuntLiJiGold()`, pede confirmação e chama `AutoPlaySecretTreasureHuntLiJi()`;
- a janela mantém um registro narrativo local de até 25 mensagens.

O arquivo não prova que o servidor use 120 segundos como duração real, nem define quantos movimentos cabem nesse período. O cliente pode apenas encerrar a apresentação local e solicitar que o servidor finalize.

A classe principal também exibe contadores locais de penalidade: a derrota em batalha mostra 2 minutos; as armadilhas exibem 5 minutos, enquanto o fluxo de auto-play apresenta 7 minutos para alguns tipos de armadilha. Essa divergência entre telas confirma que não devemos inferir duração autoritativa a partir do texto/contador do Flash.

**Decisão:** o servidor deve possuir estado explícito do job, instante de início e deadline, contador de movimentos autorizados, cancelamento e estado terminal. Os callbacks locais são notificações, nunca prova de conclusão ou autorização de recompensa.

## 5. Regras de economia que já foram fornecidas para o Sirius

A configuração fornecida pelo responsável pelo servidor e registrada na auditoria RPC estabelece:
- 25 dados normais gratuitos por dia;
- 2 dados especiais gratuitos por dia;
- dado normal adicional: 20 Ouro desvinculado;
- dado especial adicional: 50 Ouro desvinculado;
- limite compartilhado de 50 dados comprados por dia;
- reset diário às 00:00 em `America/Sao_Paulo`.

Essas regras de aquisição não respondem à fórmula de score nem ao cronômetro da rodada. O limite de compra também não deve ser confundido com a quantidade máxima de movimentos em auto-play.

## 6. Matriz de evidências

| Questão | Evidência disponível | Situação |
|---|---|---|
| Score por movimento | Anúncio oficial 2015: pontos iguais às casas percorridas | Regra histórica documentada |
| Bônus/penalidades de score | Não localizado | Desconhecido |
| Campo do ranking de velocidade | Flash usa `time`, em segundos | Confirmado |
| Tempo de conquista | 30/20/10/5 minutos | Confirmado no catálogo |
| Início/fim do tempo | Nenhum timestamp/contrato no cliente | Desconhecido |
| Timer de auto-play | 120 segundos na interface Flash | Apenas UI |
| Timer de armadilha | Textos/contadores 5 e 7 minutos em telas distintas | Divergência de UI |
| Derrota em batalha | Texto da UI mostra 2 minutos | Apenas UI |
| Auto-play acelerar | RPC de preço, confirmação e conclusão | Contrato do cliente |
| Reset/fechamento de ranking | Anúncio 2015: quarta-feira 24:00 | Histórico, não política atual |
| Dados gratuitos/comprados | Configuração Sirius registrada | Regra de economia separada |

## 7. Contrato seguro para futura implementação

Antes de abrir o evento, o finalizador deve:
1. receber somente eventos de movimento aceitos e persistidos pelo servidor;
2. calcular score sem aceitar totais enviados pelo cliente;
3. registrar timestamps de início e término segundo a definição oficial da rodada;
4. decidir explicitamente se penalidades contam no tempo corrido;
5. impedir que desconexão, repetição de RPC ou auto-play duplicado finalize uma rodada mais de uma vez;
6. atualizar os hooks de conquista somente depois da conclusão verificada;
7. publicar rankings somente depois de fechar e congelar o período;
8. permitir resgate de pacote somente contra snapshot finalizado e dentro da regra de reivindicação.

## 8. Próxima busca necessária

A próxima investigação deve procurar traces de uma sessão original funcional, código de servidor Lezi ou configuração privada versionada que revele:
- criação e encerramento do registro de rodada;
- origem do score e do campo `time`;
- rotina de auto-play e seus deadlines;
- regras de pausa/cancelamento/retomada;
- efeito das penalidades no tempo de conclusão;
- job de fechamento do período e desempates.

Sem uma dessas fontes, a conclusão correta é manter o evento fechado. Não inventar um cronômetro de dois minutos como regra de rodada, nem transformar o timer local de auto-play em tempo de ranking.

## Escopo

Documentação e análise de fonte. Nenhum handler de movimento, score, auto-play, penalidade, ranking, conquista, migration ou configuração de produção foi modificado.
