# Bí Cảnh — fluxo de movimento e resolução no cliente Flash

Status: auditoria documental do cliente descompilado. Nenhum comportamento de jogo ou dado de produção foi alterado.

## Fonte e escopo

Arquivo analisado: `docs/client/view/view/compDragable/SecretTreasureHuntPanel.as`, classe `SecretTreasureHuntPanel`.

Esta etapa registra o fluxo observável no cliente 2020. O código do cliente descreve chamadas e apresentação; não substitui a implementação autoritativa do servidor.

## 1. Fluxo do dado normal

1. O botão chama `go()`.
2. O cliente bloqueia o movimento se o personagem estiver voando, em varredura automática, já estiver em auto-play, estiver imobilizado ou houver outro movimento em andamento.
3. Se não houver dado normal, o cliente abre a confirmação de compra ou, se a opção de compra automática estiver marcada, chama `buySecTreaHuntSZ(1, 1)`.
4. Se houver dado, o cliente marca `moving=true` e chama `SecretTreasureHuntGo()`.
5. A resposta precisa conter `num` entre 1 e 6.
6. O cliente decrementa localmente o dado, soma `num` à posição exibida e anima o percurso.
7. Quando a animação termina, chama `afterSTHPlayerStop()`, sem argumentos.

## 2. Fluxo do dado especial

1. O cliente chama `goXY(steps)`, aceitando somente valores de 1 a 6.
2. Se não houver dado especial, abre confirmação de compra ou chama `buySecTreaHuntSZ(2, 1)` quando a compra automática estiver ativa.
3. Com saldo disponível, chama `SecretTreasureHuntGoXY(steps)`.
4. A resposta também precisa conter `num` entre 1 e 6.
5. O cliente decrementa o dado especial, avança visualmente e anima o percurso.
6. Ao fim da animação, usa o mesmo `afterSTHPlayerStop()`.

Observação: a interface envia a quantidade escolhida em `steps`, mas valida a resposta do servidor pelo campo `num`. O servidor precisa validar a escolha, o saldo e o estado do personagem; não pode confiar na posição enviada pelo cliente.

## 3. Consequência para a autoridade do servidor

O cliente altera `PTSZNum`, `XYSZNum` e `atNum` localmente antes de avisar que a animação terminou. Portanto:

- A resposta do RPC de movimento deve ser produzida somente depois de reservar/consumir o dado e persistir o movimento aceito.
- A posição persistida deve ser calculada pelo servidor a partir da posição anterior e do resultado validado.
- `afterSTHPlayerStop()` não contém posição, resultado do dado nem identificador de movimento; nunca deve ser usado como prova de destino ou autorização de recompensa.
- A resolução da casa precisa estar associada ao movimento já persistido e ser idempotente, para que chamadas repetidas ou reconexões não concedam recompensas duplicadas.
- O cliente soma os passos diretamente a `atNum`; a regra de chegada à última casa, retorno/início de nova rodada e limites do tabuleiro ainda precisa ser confirmada por fonte de servidor ou traço de execução.

## 4. Contrato observado de `onSetSecTreaHuntPlayStop(type, value)`

O cliente usa o primeiro argumento como código do evento e o segundo como valor contextual:

| Código | Comportamento observado no cliente | Evidência / limite |
|---:|---|---|
| 3 | Texto de caminho/status em auto-play | Não concede recompensa por si só |
| 4 | Mostra item obtido; usa `value` como ID de item | Nome/cor vêm de `TBL_ITEM_TEMPLATE` |
| 5 | Mostra item obtido; usa `value` como ID de item | Mesmo contrato de item |
| 6 | Abre painel de fim de rodada; usa `value` como ID do item | Desabilita botões de movimento/auto-play |
| 7 | Resultado de batalha; `value=1` indica vitória e `value=0` derrota | Derrota chama `onSetSecTreaHuntCanPlay(false, 1)` |
| 9 | Transferência; `value` é a nova posição | Atualiza `atNum` e a posição do personagem |
| 10 | Mensagem de prata; `value` é quantidade | Quantidade formatada na mensagem |
| 11 | Sem ação implementada neste callback | Tooltip do catálogo diz que minijogo não está aberto |
| 12 | Mensagem de EXP; `value` é quantidade | Quantidade formatada na mensagem |
| 13 | Retorno à posição indicada | Atualiza `atNum` e a posição do personagem |

Os códigos 8 e 14–17 não possuem ramo neste método. A interface tem tratamento separado de imobilização em `onSetSecTreaHuntCanPlay(flag, type)`; isso não revela a operação de servidor que dispara o efeito nem a duração autoritativa.

## 5. Durações exibidas pela interface

A função `onSetSecTreaHuntCanPlay` apresenta:
- Derrota em batalha: tratamento local de 2 minutos.
- Armadilha/imobilização: texto local de 5 minutos.
- Os tipos de armadilha 14, 15, 16 e 17 selecionam ícones diferentes.

Esses valores são evidência do texto/UI da versão analisada, não confirmação de como o servidor antigo calculava o vencimento. Antes de implementar, confirmar se o temporizador é servidor-autoritativo e como é restaurado após reconexão.

## 6. Estado inicial e reconstrução visual

`onGetData(data, canPlayState, autoPlayState)`:
- percorre as 103 células para reconstruir NPCs/ícones;
- usa `nullGridMapData[cell]` quando existe sobrescrita, caso contrário usa `TBL_MEVENT_MAP.meventId`;
- usa `haveGo` para decidir quais marcadores já foram visitados;
- atualiza a posição, saldos de dados, preferências de compra e limite visual `50 - allSZBuyNum`;
- lê `canPlayState.flag/type` e `autoPlayState.play`.

Isto confirma que `nullGridMapData` e `haveGo` são estado de jogo, não apenas decoração. Devem ser atualizados junto com a resolução da casa e persistidos sem substituir dados de outros movimentos.

## 7. Testes necessários antes de liberar movimento

- Dado normal e especial com saldo zero, saldo um e saldo múltiplo.
- Rejeição de dado especial com `steps` fora de 1–6.
- Duas chamadas simultâneas para o mesmo personagem: apenas uma pode consumir dado.
- Repetição de `afterSTHPlayerStop()`: nenhuma duplicação de recompensa ou efeito.
- Desconexão após o servidor aceitar o movimento, mas antes do fim da animação.
- Desconexão após resolver a casa e antes de receber callback.
- Persistência e restauração de posição, `haveGo`, `nullGridMapData`, saldo e penalidade.
- Transferência (9), retorno (13), batalha (7), baús (4–6), prata (10) e EXP (12), cada um com valores validados pelo servidor.
- Limite/fim da trilha de 103 células, sem assumir wrap ou retorno não comprovado.

## 8. Decisão técnica desta etapa

Não registrar ainda `SecretTreasureHuntGo`, `SecretTreasureHuntGoXY` ou `afterSTHPlayerStop` como handlers funcionais. Já conhecemos o formato do movimento e os códigos de apresentação, mas ainda não temos uma fonte autoritativa para:
- regra de chegada/fechamento da rodada;
- seleção aleatória e frequência de cada casa/evento;
- efeitos e recompensas reais dos códigos 8 e 14–17;
- encontro e resultado de batalha;
- dados exatos para baús, prata e EXP;
- recuperação de movimento pendente e idempotência do fluxo antigo.

Implementar somente o lançamento do dado sem a resolução autoritativa das casas deixaria o evento parcialmente jogável e poderia consumir dados sem aplicar corretamente recompensas/penalidades. A entrada continua fechada.
