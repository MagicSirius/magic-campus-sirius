# Aventura Secreta — ciclo da rodada, estado dinâmico e painel final

Status: auditoria de fontes do cliente Flash e das regras históricas oficiais MC.Lezi de 2015. Nenhum handler de gameplay ou configuração de produção foi alterado.

## 1. Confirmação do merge anterior

A auditoria da distribuição estática foi integrada à `main` pela PR #508 (merge commit `ef606ac3cd33ac1bf0550accfa2747cce4a36096`).

## 2. O que o cliente faz com `nullGridMapData`

Na reconstrução do tabuleiro, `SecretTreasureHuntPanel.onGetData` percorre as 103 posições:
- carrega o `meventId` padrão de `TBL_MEVENT_MAP`;
- se `data.nullGridMapData[cell]` tiver valor, usa esse ID como substituição;
- consulta `TBL_MEVENT_TYPE` para buscar o NPC/tooltip da célula.

Uma busca por todas as ocorrências de `nullGridMapData` nos fontes ActionScript descompilados não encontrou código cliente que escreva ou altere o mapa. A única ocorrência funcional no cliente é a leitura durante a reconstrução visual. Portanto, as sobrescritas são parte do estado enviado pelo servidor, não uma regra sorteada localmente pelo Flash.

Limite: não temos o código de servidor que gera essas sobrescritas. Não é possível afirmar que os tipos 7 (combate), 12 (prata) e 14 (EXP) sejam sorteados em qualquer casa específica, nem calcular suas chances.

## 3. O botão “Continuar” do painel final

A classe `SecretTreasureHuntEnd.as` foi inspecionada diretamente:
- `itemNum` recebe um ID de `TBL_ITEM_TEMPLATE` e preenche o `ItemSlot` de apresentação.
- `goExitFunc()` apenas fecha o painel da atividade e o painel final.
- `goAgainFunc()` apenas chama `showPanel()` no painel principal e esconde o painel final.
- Não há RPC novo dentro de `goAgainFunc()`; a classe não reinicia a rodada nem concede outra recompensa.

Isto corrige uma ambiguidade importante: “Continuar” significa voltar à interface principal. A autorização para jogar novamente e qualquer reinício real dependem do estado e dos RPCs do servidor.

## 4. Casa 103 e callback de baú grande

O mapa estático contém:
- casa 103: `meventId=6`, baú grande;
- não contém nenhuma ocorrência de `meventId=2`, ponto final;
- o callback `onSetSecTreaHuntPlayStop(6, itemId)` abre o painel final com o item recebido e desabilita os controles de movimento no modo manual.

Isso prova o comportamento visual associado ao callback 6, mas não prova por si só que o jogador precisa alcançar a casa 103 para encerrar uma rodada. O servidor pode emitir esse callback após outra condição; essa relação precisa de trace ou implementação autoritativa.

## 5. Regra histórica oficial que agora pode orientar testes

A publicação oficial MC.Lezi de 03/06/2015, documentada em `secret-treasure-hunt-lezi-rules.md`, declara:
- cada movimento consome um dado;
- o jogador anda o número de casas obtido no dado;
- recebe pontos iguais ao número de casas percorridas;
- o evento da casa de destino é resolvido depois do movimento;
- o dado especial permite escolher a quantidade de passos;
- armadilhas e derrotas em batalha podem imobilizar o jogador;
- auto-play resolve movimentos e seus eventos;
- existiam rankings semanais separados para pontuação acumulada e menor tempo de conclusão.

Essas regras são evidência histórica da versão de 2015, compatível com o protocolo visual do cliente, mas ainda não confirmam que a versão do cliente 2020 manteve todos os detalhes. Não reutilizar a agenda de 2015 como calendário atual.

## 6. Testes derivados, sem ativar o evento

Quando a regra de servidor for recuperada, os testes devem cobrir:
1. Um dado normal gera um resultado validado de 1–6, consome exatamente um dado e soma exatamente o número de casas aceito ao score.
2. Um dado especial aceita apenas a escolha permitida e soma os passos aceitos ao score.
3. O evento da casa de destino é resolvido uma única vez, depois do movimento persistido.
4. O servidor pode devolver um `nullGridMapData` atualizado; o cliente só o apresenta.
5. Repetição de `afterSTHPlayerStop`, reconexão e chamadas simultâneas não duplicam pontos, recompensas ou penalidades.
6. O callback de baú grande apresenta o item validado; não é possível forjar `itemId` pelo cliente.
7. O painel “Continuar” apenas reabre a interface; a permissão de nova rodada é decidida pelo estado autoritativo do servidor.
8. Auto-play persiste o progresso e cada evento/recompensa de maneira idempotente.

## 7. Pendências que continuam bloqueando a implementação

Ainda precisamos de uma fonte autoritativa para:
- como o servidor escolhe e grava `nullGridMapData`;
- se e como a casa 103 encerra uma rodada;
- o significado do callback 6 em relação ao fim da rodada;
- o ponto exato em que começa/termina o cronômetro de velocidade;
- fórmula e persistência de score;
- regras de repetição/entrada após uma rodada;
- resolução de combate, recompensas, prata, EXP e armadilhas;
- retomada/cancelamento de auto-play após desconexão.

## 8. Decisão

A auditoria já permite especificar melhor os testes e a autoridade do servidor, mas não fornece as regras aleatórias/recompensas ausentes. Não implementar movimento, sorteio de casas ou conclusão de rodada com suposições. Manter `sthPlayIsInGroup` fechado e não fazer deploy de gameplay nesta etapa.

## Fontes analisadas

- `docs/client/view/view/compDragable/SecretTreasureHuntPanel.as`
- `docs/client/view/view/compDragable/SecretTreasureHuntEnd.as`
- `docs/client/view/view/compDragable/SecretTreasureHuntPlayerView.as`
- `docs/recovery/secret-treasure-hunt-lezi-rules.md`
- `docs/recovery/secret-treasure-hunt-wire-contract.md`
- `docs/recovery/secret-treasure-hunt-board-distribution.md`
