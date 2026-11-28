# Auditoria de persistência — rankings de chefes e guerra de guildas

Data da inspeção: 2026-11-28

## Resultado executivo

Não há, no estado atual da branch `main`, uma fonte persistida suficiente para implementar com segurança os dois rankings. O repositório já grava logs genéricos de batalha, mas não grava explicitamente o identificador funcional do chefe, a duração validada do combate, o vínculo com a atividade dos Nove Chefes ou uma pontuação oficial de guerra de guildas. Não criar pontuações derivadas até confirmar o contrato do jogo original.

A inspeção da fonte ActionScript decompilada acrescentou uma distinção importante: o painel chamado **Nove Chefes** atualmente recuperado no cliente é um painel de progressão por andares, e não a tela de ranking tratada pelo handler `GetNineBossRankByClient`. Portanto, não devemos presumir que os dois nomes se referem ao mesmo recurso.

## 1. Batalhas contra chefes

### O que existe no servidor

- `player.battle_logs` armazena `battle_type`, `participants`, `actions`, `result` e `created_at` em JSONB.
- `BattleTypeBoss` existe no domínio com valor 4.
- `BattleLogRepository.Save` grava o registro concluído através de `player.save_battle_log`.
- `player.get_battle_logs_by_participant` procura o ID do personagem dentro do array JSONB `participants`.
- O JSON dos participantes contém ID/nome/lado/tipo/nível/HP, mas o tipo atual `ParticipantLog` não documenta o NID funcional do chefe como campo dedicado.
- `BattleResult` persiste lado vencedor, EXP, dinheiro, itens, mascotes e duração de batalha.

### O que a fonte ActionScript confirma

Em `docs/client/view/view/compDragable/NineBossPanel.as`:

- A inicialização do painel chama `initNineFloorPanel`.
- O ataque a um andar chama `attachThisFloorBoss`, passando o índice do andar.
- A coleta de recompensas chama `getNineBossAward`, passando o identificador do andar e o tipo de resgate.
- A resposta de inicialização usa os campos `f` e `df` para atualizar o andar alcançado e o estado de recompensas.
- Não há, nesse painel decompilado, chamada a `getNineBossRankByClient`, nem apresentação de tabela de ranking.

Isso prova o contrato de progressão por andares desse painel, mas não revela a métrica competitiva do handler de ranking separado.

### Lacunas e riscos

- A consulta por participante recupera histórico de batalha, mas não fornece agrupamento por chefe, ranking local/global, melhor tempo ou janela de temporada.
- `GetNineBossRankByClient` recebe três timestamps, porém não há serviço/repositório ligado ao handler que interprete esses marcadores e retorne resultados persistidos.
- O caminho de encerramento grava logs genéricos, mas a persistência atual não registra um identificador de instância/atividade que prove que a batalha pertence ao painel dos Nove Chefes.
- `TBL_BATTLE_REPORT` tem export vazio e documentação sem uso client-side recuperado; não é fonte para pontuação.
- `boss_daily` em personagens persiste tentativas/progresso diário de chefes. Não representa resultados competitivos nem tempo/score de ranking.

### Conclusão

Os logs podem ser base para histórico de combate, mas ainda não são uma fonte confiável para ranking. Antes de implementar, precisamos localizar a tela/rotina original que realmente chama `getNineBossRankByClient` e identificar os campos oficiais: métrica, recorte local/cross-server, reset e desempate. O painel `NineBossPanel` recuperado não basta para isso.

## 2. Guerra de guildas

### O que existe no servidor

- `player.guilds` e `player.guild_members` persistem cadastro, liderança, nível, população, contribuições e membros.
- `GuildRepository` e `application/guild.Service` cobrem gestão de guildas/membros, contribuições, skills e armazém.
- `TBL_WAR_MAP` e `TBL_WAR_SPRITE` são tabelas de dados de configuração do jogo, não tabelas de resultado de guerra.
- `GetGuildWarRank` não recebe fonte de dados e a implementação anterior retornava guildas sintéticas; essa resposta foi removida na correção do PR #6.

### O que a fonte ActionScript confirma

- `docs/client/view/view/compDragable/GuildPanel.as` trata membros, cargos/permissões e administração da guilda; a ocorrência de “rank” nessa tela refere-se a cargos internos, não a classificação de guerras.
- `docs/client/view/view/compDragable/WarSpritePanel.as` chama `getSpWarData` e consulta `TBL_WAR_SPRITE` para exibir níveis, propriedades e melhorias de War Sprite. Apesar do nome, esse painel é de evolução de War Sprite, não evidência de um ranking de guerra de guildas.
- `docs/client/view/view/compMain/GuildwarScoreCanvas.as` é um componente visual de pontuação com um rótulo; o arquivo isolado não define de onde vem a pontuação nem a estrutura do resultado.
- Na árvore de fontes ActionScript decompiladas atualmente rastreada em `docs/client`, não localizei uma tela que invoque `getGuildWarRank` ou defina os campos `totalTime` e `winNum`. A ausência nessa árvore não prova que o recurso não existia no SWF original; indica que o material decompilado disponível está incompleto para esse contrato.

### Lacunas e riscos

- Não foi encontrada tabela runtime `guild_wars`, `guild_war_battles`, `guild_war_results` ou equivalente nas migrations inspecionadas.
- Não foi encontrado serviço/repositório de guerra de guildas nem fluxo de encerramento que registre vencedor, participantes, duração ou vitórias.
- Os campos de guilda existentes não provam vitória em guerra e não podem ser usados como substitutos para `totalTime`, `winNum` ou posição no ranking.
- `TBL_GUILD_RANK` é configuração de cargos/permissões internas da guilda, não ranking competitivo.

### Conclusão

Não existe base persistida para um ranking real de guerra de guildas. Primeiro é necessário recuperar o contrato original do painel e o ciclo completo de guerra (criação, inscrição, batalha, encerramento, resultado, temporada e reinicialização). O componente `GuildwarScoreCanvas` sozinho não é suficiente para deduzir esses critérios.

## 3. Próximos passos seguros

1. Recuperar o SWF original ou a exportação ActionScript completa, pois o repositório contém fontes decompiladas parciais, mas não localizei arquivos binários `.swf` na árvore versionada.
2. Procurar no SWF a origem exata das chamadas `getNineBossRankByClient` e `getGuildWarRank`, incluindo quem as invoca e como os campos da resposta são consumidos.
3. Mapear a origem da batalha dos Nove Chefes e confirmar se `BattleTypeBoss` é de fato usado nesse fluxo; hoje a mera existência do enum não prova essa ligação.
4. Implementar entidade e repositório de resultados com chave de evento/chefe, personagem, guilda quando aplicável, métrica oficial, instante e temporada confirmada.
5. Persistir resultado em transação no encerramento vitorioso, com idempotência para evitar duplicação em reconexões/callbacks repetidos.
6. Criar consultas separadas para ranking local e cross-server apenas quando houver infraestrutura/dados cross-server reais.
7. Manter respostas vazias enquanto não houver dados verificáveis. Não gerar nomes, vitórias, pontuações ou tempos artificiais.

## Arquivos e referências inspecionados

- `internal/domain/combat/battle.go`
- `internal/infrastructure/persistence/postgres/battle_repository.go`
- `internal/application/combat/service.go`
- `internal/presentation/rtmp/handlers/activity/progress.go`
- `internal/application/activity/boss_daily_service.go`
- `internal/domain/guild/guild.go`
- `internal/application/guild/service.go`
- `internal/infrastructure/persistence/postgres/guild_repository.go`
- `supabase/migrations/20260328184527_baseline_mcgame_schema.sql`
- `supabase/migrations/20260414083459_add_low_risk_repo_db_functions.sql`
- `supabase/migrations/20260414084416_add_high_risk_repo_db_functions.sql`
- `docs/database/details/TBL_BATTLE_REPORT.md`
- `docs/database/details/TBL_GUILD_RANK.md`
- `docs/client/view/view/compDragable/NineBossPanel.as`
- `docs/client/view/view/compDragable/GuildPanel.as`
- `docs/client/view/view/compDragable/WarSpritePanel.as`
- `docs/client/view/view/compMain/GuildwarScoreCanvas.as`
