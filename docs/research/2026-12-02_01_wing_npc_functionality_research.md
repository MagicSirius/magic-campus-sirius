# Wing NPC functionality — source audit (2026-12-02)

## Scope and evidence

Target: NPC 1571, currently localized in Sirius as **Emissário das Asas**, with direct shop ID 87.

Verified live DB row:
- `data.data_tbl_npc.id=1571`
- `name=Emissário das Asas`
- `shop_id=87`
- `type=1`
- `func_info=null`

The Flash client already contains the wing panels and calls their server RPCs. The NPC/shop is not enough by itself: the client panel's operations need server-side implementations and authoritative game-data rules.

## Confirmed Flash RPC contract

Extracted from the decompiled, read-only client sources under `docs/client/view/view/compDragable/`.

| RPC | Client arguments observed | UI function |
|---|---|---|
| `getStarNum` | equipment instance slot ID | Load current wing star count |
| `addWingStar` | star amount, wing slot ID, star-material slot ID, max-attempt count | Add wing stars |
| `addWingHole` | wing slot ID, hole-material slot ID | Unlock wing socket |
| `changeWingBind` | wing slot ID, binding-material slot ID | Change binding |
| `changeWingPrefix` | object `{e: wingSlotId, i: materialSlotId}` | Change wing prefix |
| `wingJoin` | main wing slot ID, object `{w1,w2,w3,w4}` with four secondary wing slot IDs | Synthesize wings |
| `wingSeniorJoin` | main wing slot ID, array of selected secondary wing slot IDs | Advanced synthesis |
| `newWingAdvanced` | selected critical/stat option, amount | Advanced wing growth |
| `addWingFeather` | wing slot ID, feather-position map | Add feathers |
| `getFeatherData` | wing slot ID | Load feather layout |
| `featherUpdate` | feather slot ID, lucky-item slot ID, lucky-item amount, one-at-a-time flag, temp-bag flag | Upgrade feather |
| `featherDel` | wing slot ID, feather index | Remove feather |
| `featherMix` | recipe/formula slot object, feather slot descriptors, lucky-item slot ID, lucky-item amount, lucky-bound flag | Synthesize feathers |
| `changeWingRes` | appearance option index | Change wing appearance |

Additional confirmed client details:
- The wing function panel filters wing equipment by `kind=13`.
- NPC shop 87 is the source for wing-related shop items.
- The panel uses item templates 2937 (Pena da Fênix), 2843 (Fragmento de Asa), 2907 (Pena de Diamante), 2906 (Pena de Ascensão Estelar), 3021 (Pena da Bênção), and 3017 (Pena de Bênção Avançada) in its material filters.
- The advanced synthesis UI enforces at least four secondary wings client-side and uses quality-specific limits/probabilities from Flash `GamePredef`; the server must independently validate these.
- The client has a change-color panel which calls `onSureChangeWingColor(color)`; this callback/request must be traced before enabling that menu action.

## Constants recovered from the original Flash predefinition

Source: `docs/client/predef/GamePredef.as` (read-only; exact lines noted below).

| Rule | Original value |
|---|---|
| Normal synthesis success by consumed wing slot (four slots) | `[100, 80, 50, 30]` |
| Synthesis quality reduction on failure | `5` |
| Prefix material | item template `2937`; required amount by quality: quality 3 → 5, quality 4 → 15 |
| Binding material | item template `2843`; quantity 10 |
| Socket material | item template `2907`; amount by current socket count: 0 → 1, 1 → 5, 2 → 25, 3 → 125, 4 → 625 |
| Socket cap by wing quality | qualities 0/1/2 → 22; quality 3 → 33; quality 4 → 55 |
| Wing star material | item template `2906` |
| Advanced synthesis | minimum 4 secondary wings; max 10 at quality 2 and 16 at quality 3 |
| Feather upgrade base chance by level key | 0 → 100%, 1 → 90%, 2 → 75%, 3 → 55% |
| Feather upgrade chance bonus | +5 and +10 percentage points, based on the two lucky materials |
| Feather lucky materials | `3021` and `3017` |
| Feather synthesis chance | quality key 2 → 60%, 3 → 30% |
| Feather removal cost | `[25,000, 125,000, 700,000, 4,500,000, 40,000,000]` |

The advanced-synthesis quality-2 chance table is: 4→50, 5→53, 6→58, 7→65, 8→74, 9→85, 10→100. Quality-3 is: 4→30, 5→33, 6→36, 7→40, 8→44, 9→49, 10→54, 11→60, 12→66, 13→73, 14→81, 15→90, 16→100. These are client constants and must be independently validated against the server's item/quality semantics before porting.

Feather property IDs 1–22 are declared in `GamePredef.as:1384–1405`: attack, magic attack, hit, critical, defence, anti-critical, HP, MP, speed, reborn, confusion, dizzy, poison, rage, sleep, light, and their six resistance properties.

Important limitation: these constants are not a complete algorithm. The exact wing/feather property serialization, random roll, material-consumption rules, result callbacks, and persistent instance field mapping still need to be traced before coding.

## Confirmed server gaps

- `docs/details.md` lists the wing RPC family as **not registered**.
- Search of the Go server found no handlers for the wing RPCs above.
- The generic item effect registry has item type **518** in `phase4Stubs`, so feather/item-driven wing enhancements are not functional through that path either.
- The original Luthebao repository search returned the same documented gap; it is not a ready-made implementation source.
- Current Supabase `data` schema has no wing/feather-specific tables. The live NPC row exists, but its `func_info` is null. No separate wing formula/recipe catalog was found in the current DB.

## Safety requirements before implementation

Do not activate a menu item by returning success from a stub. Each operation must:
1. Resolve the caller's own inventory/equipment slots and reject foreign or stale slot IDs.
2. Validate item kind, material IDs, binding rules, quantity, wallet/currency, level/quality limits, and all server-side prerequisites.
3. Derive chance, costs, item outputs, and attribute deltas from recovered original client/game-data rules; never guess rates or output IDs.
4. Consume materials and debit currency atomically with the equipment update.
5. Persist wing properties in the equipment instance using the existing item persistence path, not volatile process memory.
6. Push inventory/equipment/stat updates to the Flash client immediately.
7. Have regression tests for success, failure, insufficient materials/currency, bound/unbound combinations, duplicate requests, and relog persistence.

## Implementation sequence

1. Recover the exact constants and algorithms from the decompiled Flash sources: `GamePredef` wing constants, wing tab setup, formulas, rate arrays, item IDs, and result callback payloads.
2. Recover/verify the missing wing catalogs and recipe data from original game resources (including `TBL_ITEM_TEMPLATE`, equipment templates and any embedded formula tables); seed them into the Sirius data catalog.
3. Implement a domain/application wing service with atomic inventory/equipment operations.
4. Register the full RPC surface and replace item type 518 stub only after its exact effect contract is known.
5. Wire NPC 1571 menu actions to the existing Flash panels and ensure the NPC shop ID 87 lists only verified materials.
6. Add PT-BR strings and run unit/integration/CI tests.
7. Deploy only after CI passes; then test every menu item in-game, including relog and another player's inspection.

## Source files examined

- `docs/client/view/view/compDragable/WingFuncPanel.as`
- `docs/client/view/view/compDragable/WingAdvancedPanel.as`
- `docs/client/view/view/compDragable/ChangeWingColorPanel.as`
- `internal/presentation/rtmp/handlers/stub/handler.go`
- `internal/presentation/rtmp/handlers/npc/npc_interaction.go`
- `docs/details.md`
- Live `data.data_tbl_npc` row for NPC 1571 and live item-template records for the wing materials above.

Client ActionScript files are evidence only and must remain unmodified.
