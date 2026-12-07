# Aventura Secreta — auditoria de entrada, canal e elegibilidade

Status: auditoria do fluxo de entrada do cliente Flash, gate RTMP atual e regra histórica oficial. Nenhuma regra de elegibilidade ou calendário foi alterada.

## 1. Confirmação do merge anterior

A PR #513 foi integrada à `main` pelo commit `2ba790aa0125df4763f967dfbe0bb421fd845c45`.

## 2. Ordem de validação no cliente

O método `SecretTreasureHuntPanel.showPanel()` chama primeiro `sthPlayIsInGroup()`. O callback `ifShowPanel(payload)` aplica as seguintes verificações, nesta ordem:

1. `payload.openflag` deve ser verdadeiro; caso contrário, mostra “evento não aberto”.
2. O ID da linha atual deve ser exatamente 1; caso contrário, mostra a mensagem localizada de canal incorreto.
3. `payload.group` deve ser verdadeiro; caso contrário, mostra “estado de grupo não pode entrar”.
4. Só então chama `initView()` e torna o painel visível.

O cliente não revela o algoritmo que produz `group`, nem se isso significa grupo de evento, grupo de servidor, equipe, inscrição ou outra elegibilidade. O nome do campo não basta para inferir a regra.

## 3. Estado atual do Sirius

O handler atual de `sthPlayIsInGroup` retorna exatamente dois booleanos:
- padrão: `openflag=false`, `group=false`;
- quando `SIRIUS_SECRET_TREASURE_HUNT_TEST_MODE=true`: ambos passam a true, somente para permitir inspeção visual do painel.

O modo de teste não habilita movimento: o estado do painel é ajustado para `CanPlay=false` e `Play=false` na resposta. A função não persiste essa alteração de estado. O gate continua sendo apenas compatibilidade de interface, não um calendário ou sistema real de grupos.

O teste automatizado cobre:
- gate fechado por padrão;
- abertura somente com o valor explícito `true`;
- rejeição de valores alternativos como `1`, `yes` e `TRUE-ish`;
- preservação dos saldos de dados enquanto movimento permanece desativado.

## 4. Canal 1

A exigência de canal 1 é aplicada pelo próprio cliente depois de `openflag=true`. Não há evidência recuperada de que o servidor original usasse esse canal como único critério de elegibilidade; sabemos apenas que o cliente analisado bloqueia a interface em outras linhas.

Antes de implementar, confirmar:
- se o servidor deve rejeitar RPCs de gameplay quando o personagem não estiver no canal 1;
- como o ID da linha é obtido e validado no backend;
- o comportamento de reconexão/migração de canal;
- se a restrição vale para todas as regiões/servidores.

Não confiar apenas no bloqueio do Flash. Se o canal 1 for requisito real, validá-lo no servidor em toda operação de gameplay.

## 5. Nível mínimo e anúncio histórico

A publicação oficial MC.Lezi de 03/06/2015 registra nível mínimo 50 para aquela edição do evento. Ela não prova que a edição do cliente 2020 manteve o mesmo limite. O cliente descompilado e os exports atuais analisados não forneceram uma regra versionada de nível mínimo.

Portanto, nível 50 é uma regra histórica candidata, não um requisito aprovado para o Sirius.

## 6. Calendário e fuso horário

A mesma publicação histórica descreve uma janela de 04/06/2015 a 10/06/2015 e fechamento semanal de rankings na quarta-feira às 24:00. Esses valores pertencem à edição de 2015; não devem ser reutilizados como agenda Sirius.

Não foi encontrada fonte autoritativa para:
- dias e horários de abertura atuais;
- duração da janela;
- timezone;
- periodicidade e momento do fechamento;
- regras de manutenção/pausa;
- relação entre janela de entrada e período de ranking.

O calendário deve ser configurável e persistido no servidor, mas os valores só podem ser preenchidos depois de confirmação da regra desejada/versão original.

## 7. O que é necessário para substituir o gate de compatibilidade

O futuro serviço de elegibilidade deve retornar `openflag` e `group` a partir de uma única avaliação autoritativa, com:
- janela do evento ativa no timezone configurado;
- personagem autenticado e elegível;
- canal/instância permitido, se confirmado;
- estado de grupo/inscrição verificado por regra explícita;
- bloqueio de manutenção ou encerramento, se aplicável.

Cada RPC de gameplay deverá revalidar a elegibilidade no servidor; não basta validar somente ao abrir o painel. O valor `group` não deve ser definido como true apenas para contornar a mensagem do cliente.

## 8. Matriz de evidências

| Regra | Fonte | Estado |
|---|---|---|
| `openflag` obrigatório | Cliente Flash | Confirmado |
| `group` obrigatório | Cliente Flash | Confirmado; sem semântica recuperada |
| Canal 1 | Cliente Flash | Confirmado como bloqueio de UI |
| Nível 50+ | Anúncio MC.Lezi de 2015 | Histórico; não validado para versão 2020 |
| Janela 04–10/06/2015 | Anúncio MC.Lezi de 2015 | Histórica; não reutilizar |
| Quarta-feira 24:00 | Anúncio MC.Lezi de 2015 | Histórico; timezone não especificado |
| Agenda atual Sirius | Nenhuma fonte autoritativa | Pendente |
| Regra atual de grupo | Nenhuma fonte autoritativa | Pendente |

## 9. Próxima etapa

Obter confirmação da regra atual de calendário e de grupo ou localizar configuração/trace do servidor Lezi correspondente à versão 2020. Só então implementar o gate de elegibilidade. Até lá, manter `openflag=false` e `group=false` em produção, sem alterar a variável de teste.

## Fontes internas

- `docs/client/view/view/compDragable/SecretTreasureHuntPanel.as`
- `internal/presentation/rtmp/handlers/activity/secret_treasure_hunt_gate.go`
- `internal/presentation/rtmp/handlers/activity/secret_treasure_hunt_gate_test.go`
- `docs/recovery/secret-treasure-hunt-lezi-rules.md`
- `docs/recovery/secret-treasure-hunt-wire-contract.md`
- `docs/recovery/secret-treasure-hunt-gameplay-rpc-audit.md`

## Escopo

Documentação somente. Nenhuma regra de calendário, elegibilidade, nível, canal, grupo, gate, handler, migration ou configuração de produção foi modificada.
