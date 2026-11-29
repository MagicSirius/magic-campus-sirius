# Fluxo de `equiptList`: login, slots e separação de equipamento de mascote

## Caminho confirmado de login

1. `internal/presentation/rtmp/handlers/auth/characters.go`, em `buildShowCharacterInfoPayload`, inicializa `equiptList` e chama `itemService.BuildCharacterAppearance(ctx, char.ID, char.Gender)`.
2. `internal/application/item/appearance.go`, em `BuildCharacterAppearance`, chama `GetEquipment`, percorre os itens equipados do personagem e insere cada DTO em `EquiptList` usando a chave `strconv.Itoa(equippedItem.CalculateSID())`.
3. O mesmo método consulta o template para derivar somente os recursos visuais especiais atualmente implementados: arma (posição 3), flyer (14), dress (21) e wing (22).
4. O payload de `buildShowCharacterInfoPayload` devolve `equiptList` ao cliente Flash.
5. `docs/client/view/view/compDragable/CharactorInfoPanel.as` consome os índices 1..14, 21 e 22 em slots visuais comuns; índice 15 e índices 16..20 seguem a rotina `updateGodEquipt()`.

## Resultado da verificação

- O caminho de login não remapeia o slot a partir do template: a chave de saída vem do `SlotIndex` persistido por `CalculateSID()`.
- A operação de auto-equip em `internal/application/item/service.go` calcula `equipSlot = Position - 1`. Isso alinha o índice persistido com a posição do template para esse caminho.
- Quando `EquipItem` recebe um slot explícito não negativo, o trecho inspecionado não valida se o slot informado corresponde à posição permitida pelo template. É uma lacuna de validação a cobrir; não foi alterada nesta etapa.
- Posições 50..57 não fazem parte do `equiptList` de personagem: `GetEquipment` consulta `FindEquipped` (SlotTypeEquipped), enquanto `internal/application/pet/equipment.go` valida `kind=9`, posição 50..57 e move os itens para `SlotTypePetEquipped`. O handler de mascotes envia callbacks próprios `onUpdatePet`, `onPetEquipOn` e `onPetEquipOff`.
- A posição 12 está presente nos templates e, se armazenada como `SlotTypeEquipped` com `SlotIndex=11`, o caminho de aparência gera SID 12 e a envia no mapa. O cliente percorre a faixa até 22; a identificação funcional exata do componente/uso da posição 12 ainda precisa ser confirmada na lógica ActionScript de equipar e no template de origem.

## Teste de contrato adicionado

`internal/application/item/appearance_contract_test.go` verifica:

- todos os 22 índices do equipamento de personagem são enviados com seus respectivos IDs;
- a posição 12 não é descartada na montagem de `equiptList`;
- recursos visuais especiais de arma, flyer, dress e wing continuam corretos;
- equipamentos de mascote em `SlotTypePetEquipped` não vazam para o mapa de equipamento do personagem.

## Pendências antes de corrigir regras

1. Localizar no ActionScript a RPC de equipar e confirmar o significado da posição 12.
2. Definir uma validação server-side para impedir equipar um template em posição incompatível, sem bloquear os slots especiais válidos.
3. Acrescentar testes para tentativa de equipar item em slot incompatível, substituição e desequipamento.
4. Confirmar que login, atualização em tempo real e reconexão usam a mesma convenção de SID.
5. Executar CI e revisar o comportamento antes de qualquer deploy.

## Segurança

Esta etapa acrescenta teste e documentação. Não modifica dados de personagens, templates, banco, regras funcionais, segredos ou ambiente de produção.
