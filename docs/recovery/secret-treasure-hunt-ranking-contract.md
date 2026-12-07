# Aventura Secreta — contrato de ranking, prêmios e conquistas

Status: consolidação documental de contratos do cliente Flash, tabelas de prêmios e conquistas existentes no Sirius. Não implementa cálculo de score/tempo nem finalização de rodada.

## 1. Confirmação do merge anterior

A PR #509 foi integrada à `main` pelo commit `688e860b079911d656e66a8e5d488c8ef90b09be`.

## 2. Dois rankings distintos no cliente

O Flash chama dois RPCs sem argumentos:
- `getSTHScoreRank` → callback `onGetSTHScoreRank(rows)`;
- `getSTHSpeedRank` → callback `onGetSTHSpeedRank(rows)`.

O cliente atribui os arrays diretamente aos DataGrids. Os campos declarados são:

| Categoria | Campos | Unidade / significado |
|---|---|---|
| Pontuação | `rank`, `name`, `score` | Colocação, nome do personagem, pontuação acumulada |
| Velocidade | `rank`, `name`, `time` | Colocação, nome do personagem, tempo em segundos |

A interface confirma tempo em segundos pelo cabeçalho `Th.gian(giây)`. Ela não determina número de linhas, janela de apuração, precisão decimal, critério de desempate ou escopo entre servidores.

No Sirius, os handlers de leitura já estão registrados e consultam somente o último período finalizado. Eles não calculam nem publicam rankings. Sem período finalizado, não existe resultado legítimo a exibir.

## 3. Pacotes de prêmio identificados

Os itens de pacote e seus conteúdos foram cruzados com os registros de `data.data_tbl_item_award`. Cada componente está marcado como garantido (rate 100 e `payload.guaranteed=true`).

| Pacote | Categoria | Posição | Conteúdo confirmado |
|---:|---|---:|---|
| 5290 | Pontuação | 1º | 200 Cristais do Reino Real + 35 Pedras do Contrato + 35 Cristais Mágicos do Caos + 35 Poeiras Infinitas + 5 Cristais do Reino Divino |
| 5291 | Pontuação | 2º | 200 + 30 + 30 + 30 + 3, na mesma ordem |
| 5292 | Pontuação | 3º | 100 + 25 + 25 + 25 + 2 |
| 5293 | Pontuação | 4º–10º | 100 + 20 + 20 + 20; sem Cristal do Reino Divino |
| 5294 | Velocidade | 1º | Mesmo conteúdo do pacote 5290 |
| 5295 | Velocidade | 2º | Mesmo conteúdo do pacote 5291 |
| 5296 | Velocidade | 3º | Mesmo conteúdo do pacote 5292 |
| 5297 | Velocidade | 4º–10º | Mesmo conteúdo do pacote 5293 |

A primeira quantidade é moeda `realSoulCrystal` (currency ID 227), não item-template 227. Os demais componentes são itens de inventário. A composição dos oito pacotes está confirmada; a política de período/eligibilidade atual ainda não está.

## 4. Conquistas existentes para a atividade

A consulta de produção às conquistas 6401–6408 confirmou oito modelos ativos, todos da categoria 507, com uma exigência cada:

| ID | Condição descrita | Pontos de conquista |
|---:|---|---:|
| 6401 | Top 10 no ranking de pontuação | 10 |
| 6402 | 3º lugar no ranking de pontuação | 20 |
| 6403 | 2º lugar no ranking de pontuação | 30 |
| 6404 | 1º lugar no ranking de pontuação | 40 |
| 6405 | Concluir uma rodada em até 30 minutos | 10 |
| 6406 | Concluir uma rodada em até 20 minutos | 20 |
| 6407 | Concluir uma rodada em até 10 minutos | 30 |
| 6408 | Concluir uma rodada em até 5 minutos | 40 |

Os hooks `OnSecretTreasureHuntScoreRanked` e `OnSecretTreasureHuntFinished` já existem na camada de conquistas. Eles não devem ser chamados pelo cliente nem por um callback não validado: só depois de o servidor finalizar um ranking oficial ou uma rodada com tempo confiável.

## 5. Segurança e consistência do ranking

A leitura de ranking deve:
- retornar somente snapshots finalizados;
- manter score e velocidade separados;
- usar `rank`, `name`, `score` ou `time` exatamente como o Flash espera;
- não fabricar uma lista vazia de sucesso quando a persistência falhar;
- não publicar dados de períodos em andamento.

A entrega do pacote deve:
- consultar a posição do personagem no snapshot finalizado;
- escolher o pacote pela categoria e colocação (1–3 e 4–10);
- bloquear nova reivindicação quando já estiver concedida ou pendente;
- inserir os componentes do pacote e marcar a reivindicação como concedida na mesma transação;
- emitir os callbacks de inventário somente após commit.

A implementação transacional de resgate no NPC 2351 e a elegibilidade read-only já foram documentadas no relatório de recompensas. Esta auditoria não substitui seus testes nem cria períodos/rankings.

## 6. O que ainda não pode ser inferido

Ainda falta fonte de servidor/trace para:
1. fórmula de pontuação por movimento, evento, batalha ou baú;
2. início e fim do cronômetro de velocidade;
3. se velocidade mede uma única rodada, tentativas ou melhor tempo;
4. desempates e ordenação de nomes iguais;
5. limite e tamanho de cada ranking;
6. frequência e fuso do fechamento do período;
7. elegibilidade e regra de reivindicação por personagem/conta;
8. como rodadas incompletas, falhas e auto-play afetam score/tempo.

Os valores históricos do anúncio de 2015 e os pacotes atuais concordam nos tiers de prêmio, mas não comprovam o calendário atual nem a regra completa da versão 2020.

## 7. Próxima implementação válida

Quando o contrato de rodada estiver comprovado, implementar o finalizador como transação autoritativa: concluir a rodada, gravar score/tempo, atualizar os hooks de conquista, fechar o período quando aplicável, gerar snapshots imutáveis e só então permitir leitura/resgate. Até lá, manter o gate fechado e não inserir linhas artificiais de ranking.

## Fontes internas

- `docs/client/view/view/compDragable/SecretTreasureHuntPanel.as`
- `internal/presentation/rtmp/handlers/activity/secret_treasure_hunt_ranking.go`
- `docs/recovery/secret-treasure-hunt-reward-item-and-encounter-audit.md`
- `docs/recovery/secret-treasure-hunt-board-achievement-audit.md`
- `supabase/migrations/20261206150000_secret_treasure_hunt_rankings_claims.sql`
- `supabase/seeds/data_tbl_achievement.sql`
