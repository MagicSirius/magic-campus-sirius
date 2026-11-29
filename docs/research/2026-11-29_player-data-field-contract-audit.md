# Auditoria campo a campo — Player.data × payload Go

**Data:** 2026-11-29  
**Base:** `main` após PR #24 (`8ab9fe37aa72e7c5a5e48440798b84f1f5c93631`)  
**Escopo:** leitura direta de `Creature.data`, `Charactor.data`, `Player.data` e do builder `buildOnChooseCharactorPayload`.

## 1. Como o cliente consome os dados

- `Creature.data` percorre todas as propriedades recebidas e só atribui aquelas para as quais o objeto ActionScript possui uma propriedade própria (`hasOwnProperty`). Portanto, nomes exatos são essenciais.
- `Charactor.data` chama o setter base e calcula `levelRe` a partir de `expRe`; também lê `decoInfo` e `prsUseId`.
- `Player.data` chama `Charactor.data` e depois lê explicitamente campos como `petPK`, `dogM`, `btPnt`, `cbM`, `lotooBagLength`, `lotteryBagLength`, `achPnt`, `paPnt`, `starPnt`, `soulPnt`, `threePvpPnt`, `elementPnt`, `npPnt`, `pvePoint`, `stoneSealPoint`, `activePetObject`, `dressInfo`, `medalExp`, `xmCandy`, `xcdsp`, `txkcp`, `dmbkp`, `tkyyhp`, `petguardout`, `petguardin`, `awakenLevel`, `awakenAdd`, `awakenPoint`, `awakenPointUsed`, `awakenPointDict`, `trainSoulLvl`, `trainSoulExp`, `contractPet`, `magiccystallimit`, `magiccystalpre`, `magiccystalrec`, `energyStone` e `newGrade`.

## 2. Comparação direta com o builder Go

| Propriedade lida pelo cliente | Evidência no builder Go inspecionado | Resultado |
|---|---|---|
| `petPK`, `dogM`, `btPnt`, `cbM`, `paPnt`, `starPnt`, `soulPnt`, `threePvpPnt`, `elementPnt`, `npPnt`, `pvePoint`, `stoneSealPoint` | Campos correspondentes presentes em `cData` | Correspondência nominal |
| `lotooBagLength`, `lotteryBagLength` | Valores iniciais e posterior atualização pelo `lottoService` | Correspondência nominal; verificar valor real com serviço |
| `xmCandy`, `xcdsp`, `petguardout`, `petguardin`, `magiccystallimit`, `magiccystalpre`, `magiccystalrec`, `energyStone`, `newGrade` | Campos correspondentes presentes em `cData` | Correspondência nominal |
| `activePetObject` | O trecho base de `cData` contém `showPetId` e `petList`; não contém a chave `activePetObject` nesse literal | Verificar se um blob ou etapa posterior injeta o campo; não alterar ainda |
| `medalExp`, `txkcp`, `dmbkp`, `tkyyhp`, `awakenLevel`, `awakenAdd`, `awakenPoint`, `awakenPointUsed`, `awakenPointDict`, `trainSoulLvl`, `trainSoulExp`, `contractPet` | Não aparecem no literal-base de `cData` consultado | Rastrear blobs/helpers e persistência antes de classificar como ausente |
| `achPnt` | Consumido pelo cliente; não aparece no literal-base apresentado na região principal do builder | Rastrear helpers e dados agregados |

A ausência no literal principal não prova ausência no payload final: `applyM4CDataBlobs`, `applyM6CDataScalars` e outros helpers alteram `cData` após sua criação. A verificação definitiva precisa seguir cada helper e os dados persistidos que o alimentam.

## 3. Tipos e serialização

O builder usa tipos Go variados: inteiros, `int64`, strings numéricas, booleanos, mapas e arrays. O ActionScript declara várias propriedades como `int` ou `Number`, e `Creature.data` atribui dinamicamente as propriedades existentes. Recomenda-se preservar os tipos já esperados e criar testes de contrato para os campos com conversões, valores grandes, nulos e zero.

Campos como `expRe` e atributos são serializados como strings no builder. Não normalizar para números sem conferir o cliente e o contrato AMF histórico.

## 4. Próxima verificação necessária

1. Abrir e auditar integralmente `applyM4CDataBlobs`, `applyM6CDataScalars`, `buildLoginBlobs` e helpers relacionados.
2. Verificar origem/persistência dos campos de despertar, treino de alma, medalha e mascote ativo.
3. Montar uma tabela completa de chaves do payload final versus propriedades ActionScript.
4. Adicionar testes table-driven que afirmem presença, tipo e comportamento para valores zero/nil e valores grandes.
5. Validar uma captura AMF/Ruffle real antes de qualquer correção funcional.

## 5. Conclusão

Há correspondência nominal confirmada para diversos campos centrais e moedas. Foram identificados campos que exigem rastreamento adicional — especialmente `activePetObject`, campos de medalha/despertar/treino e `achPnt`. Nenhum foi declarado defeituoso sem examinar os helpers que completam o payload.

Nenhuma alteração funcional foi feita no cliente, backend, banco ou Railway.
