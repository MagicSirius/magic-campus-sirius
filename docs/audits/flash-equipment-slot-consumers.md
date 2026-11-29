# Auditoria de consumidores de slots de equipamento do Flash

## Objetivo

Complementar a auditoria do contrato Go/Flash iniciada no PR #28, identificando como o cliente ActionScript consome a lista de equipamentos do personagem. Esta etapa é documental: não altera regras de equipar, banco de dados ou deploy.

## Evidências verificadas no cliente

Fonte: `docs/client/view/view/compDragable/CharactorInfoPanel.as`.

- A tela declara componentes visuais `equip1` a `equip14`, além de `equip21` e `equip22`.
- Ao carregar `equiptList`, o cliente copia `type`, `itemId` e `stackNum` para o componente `equip{índice}` quando o índice é até 14, ou corresponde a `GamePredef.SLOT_SID_DRESS` / `GamePredef.SLOT_SID_WING`.
- O cliente trata `equiptList[15]` separadamente em `islotMain`.
- A mesma tela lê `equiptList` em mais de um fluxo de atualização; portanto, não basta validar somente o DTO individual do item.

Fonte: `docs/client/view/view/comp/ItemSlotChaInfo.as`.

- O slot visual obtém os dados do item por `type` e `giid`.
- O estado de ativação de conjunto é consultado em `equipActiveList` usando a chave do slot calculada pelo cliente.

## Evidências verificadas no servidor

Fonte: `internal/domain/item/item.go`.

- O domínio define 11 posições principais: índices 0 a 10 (arma, mão secundária, capacete, peitoral, luvas, botas, colar, dois anéis, cinto e capa).
- `CalculateSID` converte as posições equipadas em SIDs começando em 1.
- Equipamentos de mascote usam a faixa SID 1001–1200, separada dos slots do personagem.

Fonte: `internal/application/item/service.go`.

- O auto-equip converte `EquiptTemplate.Position` (1-indexada) em índice interno subtraindo 1.
- A posição 8 recebe tratamento especial para distribuir anéis entre os índices 7 e 8.

Fonte: `internal/presentation/rtmp/handlers/item/appearance.go` e testes em `handler_test.go`.

- A posição 14 é tratada como flyer e dispara `onFlyerOn`.
- Arma, roupa e asa possuem callbacks visuais próprios.

## Matriz de compatibilidade conhecida

| Contrato | Estado |
|---|---|
| 11 posições principais no domínio Go | Confirmado |
| Conversão de posições principais para SID | Confirmado no código |
| Mascotes em SID 1001–1200 | Confirmado |
| Índices visuais Flash 1–14, 21 e 22 | Confirmado |
| Índice 15 tratado separadamente pelo Flash | Confirmado |
| Posição 14 como flyer no servidor | Confirmado |
| Correspondência completa entre todos os índices Flash, `EquiptTemplate.Position` e posições Go | Ainda precisa de cruzamento com os dados originais |
| Semântica de 21/22 e constantes DRESS/WING em todas as rotas do servidor | Ainda precisa de cruzamento com dados e callbacks |

## Riscos e próximos testes

1. Não ampliar `EquipSlotMax` nem alterar a enumeração apenas porque a interface declara mais componentes: alguns índices são slots visuais especiais e não necessariamente posições equipáveis comuns.
2. Extrair os valores de `GamePredef.SLOT_SID_DRESS`, `GamePredef.SLOT_SID_WING` e a montagem de `equiptList` no servidor.
3. Cruzar todas as posições encontradas em `TBL_EQUIPT_TEMPLATE` com a lógica de auto-equip, `CalculateSID`, `GetEquipment` e callbacks de aparência.
4. Acrescentar testes de contrato para cada posição comprovada, incluindo reconexão e atualização de aparência.
5. Só corrigir o código depois de estabelecer a correspondência com os dados originais do Luthebao.

## Critério de conclusão

A etapa só será considerada concluída quando cada posição de equipamento presente nos dados originais tiver um caminho demonstrado de ponta a ponta: template → posição interna → SID/índice enviado → consumidor ActionScript → callback visual (quando aplicável), com testes cobrindo equipar, substituir, desequipar e reconectar.
