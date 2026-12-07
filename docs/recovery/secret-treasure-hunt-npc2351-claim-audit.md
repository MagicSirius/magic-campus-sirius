# Aventura Secreta — auditoria atual do NPC 2351 e resgate de ranking

Status: revisão do código atualmente integrado à `main`. Documentação somente; nenhum prêmio foi concedido e nenhuma configuração de produção foi alterada.

## 1. Confirmação do merge anterior

A PR #515 foi integrada à `main` pelo commit `b11471904714e73a77fc2b8d8a7646dcba5cc14a`.

## 2. Menu do NPC 2351

O handler `npc_click.go` abre quatro opções:
- `enter_secret_realm` — Entrar no Reino Secreto;
- `receive_ranking_reward` — Resgatar recompensa do ranking de pontos;
- `receive_speed_ranking_reward` — Resgatar recompensa do ranking de velocidade;
- `secret_realm_guide` — Instruções.

O dispatch de `NpcScript` encaminha as quatro funções para `handleSecretTreasureHuntNPCAction`. Portanto, as ações não estão mais agrupadas em uma resposta genérica “em desenvolvimento”.

## 3. Estado real de cada ação

| Ação | Implementação atual | Limite |
|---|---|---|
| Entrar | Responde que a entrada não está habilitada | Não abre evento nem cria rodada |
| Resgatar ranking de pontos | Chama `RedeemSecretTreasureHuntReward(..., "score", ...)` | Exige período finalizado e posição persistida |
| Resgatar ranking de velocidade | Chama `RedeemSecretTreasureHuntReward(..., "speed", ...)` | Exige período finalizado e posição persistida |
| Instruções | Explica as duas categorias e os oito pacotes | Texto informativo, não prova elegibilidade |

**Correção importante em relação a descrições antigas:** o código de resgate já está implementado. Não é correto afirmar que os dois botões de prêmio estão incondicionalmente desabilitados. O fluxo tenta resgatar e só consegue conceder quando existe uma classificação persistida em um período finalizado e os serviços/tabelas necessários estão disponíveis. Sem essas linhas, a operação falha de forma fechada.

O texto inicial de indisponibilidade em `secretTreasureHuntNPCMessage` é substituído pela resposta da tentativa de resgate (sucesso, já resgatado, inelegível ou falha). A ação de entrada, por outro lado, continua explicitamente fechada.

## 4. Fluxo transacional de resgate já implementado

A chamada de resgate:
1. deriva o personagem da sessão autenticada no `NpcScript`;
2. valida `rankingType` como `score` ou `speed`;
3. entra em `RunInCharacterTransaction`, que bloqueia a linha canônica do personagem;
4. seleciona o período mais recente com `status='finalized'`;
5. carrega a posição do personagem na categoria pedida;
6. aceita somente posições 1–10;
7. escolhe o pacote correspondente (5290–5293 para pontos; 5294–5297 para velocidade);
8. cria uma reivindicação única em estado `pending`;
9. adiciona um pacote à bolsa com `ItemService.AddItemToSlot`, usando o mesmo contexto transacional;
10. marca a reivindicação como `granted` somente após a inserção do item;
11. depois do commit, envia `onAddItem`, `onAddCharactorSlot` e a mensagem do NPC.

A restrição única `(period_id, ranking_type, character_id)` impede resgates duplicados. Se a reivindicação já estiver `granted`, o handler informa que já foi retirada. Se estiver `pending`, não concede outra vez. Erros durante a inserção ou atualização devem reverter a transação inteira.

## 5. Mapeamento de pacotes

| Ranking | 1º | 2º | 3º | 4º–10º |
|---|---:|---:|---:|---:|
| Pontuação | 5290 | 5291 | 5292 | 5293 |
| Velocidade | 5294 | 5295 | 5296 | 5297 |

Os conteúdos desses pacotes foram conferidos nos dados de award: os componentes são garantidos. A auditoria do NPC não altera os pacotes nem concede prêmios retroativamente.

## 6. Cobertura de testes encontrada

Testes unitários existentes:
- mensagens das quatro ações e encaminhamento de ações desconhecidas;
- presença dos oito IDs de pacote no guia;
- mapeamento de posições 1, 2, 3, 4 e 10, incluindo rejeição de posições 0/11 e tipo desconhecido.

Não foi localizado teste de integração da transação de resgate cobrindo:
- ausência de período finalizado;
- personagem sem posição;
- resgate repetido;
- conflito concorrente;
- inventário cheio/falha de `AddItemToSlot`;
- rollback do item e do ledger;
- callback emitido somente após commit;
- execução com migrations aplicadas no banco de teste.

Portanto, o fluxo está implementado no código, mas o conjunto de testes visível não demonstra ainda todas as garantias transacionais de ponta a ponta.

## 7. Banco e produção: o que não foi confirmado

As migrations de períodos, rodadas, rankings, reivindicações e consulta de elegibilidade existem no repositório. A presença dos arquivos SQL no GitHub não prova que foram aplicados no Supabase de produção.

Também não há evidência nesta auditoria de:
- períodos finalizados reais;
- snapshots oficiais de pontuação/velocidade;
- execução do job de fechamento;
- inventários de jogadores alterados por resgate do NPC;
- validação em cliente Flash com um ranking legítimo.

Não inserir registros artificiais no banco de produção para simular uma classificação. Testes de concessão devem usar banco isolado e dados sintéticos.

## 8. Próximas verificações antes de considerar o resgate pronto

1. Confirmar migrations em ambiente de teste e validar constraints/RLS.
2. Adicionar testes de integração concorrentes para reivindicação e rollback.
3. Confirmar que o repositório de itens participa da transação compartilhada e que a atualização de cache só ocorre após commit.
4. Validar os callbacks com cliente Flash real, incluindo pacote do tipo 550 na bolsa.
5. Confirmar com uma rodada e snapshot legítimos que ranking e reivindicação usam o mesmo período.
6. Manter a entrada do evento fechada até existir calendário, elegibilidade, execução de rodada e finalização autoritativos.

## 9. Decisão desta etapa

O menu do NPC e o fluxo transacional de resgate já existem no código. A lacuna principal não é criar outra ação de NPC: é produzir períodos e rankings finais legítimos, validar as migrations e completar testes de integração do resgate.

Não ativar a entrada, não fabricar ranking e não executar resgate com dados de produção de teste.

## Fontes internas

- `internal/presentation/rtmp/handlers/npc/npc_click.go`
- `internal/presentation/rtmp/handlers/npc/npc_script.go`
- `internal/presentation/rtmp/handlers/npc/secret_treasure_hunt.go`
- `internal/presentation/rtmp/handlers/npc/secret_treasure_hunt_test.go`
- `internal/infrastructure/persistence/postgres/secret_treasure_hunt_rank_repository.go`
- `internal/infrastructure/persistence/postgres/secret_treasure_hunt_reward_claim_test.go`
- `internal/infrastructure/persistence/postgres/transaction_context.go`
- `internal/application/item/service.go`
- `supabase/migrations/20261206150000_secret_treasure_hunt_rankings_claims.sql`
- `supabase/migrations/20261206163000_secret_treasure_hunt_reward_eligibility.sql`

## Escopo

Auditoria documental. Nenhum handler, migration, período, ranking, reivindicação, item, inventário, calendário ou configuração de produção foi alterado.
