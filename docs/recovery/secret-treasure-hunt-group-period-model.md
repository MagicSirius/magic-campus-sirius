# Aventura Secreta — auditoria de grupos, períodos e escopo dos rankings

Status: auditoria documental do cliente Flash, do esquema de persistência e das operações de NPC. Nenhum grupo, período ou ranking foi criado.

## 1. Confirmação do merge anterior

A PR #514 foi integrada à `main` pelo commit `1ee7eee736e5cd0356827840d23233a89c15c571`.

## 2. O que o cliente realmente prova sobre grupo

A única referência de elegibilidade de grupo encontrada no fluxo de entrada é o booleano `group` retornado por `sthPlayIsInGroup`. O cliente:
1. valida `openflag`;
2. exige que o personagem esteja na linha 1;
3. valida `group`;
4. abre o painel.

Não há no fluxo de entrada uma lista de membros, criação de grupo, convite, líder, limite de participantes, código de grupo ou RPC de inscrição. A lista de amigos online é carregada em outro contexto, exclusivamente para pedir ajuda quando o personagem está imobilizado; isso não prova que o evento seja em grupo.

Conclusão: não é seguro interpretar `group=true` como “está em party”, nem como “grupo de evento válido”. A semântica do campo continua desconhecida até obter código de servidor ou trace do gate original.

## 3. Canal 1 é uma condição separada

O Flash verifica `lineInfo.id == 1` localmente, entre `openflag` e `group`. Essa checagem não faz parte do booleano `group`. Se a restrição for confirmada para a versão Sirius, o servidor deverá validar o canal da sessão autenticada em cada RPC relevante, não confiar no bloqueio do cliente.

## 4. Ranking não comprova ranking por grupo

O Flash tem duas consultas separadas:
- `getSTHScoreRank` → `rank/name/score`;
- `getSTHSpeedRank` → `rank/name/time`.

Não envia argumentos de grupo, período ou servidor nesses RPCs. Isso não permite concluir se o ranking é global, por servidor, por grupo, por personagem ou por conta. A ausência de argumentos também não prova ranking global: o servidor pode derivar o escopo da sessão/estado interno.

Não há no cliente um contrato de equipe ou um campo de grupo nas linhas de ranking documentadas.

## 5. Esquema Sirius já preparado: período e rodada individual

A migration `20261206150000_secret_treasure_hunt_rankings_claims.sql` define quatro tabelas:
- `secret_treasure_hunt_periods`: chave, início/fim, status e instante de finalização;
- `secret_treasure_hunt_runs`: uma rodada associada a um personagem e período, com início/fim, tempo, score e status;
- `secret_treasure_hunt_rankings`: snapshots por período e categoria, vinculados a personagem e rodada;
- `secret_treasure_hunt_reward_claims`: uma reivindicação por personagem/período/categoria.

O esquema atual modela pontuação e velocidade por personagem, sem entidade de grupo/equipe. Isso é uma decisão provisória de persistência, não evidência da regra original. A migration é fundação de armazenamento; não define calendário, inscrição, escopo nem algoritmo de ranking.

Não criar colunas ou tabelas de grupo antes de confirmar que o evento realmente ranqueia equipes.

## 6. NPC 2351 e inscrição

O NPC 2351 possui quatro ações de diálogo:
- `enter_secret_realm`;
- `receive_ranking_reward`;
- `receive_speed_ranking_reward`;
- `secret_realm_guide`.

As ações de prêmio têm finalidade de resgate, não constituem prova de inscrição. A ação `enter_secret_realm` atualmente informa que a entrada está desabilitada. Não foi encontrado fluxo cliente que envie um pedido de inscrição, escolha de grupo ou criação de equipe ao NPC.

## 7. Matriz de evidências e perguntas abertas

| Pergunta | Evidência atual | Estado |
|---|---|---|
| O evento exige party? | Só existe o booleano `group` no gate | Desconhecido |
| O evento cria equipe própria? | Nenhuma operação de criação/convite no fluxo do painel | Não comprovado |
| A linha 1 é obrigatória? | Checagem direta no Flash | Confirmado como bloqueio de UI |
| Ranking é por personagem? | RPC sem argumentos e schema Sirius por personagem | Provável no desenho atual, não provado no original |
| Ranking é global/servidor/grupo? | Nenhum escopo explícito no cliente | Desconhecido |
| Há inscrição via NPC 2351? | Ação de entrada existe, mas sem implementação original | Não comprovado |
| Período é semanal? | Anúncio de 2015 descreve ranking semanal | Histórico, não regra atual |
| Período fecha quarta-feira 24:00? | Anúncio de 2015 | Histórico; timezone não definido |

## 8. Recomendações para não criar incompatibilidade

1. Manter `group=false` no gate de produção até descobrir a semântica.
2. Não exigir party convencional sem evidência.
3. Não criar grupo de evento ou inscrição artificial.
4. Não alterar o schema de rankings para grupo/equipe ainda.
5. Não interpretar a lista de amigos de ajuda como participantes do evento.
6. Não definir ranking global ou por servidor por conveniência.
7. Manter o calendário sem períodos ativos até uma agenda válida ser aprovada.
8. Ao recuperar o servidor original, registrar o escopo do ranking como uma regra explícita e testável.

## 9. Próxima investigação

A próxima busca deve procurar fontes do lado servidor para:
- implementação de `sthPlayIsInGroup`;
- leitura do ID da linha e contexto de grupo;
- rotina que alimenta os dois rankings;
- chave usada para particionar os resultados;
- criação/fechamento de períodos;
- ação `enter_secret_realm` do NPC 2351.

Se nenhuma implementação ou trace for encontrado, a decisão de produto (individual ou em equipe; escopo global ou por servidor; calendário e elegibilidade) deverá ser confirmada antes de codificar. Não inferir esses valores dos nomes dos campos.

## Fontes internas

- `docs/client/view/view/compDragable/SecretTreasureHuntPanel.as`
- `docs/recovery/secret-treasure-hunt-entry-eligibility.md`
- `docs/recovery/secret-treasure-hunt-gameplay-rpc-audit.md`
- `docs/recovery/secret-treasure-hunt-wire-contract.md`
- `docs/recovery/secret-treasure-hunt-lezi-rules.md`
- `docs/recovery/secret-treasure-hunt-reward-item-and-encounter-audit.md`
- `supabase/migrations/20261206150000_secret_treasure_hunt_rankings_claims.sql`

## Escopo

Documentação somente. Nenhum RPC, regra de grupo, período, ranking, NPC, migration ou configuração de produção foi alterado.
