# Matriz de posições dos templates de equipamento — Flash x Go

## Escopo e método

Auditoria documental, sem alteração de regras de jogo. O seed versionado `supabase/seeds/data_tbl_equipt_template.sql` foi examinado: 1.875 registros de `data_tbl_equipt_template`, com contagem por `position`. Os valores foram cruzados com `GamePredef.as`, `CharactorInfoPanel.as`, `internal/domain/item/item.go`, `service.go` e handlers de aparência.

## Contrato explícito do cliente Flash

Em `docs/client/predef/GamePredef.as`:

- `SLOT_SID_EQUIP = [1, 22]`: intervalo inclusivo de 1 a 22.
- `SLOT_SID_DRESS = 21`; `SLOT_SID_WING = 22`.
- `MW_MAIN_POSITION = {15:true}`.
- `MW_SUB_POSITION = {16:true, 17:true, 18:true, 19:true, 20:true}`.
- `EQUIP_POSITION` nomeia posições 1 a 22 e também 50 a 57.
- Faixa de equipamento de mascote é separada: `SLOT_SID_PET_EQUIP = [1000,1200]`.

Em `CharactorInfoPanel.as`:

- O loop de slots do personagem percorre 1..22, mas associa diretamente os componentes visuais somente para índices 1..14, 21 e 22.
- O índice 15 é tratado como `islotMain`.
- Os índices 16..20 são tratados como `islot1`.. `islot5` em `updateGodEquipt()`.

## Distribuição real no seed

Total analisado: **1.875 templates**.

| Position | Quantidade | Classificação demonstrada pelo cliente / tabela |
|---:|---:|---|
| 1 | 97 | Slot visual do personagem |
| 2 | 97 | Slot visual do personagem |
| 3 | 102 | Slot visual do personagem |
| 4 | 97 | Slot visual do personagem |
| 5 | 97 | Slot visual do personagem |
| 6 | 33 | Slot visual do personagem |
| 7 | 102 | Slot visual do personagem |
| 8 | 34 | Slot visual do personagem |
| 9 | 37 | Slot visual do personagem |
| 10 | 97 | Slot visual do personagem |
| 11 | 33 | Slot visual do personagem |
| 12 | 97 | Slot visual do personagem; precisa confirmar a regra Go |
| 13 | 18 | Ferramentas de coleta (`kind=12`) |
| 14 | 90 | Flyer/montaria (`kind=10`) |
| 15 | 6 | Arma mágica principal (`kind=8`) |
| 16–20 | 3 cada | Cinco subposições de arma mágica (`kind=8`) |
| 21 | 238 | Roupa / dress (`kind=11`) |
| 22 | 10 | Asas (`kind=13`) |
| 50–55 | 18 cada | Equipamentos de mascote (`kind=9`) |
| 56–57 | 232 cada | Equipamentos de mascote tipo dragão (`kind=9`) |

A distribuição total por faixa é: posições 1–12 = 923; 13–14 = 108; 15–20 = 18; 21–22 = 248; 50–57 = 572; total = 1.875.

## Achados no servidor Go

### 1. O domínio enumera somente 11 slots principais

`internal/domain/item/item.go` define `EquipSlotWeapon` até `EquipSlotCape` nos índices 0..10 e `EquipSlotMax=11`. Isso não descreve por si só todas as posições do cliente. Não se deve aumentar esse limite automaticamente: posições 13..22 e 50..57 têm semânticas específicas no cliente e/ou outro fluxo.

### 2. A conversão SID cobre 1..22, mas a documentação contém erro de limite

`CalculateSID()` retorna `1 + SlotIndex`; `ParseSID()` aceita SIDs 1..22. O comentário próximo diz “1-21”, embora o intervalo inclusivo de `SLOT_SID_EQUIP=[1,22]` seja 1..22. É uma inconsistência documental comprovada; não altera comportamento por si só.

### 3. Auto-equip converte position em índice interno

`internal/application/item/service.go` usa `EquipSlot(int(tpl.Position)-1)`. Há tratamento específico para posição 8 (dois anéis). Essa conversão é genérica e precisa ser testada contra posições especiais, principalmente 12..22, antes de qualquer mudança.

### 4. Aparência tem handlers específicos

`internal/presentation/rtmp/handlers/item/appearance.go` reconhece posições 3 (arma), 14 (flyer), 21 (dress) e 22 (wing). A posição 13 (coleta), 15..20 (arma mágica) e 50..57 (mascotes) não devem ser confundidas com esses callbacks de aparência.

## Riscos que exigem teste, não correção especulativa

- Posição 12 existe em 97 templates, mas não há membro correspondente na enumeração `EquipSlot` atual (0..10). Identificar seu significado funcional e seu caminho de equipar/desequipar.
- A conversão genérica `position - 1` também alcança índices 11..21. Confirmar quais operações realmente devem persistir em `SlotTypeEquipped` e quais usam fluxos próprios.
- Posições 50..57 são equipamento de mascote e devem permanecer no modelo/faixa próprios; não devem ser deslocadas para slots do personagem.
- Confirmar a montagem do payload inicial de `equiptList` e os fluxos de login/reconexão para garantir que cada item chegue ao componente ActionScript correto.

## Próxima validação técnica

1. Rastrear a montagem de `equiptList` no servidor e a montagem da lista de equipamentos no login.
2. Conferir o significado de posição 12 com o cliente original e os templates de origem.
3. Adicionar testes de contrato para cada faixa de posição: 1..12, 13..14, 15..20, 21..22 e 50..57.
4. Testar equipar, substituir, desequipar, persistir e reconectar sem alterar dados reais.
5. Corrigir apenas divergências demonstradas por evidência de ponta a ponta.

## Critério de conclusão

Para cada posição usada nos 1.875 templates, demonstrar o caminho template → regra de equipar → armazenamento/slot → SID/payload → consumidor ActionScript → callback visual aplicável. A auditoria não autoriza ainda migração de dados ou alteração de produção.
