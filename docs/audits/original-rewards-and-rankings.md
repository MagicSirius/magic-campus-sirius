# Auditoria de recompensas e rankings — fidelidade ao Magic Campus

## Objetivo

Preservar itens, quantidades, vínculos, probabilidades, limites, períodos e condições do jogo original. Nenhuma recompensa deve ser criada por aproximação ou conveniência.

## Evidências encontradas no repositório

### Dados de referência disponíveis

- `docs/database/game_data/TBL_QUEST_AWARD.json`: exportação de 1.437 registros; o próprio arquivo identifica como origem `docs/client/data/GameData.as + docs/client/data/moreData.as`.
- `supabase/seeds/data_tbl_quest_award.sql`: seed correspondente aos dados de recompensas de missões.
- `supabase/seeds/data_daily_act_award_rewards.sql`: cinco faixas de atividade diária, com limites 30, 60, 120, 210 e 360; itens 2003 a 2007, uma unidade e vinculados. Esses valores são dados já existentes no projeto; ainda precisam ser confrontados com a referência original do cliente antes de serem declarados definitivamente fiéis.
- `docs/database/game_data/TBL_PLAN_AWARD.json`: exportação com zero registros.
- `docs/database/game_data/TBL_CARVE_AWARD.json`: exportação com 150 registros.

### Problemas confirmados por inspeção de código

1. `internal/presentation/rtmp/handlers/activity/awards.go`
   - `GetStageConsumeAwardList`, `GetConsumeAwardList`, `GetPointAward` e `GetShopAward` montam valores e itens diretamente no código, com datas relativas a `time.Now()`.
   - Algumas listas de itens são vazias e há textos genéricos, indicando payloads provisórios, não uma configuração comprovada do evento original.
   - `SearchGameGift` retorna códigos e nomes de brindes estáticos de exemplo.

2. `internal/presentation/rtmp/handlers/activity/handler.go` e `rewards.go`
   - `onlineRewardSteps` define cinco etapas fixas de recompensa online (60, 300, 900, 1800 e 3600 segundos) e IDs/quantidades estáticos. Não foi encontrada, nesta etapa, uma fonte original que valide esses valores.
   - `TakeSPGift` concede diretamente o item 2005, quantidade 1. A correspondência com o jogo original ainda não foi comprovada.
   - Não alterar esses números até localizar a tabela/contrato original; a correção deve substituir a fonte provisória por dados verificáveis, não apenas trocar números.

3. `internal/presentation/rtmp/handlers/ranking/rank_get.go`
   - `RankGet` aceita categorias, mas devolve estruturas vazias.
   - `GetRankList` é explicitamente um stub.
   - Há um provedor de ranking para PPVE testado em `internal/application/pet/ppve_rank_test.go`, mas isso não comprova a implementação dos rankings gerais.

4. `internal/presentation/rtmp/handlers/activity/backlog_panels.go`
   - Contém handlers de compatibilidade que devolvem estruturas vazias/valores iniciais para vários painéis antigos. Esses payloads não devem ser tratados como recompensas oficiais.

## Plano seguro de correção

1. Localizar no cliente de referência os contratos e tabelas de cada painel (especialmente recompensas online, brindes, consumo, pontos, loja e eventos).
2. Relacionar os campos do cliente às tabelas de dados já exportadas, preservando IDs, quantidades, vínculo, limites e datas.
3. Implementar leitura de configuração e persistência/validação de resgate, com proteção contra duplicidade.
4. Implementar rankings apenas quando houver fonte de dados e critério de ordenação definidos.
5. Adicionar testes de regressão que comparem os payloads e as recompensas com os dados de referência.

## Escopo desta auditoria

Este documento apenas registra evidências e lacunas. Não altera arquivos SWF, tabelas de recompensas, fórmulas de jogo ou comportamento de resgate. Nenhum valor provisório foi promovido a recompensa oficial.
