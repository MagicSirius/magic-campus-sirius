# Bí Cảnh — distribuição estática das 103 casas

Status: auditoria documental dos exports estáticos `TBL_MEVENT_MAP.json` e `TBL_MEVENT_TYPE.json`. Nenhuma regra de sorteio, recompensa, penalidade ou produção foi alterada.

## Método

- Foram lidas as 103 linhas de `docs/database/game_data/TBL_MEVENT_MAP.json`.
- Cada `meventId` foi cruzado com o mesmo ID em `TBL_MEVENT_TYPE.json`.
- As posições abaixo são os IDs sequenciais das casas, não coordenadas de tela.
- O campo `type` da tabela de tipos é o discriminador do callback do servidor; não deve ser confundido com o ID da linha `meventId`.

## Distribuição encontrada

| ID de tipo de casa | Significado no catálogo | Quantidade | Posições |
|---:|---|---:|---|
| 1 | Início | 1 | 1 |
| 3 | Caminho / passagem | 67 | 2, 3, 4, 7, 9, 10, 11, 13, 15, 17, 19, 21, 22, 25, 26, 27, 29, 30, 31, 33, 35, 37, 38, 41, 42, 43, 45, 46, 47, 48, 50, 51, 52, 53, 55, 56, 58, 60, 61, 63, 65, 67, 68, 69, 71, 72, 73, 74, 75, 77, 78, 80, 81, 82, 84, 85, 86, 89, 92, 93, 94, 96, 97, 98, 100, 101, 102 |
| 4 | Baú pequeno | 6 | 8, 24, 40, 62, 79, 95 |
| 5 | Baú médio | 5 | 16, 32, 54, 76, 87 |
| 6 | Baú grande / encerramento visual | 1 | 103 |
| 8 | Criatura especial — variante 1 | 4 | 5, 28, 59, 83 |
| 9 | Criatura especial — variante 2 | 4 | 12, 36, 66, 91 |
| 10 | Criatura especial — variante 3 | 4 | 20, 44, 70, 99 |
| 11 | Transferência espacial | 2 | 49, 57 |
| 13 | Minijogo | 1 | 23 |
| 15 | Mola / retorno ao início | 4 | 14, 34, 64, 90 |
| 16 | Armadilha: laço | 1 | 6 |
| 17 | Armadilha: poço | 1 | 18 |
| 18 | Armadilha: amarração | 1 | 39 |
| 19 | Armadilha: captura alienígena | 1 | 88 |

A soma é 103 posições. As três variantes de criatura (IDs 8, 9 e 10) compartilham o discriminador `type=8` no catálogo. As quatro casas de mola e as duas casas de transferência correspondem exatamente às seis posições que o cliente preserva como exceções ao ocultar marcadores visitados: 14, 34, 49, 57, 64 e 90.

## Tipos definidos, mas não presentes no mapa estático

O catálogo contém 19 definições, mas estas IDs não aparecem em `TBL_MEVENT_MAP`:

| ID | Definição | Interpretação |
|---:|---|---|
| 2 | Ponto final | Não há marcador estático de fim separado |
| 7 | Casa de combate | Não há ocorrência estática desta casa |
| 12 | Casa de prata | Não há ocorrência estática desta casa |
| 14 | Casa de EXP | Não há ocorrência estática desta casa |

A ausência no mapa exportado não prova que esses eventos nunca possam ocorrer: `nullGridMapData` pode substituir o tipo de uma casa em runtime. Porém, sem uma fonte que mostre essas sobrescritas e suas condições, não se deve presumir que combate, prata ou EXP sejam alcançáveis no percurso padrão.

## O que os dados permitem concluir

1. O percurso estático termina visualmente na casa 103, cujo tipo é o baú grande. Isto é um indício de encerramento da apresentação, não prova suficiente da regra de finalização do servidor.
2. Existem 12 casas de baú no total: seis pequenas, cinco médias e uma grande. Não há base para atribuir probabilidades de drop a esses tipos.
3. Há 12 casas de criaturas especiais no percurso estático (quatro por variante), mas os NPCs correspondentes são placeholders de apresentação e não definem os inimigos de batalha.
4. As quatro armadilhas aparecem uma vez cada; isso não revela duração, chance ou efeito autoritativo.
5. A casa de minijogo está presente uma vez, mas seu tooltip declara que a função não está aberta.
6. Os dados estáticos não definem sorteio, quantidade de passos, pontuação, recompensas, dinheiro, EXP, preço de liberação ou limite de rodada.

## Cuidados de implementação

- Não gerar eventos aleatórios com base apenas na frequência das casas; a distribuição do tabuleiro não é uma tabela de probabilidade.
- Não usar `npcId` de placeholders como definição de combate.
- Validar qualquer `nullGridMapData` recebido/armazenado contra as 19 definições e somente permitir sobrescritas quando uma regra oficial determinar a transição.
- Preservar a distinção entre `meventId` (ID do tipo visual da casa), `type` (callback de resolução) e posição da casa (1–103).
- Tratar a casa 103 como candidata a encerramento apenas depois de confirmar o comportamento de `SecretTreasureHuntEnd.as` e uma regra de servidor/traço válido.

## Próxima busca

A próxima investigação deve concentrar-se no significado de `nullGridMapData`: localizar todos os pontos do cliente que leem ou atualizam esse campo, identificar quais RPCs o devolvem e procurar traces/servidor original que demonstrem como os tipos 7, 12 e 14 são introduzidos em runtime. Em paralelo, inspecionar o painel de fim de rodada para descobrir se a casa 103 encerra uma rodada, inicia outra, ou apenas apresenta uma recompensa.

## Escopo

Documentação e contagem dos exports estáticos. Nenhum handler de jogo, migration, inventário, calendário, ranking, estado de personagem, gate do evento ou serviço de produção foi modificado.
