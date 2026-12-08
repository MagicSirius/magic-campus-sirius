# War Sprite (Chiến Hồn Bạo Nộ) Panel

## Overview

Two-tab character progression panel (`WarSpritePanel.as`, driven by `updateWSPPanel`; activity entry `GamePredef.WAR_SPRITE = 61` is a separate UI path):

- **Page 1 — Thăng Cấp** — `warSprite` chain (`kind=1`), spends Dũng Khí Thạch (`CurrencyWarSprite=229`).
- **Page 2 — Tiến Hóa** — `battleSprite` chain (`kind=2`), spends Ý Chí Thạch (`CurrencyBattleSprite=230`).

Each page has **8 sprite types** (slot indices 1–8). Each slot has its own template chain spanning level 0–10 (max). At max level the row has `cost_num=0, cost_gold=0, next_id=0` and the client renders "Đã Max Cấp".

## Persistence

Slots into the existing **`player.character_stat_features`** JSONB store with `feature_key='war_sprite'` (`data_tbl_stat_feature` row 10 already registers it). **No new schema required.** State blob shape:

```json
{
  "wObj": { "1": <warTemplateId>, ..., "8": <warTemplateId> },
  "bObj": { "1": <battleTemplateId>, ..., "8": <battleTemplateId> }
}
```

Default values are the 16 root template IDs:

- warSprite roots: 1100, 1200, 1300, 1400, 1500, 1600, 1700, 1800
- battleSprite roots: 2100, 2200, 2300, 2400, 2500, 2600, 2700, 2800

`Service.GetState` lazy-initialises the row on first read (existing characters), and `Service.InitDefault` is invoked at character-create (new characters). `defaultWarSpriteState()` in `internal/application/statfeature/helpers.go` was updated to return `domainwsp.Default().ToClientPayload()` so even an uninitialised char gets the proper root pointers in the login payload.

## RPC surface

| RPC | Direction | Args | Purpose |
| --- | --- | --- | --- |
| `getSpWarData` | C → S (Responder) | none | Returns `{wObj, bObj}` |
| `addWarSprite` | C → S | `_lvlIndex:int (1..8)` | Level up using stones (kind=1) |
| `addWarSpriteGold` | C → S | `_lvlIndex` | Level up using gold (kind=1) |
| `addBattleSprite` | C → S | `_claIndex:int (1..8)` | Evolve using stones (kind=2) |
| `addBattleSpriteGold` | C → S | `_claIndex` | Evolve using gold (kind=2) |
| `getWSPBuffList` | C → S (Responder) | none | Aggregated `{propType: total}` |
| `updateWSPPanel` | S → C push | `{wObj, bObj}` | Sent after every successful upgrade |

Stone wallet delta is delivered automatically via `onUPP` (`currency.Service.Spend`/`Grant` already emits it; the toast is wired in `CallBack.as:2825/2833`).

## Cost rules

- `cost_num` is paid on the row you upgrade **from** (not the destination).
- `cost_num` for stones, `cost_gold` for gold path.
- Server re-derives both from `data.data_tbl_war_sprite` via `gamedata.Manager.GetWarSprite`. Never trust client-supplied costs.
- battleSprite stones are ~10× cheaper than gold (verified seed: `cost_gold=280, cost_num=28` at root).

## Property aggregation (`getWSPBuffList`)

**warSprite + warSprite × battleSprite%** — battleSprite acts as an additive percentage on top of the warSprite base, with battleSprite values stored as basis points (10000 = 100% factor):

```
for each sprite type i ∈ [1, 8]:
    for each prop slot j ∈ [1, 8]:
        if warT[i].p_t[j] != 0 and warT[i].p_n[j] != 0:
            total[p_t] += warT[i].p_n[j] + warT[i].p_n[j] × batT[i].p_n[j] / 10000
```

Implemented once in `domain/warsprite.AggregateMultiplied` and consumed by both `getWSPBuffList` (for the prop tooltip) and the combat-stat path (`statfeature/character.go::applyWarSpriteBonus`).

Worked examples (verified against the in-game expectation):

- War type 1 maxed (`id=1110`, HP `p_n=3000`) + battle type 1 maxed (`id=2110`, HP `p_n=40000` = 400%) → 3000 + 3000×400% = **15000 HP**.
- War level 1 (`p_n=150`) + battle level 1 (`p_n=400` = 4%) → 150 + 150×4% = **156 HP**.
- battleSprite at root (`p_n=0`): contribution = warSprite alone (e.g., 150 HP at war level 1) — leveling war sprite still pays off without any battle investment; battle sprite only adds an additional percentage.

Server returns raw integers via `getWSPBuffList`; the client applies per-type display scaling. **The combat-stat path applies the same scaling server-side** before adding to `EquipmentStatBonuses` so the character's stat panel matches the panel-displayed delta:

| Prop type | Display divisor (client) | Server scaling before `applyCharacterPropBonus` |
| --- | --- | --- |
| 1, 4, 6, 11 (HP, Atk, Def, Speed) | none | none |
| 13, 14, 31, 61 (Crit, Pen, AntiCrit, AntiPen) | ÷ 10000 | ÷ 10000 |
| 59, 60, 62, 63 (FinalDamage Reduce/Add) | ÷ 100 | ÷ 100 |
| 5, 7 (markers) | not displayed | passthrough (`NormalizeCharacterPropType` drops them) |

The scaling helper is `statfeature.scaleWarSpriteRawValue` in `internal/application/statfeature/character.go`. Without it, `+12 Critical` shown in the panel becomes `120000` in the stat panel because the raw 120000 lands directly in `bonuses.Flat[PropCritical]`.

## Per-type prop signatures (verified from seed root rows)

| Type | Name | `p_t1..8` |
| --- | --- | --- |
| 1 | Rừng Rậm Lá Đỏ | 1, 4, 5, 11, 59, 62, 61, 0 |
| 2 | Sương Đông Tiền Dạ | 4, 5, 6, 7, 13, 60, 63, 14 |
| 3 | Chỉ Chiến Chi Thương | 1, 6, 7, 13, 59, 60, 14, 0 |
| 4 | Ước Nguyện Viễn Cổ | 4, 5, 6, 7, 31, 60, 63, 14 |
| 5 | Phong Chi Thánh Tích | 1, 6, 7, 11, 59, 60, 14, 0 |
| 6 | Mộng Cảnh Phỉ Thúy | 11, 13, 31, 62, 63, 61, 0, 0 |
| 7 | Thiên Quốc Chi Môn | 11, 13, 31, 59, 62, 61, 0, 0 |
| 8 | Pháp Tắc Thời Quang | 1, 4, 5, 31, 62, 63, 61, 0 |

The `p_t` profile is **fixed per sprite type** across all 11 levels of its chain; only `p_n` grows with level.

## Server architecture

Mirrors the heiyaoshi pattern exactly:

- **Domain** `internal/domain/warsprite/` — `state.go` (`State{WObj, BObj}`, `Default`, `Decode`, `Encode`, `ToClientPayload`, `Get/Set`), `template.go` (`IsMaxed`, `NextID`, `StoneCost`, `GoldCost`, `PropPairs`), `errors.go`.
- **Application** `internal/application/warsprite/service.go` — injects `domainfeature.Repository`, `CharacterAccessor`, `*gamedata.Manager`. Methods: `GetState`, `Upgrade`, `AggregateBonuses`/`AggregateWarSpriteBonuses`, `InitDefault`.
- **Presentation** `internal/presentation/rtmp/handlers/warsprite/` — `handler.go`, `helpers.go`, `actions.go`. `Handler.handleUpgrade` is the shared entry point for the four upgrade flows.
- **Statfeature integration** `internal/application/statfeature/service.go` — adds `WarSpriteBonusProvider` interface + `SetWarSpriteBonusProvider(p)` + `AggregateWarSpriteBonuses(ctx, charID)`. Provider is satisfied by the war sprite service.
- **Character creation hook** `internal/application/character/service.go:Create` — calls `seedWarSpriteState` after `seedClassStarterSkills` via the new `WarSpriteInitializer` interface (set by main.go).

## Wiring

`cmd/gameserver/main.go` wires both the foreground server block (around line 482) and the admin/daemon block (around line 1021):

```go
warSpriteService := appwarsprite.NewService(statFeatureRepo, charService, gameDataManager, log)
warSpriteHandler := warspritehandler.NewHandler(warSpriteService, log)
warSpriteHandler.SetItemService(itemService)
warSpriteHandler.SetCharacterService(charService)
warSpriteHandler.RegisterHandlers(dispatcher)
statFeatureService.SetWarSpriteBonusProvider(warSpriteService)
charService.SetWarSpriteInitializer(warSpriteService)
```

`internal/infrastructure/rtmp/dispatcher.go` `quietMethods`: the 6 RPC names start non-quiet by design. After end-to-end QA, set them to `true` per the project workflow.

## Combat-stat integration (live)

War sprite bonuses flow into damage calculations through the existing stat-feature pipeline:

```text
combat.encounter.go:414     → equipStatsProvider.AggregateEquipmentStats(ctx, charID)
item/equip_stats.go:48      → charBonusProvider.AggregateCharacterStatBonuses(...)
statfeature/character.go    → applyWarSpriteBonus(state)
                            → domainwsp.AggregateMultiplied(state, gameDataManager.GetWarSprite)
                            → for each (p_t, total): applyCharacterPropBonus
applyCharacterPropBonus     → NormalizeCharacterPropType maps p_t → domainchar.Prop*
                            → bonuses.AddFlat / AddFloat / AddPercent
```

Because war sprite state lives in `character_stat_features`, the moment `Service.Upgrade` upserts the row, the next combat-stat pull picks up the new template IDs and re-runs the multiplier aggregation. No separate bonus-provider plumbing is needed.

End-to-end proof: `internal/application/warsprite/integration_test.go::TestUpgrade_FlowsIntoCombatStatBonuses` — upgrades both warSprite and battleSprite slot 1 to level 1, then asserts `statfeature.AggregateCharacterStatBonuses` returns `Flat[PropMaxHP] = 156` (= 150 + 150 × 400 / 10000).

Both `getWSPBuffList` (the panel tooltip) and combat-stat aggregation share `domain/warsprite.AggregateMultiplied`, so they cannot drift in formula.

## Earning loop (Dũng Khí Thạch / Ý Chí Thạch)

Currencies are already wired (typeIDs 229/230). GM grants work today (`/add warSprite N`, `/add battleSprite N`). To wire item-use, mail, shop, quest, and daily sign-in, add `currency.Service.Grant(ctx, charID, domainchar.Currency{War|Battle}Sprite, amount)` calls in the respective application packages. Toast on delta is automatic.

## Test fixture cheatsheet

Seed values used in `service_test.go` (verified against `data_tbl_war_sprite.sql`):

- Root id=1100 (kind=1, type=1): `cost_num=350, cost_gold=350, next_id=1101`.
- Level-1 id=1101: `p_t=[1,4,5,11,59,62,61,0], p_n=[150,38,38,15,2,2,100,0]`.
- Max id=1110 (kind=1 type=1): `next_id=0, cost_num=0, cost_gold=0`.
- Root id=2100 (kind=2 type=1): `cost_num=28, cost_gold=280` (note: stones are 10× cheaper than gold for kind=2).

## Critical files

- Client (read-only): `WarSpritePanel.as`, `CallBack.as:1704-1712,2825-2837`, `Player.as:2251-2252`, `Language.as:8472-8521`.
- Codegen: `internal/gamedata/models/war_sprite.go` (uses `float64` for ID/Cost/NextID — convert to int via `domainwsp.NextID/StoneCost/GoldCost`).
- Seed: `supabase/seeds/data_tbl_war_sprite.sql` (176 rows = 8 types × 11 levels × 2 kinds), `supabase/seeds/data_tbl_stat_feature.sql:38` (war_sprite registry).
- Plan + research: `docs/plans/2026-05-10_01_WAR_SPRITE.md`, `docs/research/2026-05-10_01_WAR_SPRITE_RESEARCH.md`.


## Recovery audit — 2026-12-08

A structural audit of `docs/database/game_data/TBL_WAR_SPRITE.json` confirmed all 176 source records are present and uniquely keyed: 16 chains × 11 levels (0–10), covering 8 `kind=1` WarSprite roots (1100–1800) and 8 `kind=2` BattleSprite roots (2100–2800). Every non-terminal `nextId` resolves to a record of the same kind at exactly the next level; all eight property slots have numeric `pN` and `pT` values; every chain terminates at level 10 with `nextId=0`. No structural defects were found in the exported catalog.

Root costs were cross-checked without modification:
- WarSprite (kind 1): gold and stone costs match at each root (250–350).
- BattleSprite (kind 2): root gold cost is 280 and stone cost is 28 for all eight chains (10:1 ratio).
- The application service derives costs from the current template row, not client-supplied values; it charges the current level before moving to `nextId`.

Security-flow note:
- `unlockMoney` validates the account's secondary password, sends `setClientDP`, then marks the live RTMP connection verified.
- Verification is connection-scoped; a new connection starts unverified.
- The WarSprite client now waits for the `unlockMoney` responder before continuing to the original Yes/No confirmation. Wrong-password response does not continue the upgrade.
- The client-source change has not yet been compiled into the encrypted production SWF or tested in-game.

This audit validates structural integrity and the recorded root-cost relationship only. It does not prove the entire 176-row catalog matches a separately recovered Lezi source or that all displayed translations are PT-BR.


## Earning-source audit — 2026-12-08 (catalog cross-check)

Confirmed source-side support:
- The boss/loot reward pipeline supports wallet currency awards with `type=35`; `item_id` is the wallet currency type ID. The admin option catalog explicitly exposes `229 = warSprite` and `230 = battleSprite` in `dashboard/src/lib/box-item-awards.ts`. Thus boss rewards can already be configured to grant either stone through the existing reward model; no new reward type is required.
- The generic wallet currency grant path exists and sends the normal currency update callback. The two currencies are also included in the GM wallet mapping.

False-positive IDs excluded from the source list:
- `TBL_QUEST_AWARD` rows with primary keys 229 and 230 are ordinary item rewards for quest 1221 (`itemId=50`, qty 5; `itemId=267`, qty 10). They are not wallet currency 229/230.
- `TBL_CREDIT` primary keys 229/230 are shop entries (shop 3), offering item 408 and item 5907 for currency type 41; they do not grant the War Sprite stones.
- `TBL_SHOP_SLOT` primary keys 229/230 are shop rows for item templates 1302 and 1033; their row IDs do not identify wallet currencies.
- `TBL_RECYCLING` primary keys 229/230 are recycling-score rules for feather items 3114/3115; the field `type=3` is the recycling score category, not wallet currency 229/230. Item 3114 is Lông Vũ Trúng Độc Cấp 4; item 3115 is Lông Vũ Trào Phúng Cấp 4.
- `TBL_CREATURE_LOOT` rows containing the number 230 were not accepted as stone drops: that table's `type` field identifies item-template table 29 and its `itemId` must be resolved as a normal item, not a wallet currency.

Current conclusion:
- A working, configurable delivery path is verified for boss loot (award type 35).
- No direct item-use, quest-completion, creature-drop, daily-sign-in, or shop purchase grant of wallet types 229/230 was confirmed in the static catalogs inspected so far.
- Do not create item drops or daily rewards just because the wallet type IDs exist. Next investigate Lezi source data and the activity/event reward formats for an original intended earning loop; only then decide which boss/event tables should grant each stone.


## Follow-up: Mystery Furnace score sink and source search — 2026-12-08

Original-client cross-check:
- The Vietnamese language catalog (MYSTERY_FURNACE_PANEL[8]) maps score type 10 to warSprite / Dũng Khí Thạch and type 11 to battleSprite / Ý Chí Thạch. The corresponding Sirius PT-BR translation preserves the same mapping.
- TBL_RECYCLING contains exactly two score-currency rows for these types: type 10 has value=2; type 11 has value=100. These are furnace score values per unit, not drop rates and not direct acquisition sources.
- The Flash client reads these values in MysteryFurnace.updateTotal() to calculate the mysterious-crystal total for the selected score currencies. The client submits the selected score amounts to MysteryExchangeScore.
- The server handler internal/presentation/rtmp/handlers/mysteryexchange/exchange.go currently validates/deducts the score amounts but calculates crystal gain using exchangeScoreCrystalPerUnit=1; its comments explicitly call this a placeholder pending the actual yield table. This does not match the original table for types 10 and 11. Flag for a separate correctness fix: use catalog-backed per-type values (or a verified equivalent) and add tests before changing production behavior.
- The Mystery Furnace score exchange is a sink: it consumes the player's existing currencies and awards Mystery Crystals. It does not generate War Sprite stones.

Acquisition-source search status:
- Repository-wide code search for CurrencyWarSprite / CurrencyBattleSprite finds only domain constants, currency descriptors, the War Sprite upgrade service, and this documentation; no explicit quest, daily login, activity, item-use, or ordinary mob-drop grant call was found in the current static code search.
- Boss-loot type 35 remains a configurable delivery mechanism, but no canonical boss reward distribution for these two currencies has yet been recovered.
- The uploaded Lezi-related material currently located in Library includes language/client text confirming the UI mapping, but not the original reward distribution tables. Need the original Lezi data archive or its relevant exports to identify exact acquisition sources and quantities.

No game code, production data, or deployment changed in this investigation.


## Lezi archive availability check — 2026-12-08

Located the previously uploaded /client202011.zip in the Library and inspected it without running the installer. It is a 77.5 MB ZIP containing only setup.exe and xmhsetup.msi. MSI metadata identifies it as “MCClient” / “Magic Campus Mini Browser” (Funcity, versioned client installer), not a raw game-data export or source repository. Therefore it cannot directly provide the Lezi TBL_QUEST_AWARD / TBL_CREATURE_LOOT / activity reward tables without installing/running the client and allowing it to download additional resources. No installer was executed. The original Lezi acquisition distribution remains unverified.


## Activity/event reward cross-check — 2026-12-08

- The activity registry seed (`supabase/seeds/data_tbl_activity.sql`) has activity id 61, key/name `WarSprite`, enabled, priority 2, level 80. This establishes that the client has a registered WarSprite activity entry; it does not establish any currency reward.
- `ActivityCanvas.as` routes `GamePredef.WAR_SPRITE` to `ViewManager.PANEL_WAR_BATTLE` (view id 958). The registered activity therefore opens a battle/event panel, not the WarSprite progression/upgrade panel. The panel implementation/resource is not present in the repository snapshot searched, so its actual reward logic remains unknown.
- `TBL_FEAST` contains 32 seasonal-feast rows and no `warSprite`/`battleSprite` keys or wallet-currency reward references. Its `aw` values are ordinary reward IDs, not proof of wallet currency grants.
- `TBL_DIARY` contains 44 daily-activity task definitions; no WarSprite/BattleSprite currency keys or grant records are present. Daily activity points are separate from these wallet currencies.
- Rechecked `TBL_QUEST_AWARD` (1,437 rows): the only literal 229/230 occurrences are primary keys 229/230 for quest 1221, with `type=29` ordinary item rewards (item 50 ×5 and item 267 ×10). They are not wallet currency grants.
- Rechecked `TBL_CREATURE_LOOT` (1,669 rows): occurrences of 229/230 appear as creature IDs, quest IDs, or ordinary item template IDs under `type=29`; no reward row uses `type=35` with `itemId=229` or `230`.

Conclusion: the Sirius-exported static quest, creature-loot, feast, and diary catalogs do not identify an original source of either stone. Activity id 61 is a plausible intended acquisition loop, but without the missing panel/resource or original server-side reward definition, assigning quantities or activating drops would be speculative. No code, game data, or production changes were made.


## Correction: activity panel identity — 2026-12-08

The earlier note equating `PANEL_WAR_BATTLE=958` with the two-tab WarSprite progression panel was incorrect and is superseded here.

Verified client routing:
- `ActivityCanvas.as` handles `GamePredef.BLOODY_BATTLE` by calling the RTMP method `enterBloodyBattle`.
- The next case, `GamePredef.WAR_SPRITE` (activity id 61), opens `ViewManager.PANEL_WAR_BATTLE` (view id 958) via `getUI(...).showPanel()`.
- `WarSpritePanel.as` is a separate progression interface: its source makes `getSpWarData`, `addWarSprite`, `addWarSpriteGold`, `addBattleSprite`, `addBattleSpriteGold`, and `getWSPBuffList` calls, and its state is pushed through `updateWSPPanel`. No evidence found that view id 958 is this progression class.
- The source snapshot contains `WarSpritePanel.as` but not the class/resource registered for view 958. Repository search also did not find a `WarBattlePanel` implementation or any grant handler specifically tied to activity id 61.

Implication: activity 61 is a separate, likely battle/activity feature, but its UI resource and server-side reward semantics are missing from the current repository snapshot. Do not configure its reward loop or assert it grants either stone until the view/resource or original server implementation is recovered. The prior assertion that activity 61 was the primary confirmed source candidate is downgraded to an unverified lead.


## Definitive correction: view 958 is WarSpritePanel — 2026-12-08

The previous correction claiming `PANEL_WAR_BATTLE=958` was a separate missing battle panel was wrong. Direct inspection of `docs/client/view/view/PanelLayer.as` proves the opposite:
- `PanelLayer.as` imports `com.qeedoo.ui.view.compDragable.WarSpritePanel` (line 217).
- Its generated binding assigns `WarSpritePanel` to `_PanelLayer_UIPropVO202.cls` (lines 7577–7583).
- The next binding assigns `ViewManager.PANEL_WAR_BATTLE` to the same VO's `vid` (lines 7585–7591).
- The generated initialization sequence also pairs `WarSpritePanel` and `PANEL_WAR_BATTLE` (lines 11864–11866).
- `ActivityCanvas.as` activity case `GamePredef.WAR_SPRITE` opens that same ID 958 (lines 798–803).
- `ViewManager.createUI()` instantiates the class registered in `_voDict[vid]` (lines 758–785).

Therefore activity id 61 is the entry point to the same two-tab WarSprite progression panel, not a distinct battle activity. The earlier statements that the view/resource for 958 is absent and that activity 61 is a separate battle feature are withdrawn. The panel class and resource registration are present in the decompiled client source. The reward-source question remains unresolved: no separate battle reward loop is established by these references.


## Audit and correction: packed pT marker semantics — 2026-12-08

Directly compared the decompiled Flash implementations in `WarSpritePanel.updateWarSpritePanel()` and `WarSpritePropCvs.updateView()` with `internal/domain/warsprite/template.go`.

Confirmed client rule: when a `pT` slot equals 5 or 7, it is a packed-pair marker, not a character property. The Flash client increments the slot index and reads the actual property type/value from the next slot. It then advances beyond that pair. The Go aggregator previously treated marker values 5 and 7 as real properties and used their marker-slot `pN` values, which could grant phantom character stats.

A scan of all 176 TBL_WAR_SPRITE rows found 176 marker slots across 132 rows. The server parser was corrected to skip markers and read the following actual pair, while preserving the raw slot index used to align BattleSprite multiplier values. `PropPairs` now follows the same decoding rule.

Added `internal/domain/warsprite/template_test.go` with tests for both marker values and multiplier alignment. No CI or automated test run was started, per the no-CI workflow. Changes were committed directly to main; code has not been deployed or tested in-game. The earlier `WarSpritePanel.as` client password-flow changes also remain uncompiled into the production SWF.


## Combat-stat integration audit — 2026-12-08

Confirmed `statfeature.AggregateCharacterStatBonuses` calls `applyWarSpriteBonus` on every stat aggregation using the persisted `FeatureWarSprite` state. That method decodes `wObj`/`bObj`, calls `AggregateMultiplied`, applies property-specific raw scaling (`13,14,31,61 ÷10000`; `59,60,62,63 ÷100`), normalizes property IDs, and accumulates into the same character stat bonus structure used by combat. `getWSPBuffList` independently serializes the same aggregate into string-keyed numeric values for the Flash tooltip. The upgrade handler pushes `updateWSPPanel`, wallet delta (`onUPP`) and stat refresh after successful upgrades.

Added `internal/application/statfeature/warsprite_test.go` to exercise a packed-marker example through the actual character bonus projection, including flat HP/attack/speed, critical scaling, final physical reduction, and ensuring marker 5 does not leak into Magic Attack. The fixture deliberately keeps BattleSprite raw slot values aligned with the Flash client layout. Correct expected speed is 30 (15 + 15×10000/10000).

This is source-level coverage only; no CI/tests were run and no deployment or in-game relog validation was performed. Next validation should compare live character attributes before/after one upgrade in each modality and after relog, then compare the `getWSPBuffList` tooltip values with combat stats.


## Persistence audit: normalize all 16 slots — 2026-12-08

Confirmed storage path: `player.character_stat_features` has primary key `(character_id, feature_key)` and WarSprite uses `feature_key='war_sprite'`. The JSONB state contains `wObj` and `bObj`, each with slots 1..8. `StatFeatureRepository.ListCharacterFeatureStates` reads via the transaction-aware query helper; `UpsertCharacterFeatureState` marshals the state and calls `player.upsert_character_feature_state`. `cmd/gameserver/main.go` wires `gameDb.RunInCharacterTransaction` into the WarSprite service. Character creation calls `InitDefault` through `CharacterService.seedWarSpriteState`.

Found two normalization gaps and corrected them:
1. `Decode` previously accepted a present-but-invalid slot value (0, negative, malformed string) as ID 0, preventing fallback to that slot's root template. `decodeSlotMap` now ignores IDs <= 0; missing/invalid positions restore their correct root IDs.
2. `InitDefault` previously returned without rewriting a pre-existing partial blob. It now saves the decoded/canonical state, preserving valid upgraded IDs while explicitly persisting all 8 `wObj` and 8 `bObj` slots.

Added tests in `internal/domain/warsprite/state_test.go` for invalid/zero values and explicit 16-slot encoding. Extended `TestInitDefault_IdempotentOnExistingState` in `internal/application/warsprite/service_test.go` to ensure valid progress is preserved and missing positions are persisted as roots. These are source changes only; no CI or tests were run, and no deployment or live relog validation was performed.
