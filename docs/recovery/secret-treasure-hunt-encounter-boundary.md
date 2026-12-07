# Aventura Secreta — auditoria de encontros, armadilhas e recompensas dinâmicas

Status: auditoria de dados do cliente e dos exports Sirius. Documentação somente; nenhuma batalha, recompensa ou penalidade foi ativada.

## 1. Confirmação do merge anterior

A PR #511 foi integrada à `main` pelo commit `8e4c49fb67868bed130ef2394b344b35ac9b09ae`.

## 2. Tipos de evento e contrato visível

O catálogo `TBL_MEVENT_TYPE` contém:
- três tipos de marcador (início, fim e caminho);
- três baús;
- uma casa de batalha comum;
- três variantes de criatura especial que compartilham callback type 8;
- transferência espacial;
- prata;
- minijogo;
- EXP;
- mola;
- quatro armadilhas.

O callback do cliente distingue:
- type 7: resultado de batalha, value 1 vitória / 0 derrota;
- type 8: célula de criatura especial, mas sem contrato de inimigo;
- type 9: destino de transferência;
- type 10: quantidade de prata;
- type 12: quantidade de EXP;
- types 14–17: estados visuais de armadilhas.

Esses valores descrevem o payload que a interface apresenta, não demonstram que os dados recebidos sejam seguros para conceder prêmio. O servidor precisa calcular o resultado e validar qualquer valor antes de emitir callback.

## 3. Baús: o que os tooltips realmente dizem

| Definição | NPC visual | Conteúdo descrito no tooltip | Ausência crítica |
|---|---:|---|---|
| Baú pequeno (record 4 / callback 4) | 2343 | 100 Kết Tinh Thần Dụ e materiais nível 4, aleatórios | IDs, quantidades por item, probabilidades |
| Baú médio (record 5 / callback 5) | 2344 | 100 Kết Tinh Thần Dụ, materiais nível 5 e Tinh Hồn Linh Giáp, aleatórios | IDs, quantidades e pesos |
| Baú grande (record 6 / callback 6) | 2345 | grande quantidade de Kết Tinh Thần Dụ, gemas superiores e Tẩy Tủy Đan avançada | IDs, quantidades e pesos |

O cliente recebe um único `itemId` nos callbacks de baú 4–6. O callback 6 abre o painel final e bloqueia os controles manuais. Isso não revela a tabela de seleção, se o prêmio é um item ou pacote, nem a condição autoritativa de conclusão.

Os pacotes de ranking 5290–5297 são prêmios de ranking e não devem ser confundidos com drops dos baús do tabuleiro.

## 4. Criaturas especiais e batalha

As três definições de criatura usam NPCs visuais 2348, 2349 e 2350 e compartilham callback type 8. Os tooltips são narrativos. As linhas de NPC associadas foram identificadas como placeholders de apresentação no mapa virtual 999; `scriptOff` e `skill` não fornecem o script de encontro ou a composição da batalha.

A definição de batalha comum usa NPC visual 2347. O cliente consegue apresentar vitória/derrota pelo callback type 7, mas não foi encontrado no export:
- ID do monstro adversário;
- formação/grupo de inimigos;
- mapa/instância de combate;
- regra de vitória ou derrota;
- consumo de recursos;
- recompensa de vitória;
- penalidade e duração de derrota.

**Conclusão:** não reutilizar as criaturas 2347–2350 como inimigos de combate. São referências visuais do tabuleiro, não evidência de encounter configuration.

## 5. Prata e EXP

Os tooltips dizem apenas “quantidade aleatória” de notas de prata ou EXP. O callback espera um valor numérico. Não foram localizados ranges, tabelas de sorteio, limites por nível, multiplicadores VIP, caps ou fórmula de XP.

O mapa estático de 103 casas não contém as definições de prata (record 12) ou EXP (record 14). A existência no catálogo não significa que sejam alcançáveis na trilha estática. Podem ser inseridas por `nullGridMapData`, mas isso depende de estado calculado no servidor, cujo algoritmo ainda não foi encontrado.

## 6. Armadilhas e imobilização

Os quatro tooltips indicam imobilização:
- armadilha de laço/garra;
- poço;
- amarração;
- captura alienígena.

O cliente exibe mensagens e ícones diferentes. Outras telas mostram tempos divergentes de 2, 5 e 7 minutos, sem demonstrar o prazo autoritativo. Os RPCs de ajuda de amigo e liberação por Ouro aparecem no cliente, mas a validação do servidor, preço, cooldown, duração e elegibilidade ainda não estão recuperados.

Não codificar os valores de UI como regra. O estado deve ser persistido no servidor com deadline, motivo, autor e transição idempotente de liberação.

## 7. Dados comprovados versus ausentes

| Sistema | Comprovado | Ainda ausente |
|---|---|---|
| Baús | Famílias de conteúdo descritas e callback com item ID | Drop table, odds, quantidade, vinculação |
| Batalha | Callback de vitória/derrota | Inimigos, regras, combate e loot |
| Criaturas especiais | Três variantes visuais | Associação a encontro e recompensa |
| Prata | Callback com valor numérico | Range, fórmula e moeda exata |
| EXP | Callback com valor numérico | Range, fórmula, limites |
| Armadilhas | Quatro tipos e UI de imobilização | Duração/estado/condições/custos reais |
| Transferência | Callback com destino | Destinos e regras válidas |
| Mola | Callback de retorno | Regras de pontuação e efeitos secundários |

## 8. Fontes e conclusão

Fontes:
- `docs/database/game_data/TBL_MEVENT_TYPE.json`
- `docs/database/game_data/TBL_MEVENT_MAP.json`
- `docs/database/details/TBL_MEVENT_TYPE.md`
- `docs/client/view/view/compDragable/SecretTreasureHuntPanel.as`
- `docs/client/view/view/compDragable/SecretTreasureHuntPlayerView.as`
- `docs/recovery/secret-treasure-hunt-board-achievement-audit.md`
- `docs/recovery/secret-treasure-hunt-reward-item-and-encounter-audit.md`
- `docs/recovery/secret-treasure-hunt-wire-contract.md`

A fonte disponível permite especificar callbacks e interface, mas não fornece os dados de servidor necessários para implementar batalhas, baús, moedas, EXP ou penalidades. O próximo passo útil é obter um dump de servidor Lezi ou trace de uma sessão original, sobretudo dos payloads emitidos para os callbacks 4–8, 10, 12 e 14–17. Até lá, manter os RPCs de gameplay não registrados e o gate fechado.
