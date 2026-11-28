# Auditoria de persistência — rankings de chefes e guerra de guildas

Data da inspeção: 2026-11-28

## Resultado executivo

Não há, no estado atual da branch `main`, uma fonte persistida suficiente para implementar com segurança os dois rankings. O repositório já grava logs genéricos de batalha, mas não grava explicitamente o identificador funcional do chefe, a duração validada do combate, o vínculo com a atividade dos Nove Chefes ou uma pontuação oficial de guerra de guildas. Não criar pontuações derivadas até confirmar o contrato do jogo original.

## 1. Batalhas contra chefes

### O que existe

- `player.battle_logs` armazena `battle_type`, `participants`, `actions`, `result` e `created_at` em JSONB.
- `BattleTypeBoss` existe no domínio com valor 4.
- `BattleLogRepository.Save` grava o registro concluído através de `player.save_battle_log`.
- `player.get_battle_logs_by_participant` procura o ID do personagem dentro do array JSONB `participants`.
- O JSON dos participantes contém ID/nome/lado/tipo/nível/HP, mas o tipo atual `ParticipantLog` não documenta o NID funcional do chefe como campo dedicado.
- `BattleResult` persiste lado vencedor, EXP, dinheiro, itens, mascotes e duração de batalha.

### Lacunas e riscos

- A consulta por participante recupera histórico de batalha, mas não fornece agrupamento por chefe, ranking local/global, melhor tempo ou janela de temporada.
- `GetNineBossRankByClient` recebe três timestamps, porém não há serviço/repositório ligado ao handler que interprete esses marcadores e retorne resultados persistidos.
- O caminho de encerramento grava logs genéricos, mas a persistência atual não registra um identificador de instância/atividade que prove que a batalha pertence ao painel dos Nove Chefes.
- `TBL_BATTLE_REPORT` tem export vazio e documentação sem uso client-side recuperado; não é fonte para pontuação.
- `boss_daily` em personagens persiste tentativas/progresso diário de chefes. Não representa resultados competitivos nem tempo/score de ranking.

### Conclusão

Os logs podem ser base para histórico de combate, mas ainda não são uma fonte confiável para ranking dos Nove Chefes. Antes de implementar, precisamos identificar no SWF/protocolo os campos oficiais de chefe, métrica (tempo, dano, pontos ou outra), recorte local/cross-server, reset e desempate. Em seguida, persistir o resultado somente após vitória confirmada e associá-lo ao evento correto.

## 2. Guerra de guildas

### O que existe

- `player.guilds` e `player.guild_members` persistem cadastro, liderança, nível, população, contribuições e membros.
- `GuildRepository` e `application/guild.Service` cobrem gestão de guildas/membros, contribuições, skills e armazém.
- `TBL_WAR_MAP` e `TBL_WAR_SPRITE` são tabelas de dados de configuração do jogo, não tabelas de resultado de guerra.
- `GetGuildWarRank` não recebe fonte de dados e a implementação anterior retornava guildas sintéticas; essa resposta foi removida na correção do PR #6.

### Lacunas e riscos

- Não foi encontrada tabela runtime `guild_wars`, `guild_war_battles`, `guild_war_results` ou equivalente nas migrations inspecionadas.
- Não foi encontrado serviço/repositório de guerra de guildas nem fluxo de encerramento que registre vencedor, participantes, duração ou vitórias.
- Os campos de guilda existentes não provam vitória em guerra e não podem ser usados como substitutos para `totalTime`, `winNum` ou posição no ranking.
- `TBL_GUILD_RANK` é configuração de cargos/permissões internas da guilda, não ranking competitivo.

### Conclusão

Não existe base persistida para um ranking real de guerra de guildas. Primeiro é necessário recuperar o contrato original do painel e o ciclo completo de guerra (criação, inscrição, batalha, encerramento, resultado, temporada e reinicialização). Só então criar o modelo de persistência e as consultas de ranking.

## 3. Próximos passos seguros

1. Inspecionar no SWF de referência as chamadas/callbacks de `getNineBossRankByClient` e `getGuildWarRank`, incluindo estrutura e semântica dos campos.
2. Mapear a origem da batalha dos Nove Chefes e confirmar se `BattleTypeBoss` é de fato usado nesse fluxo; hoje a mera existência do enum não prova essa ligação.
3. Implementar entidade e repositório de resultados com chave de evento/chefe, personagem, guilda quando aplicável, métrica oficial, instante e temporada confirmada.
4. Persistir resultado em transação no encerramento vitorioso, com idempotência para evitar duplicação em reconexões/callbacks repetidos.
5. Criar consultas separadas para ranking local e cross-server apenas quando houver infraestrutura/dados cross-server reais.
6. Manter respostas vazias enquanto não houver dados verificáveis. Não gerar nomes, vitórias, pontuações ou tempos artificiais.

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
