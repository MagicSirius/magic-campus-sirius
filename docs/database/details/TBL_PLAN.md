# TBL_PLAN

| Property | Value |
|---|---|
| Table ID | 42 |
| Record count | 31630 |
| JSON | `docs/database/game_data/TBL_PLAN.json` |
| Client constant | `GamePredef.TBL_PLAN = 42` |

## Purpose

Defines every individual loot/reward entry for the game's drop-plan system. A "plan" is a single item that may be awarded from a source (creature kill, quest completion, lotto draw, event, etc.). The server selects from the rows matching a given `st` (source type + source ID) by rolling against each row's `r` drop probability. The primary index is `st` (`GameData.as:8358: TBL_INDEX_ARRAY[TBL_PLAN] = "st"`), allowing fast lookup of all plan entries for a given source.

## Key reference

| Key | Type | Function |
|---|---|---|
| `id` | int | Primary key. Accessed as `GameData.d[42][id]` for direct lookup, or grouped by `st` via the primary index. |
| `st` | string | Source identifier, format `"<t>-<sourceId>"`. The prefix digit equals `t`; the second segment is the source entity's ID (e.g. creature ID, scene-item ID, quest ID). This is the index key: all plan entries for one source share the same `st`. Example: `"3-161"` = creature 161's drop table. |
| `t` | int | Source type code (matches `st` prefix). Values: `1`=scene item loot, `2`=equip-template source, `3`=creature drop (largest group, 15 922 rows), `4`=dungeon/scene chest loot, `5`–`18`=various event/quest/activity source types. `(inferred from data — no client usage found for the enum mapping)` |
| `ti` | int | Template table ID of the item to award. Matches a `GamePredef.TBL_*` constant: `29`=TBL_ITEM_TEMPLATE (most common), `19`=TBL_EQUIPT_TEMPLATE, `12`=TBL_CREATURE (pet capture). Used as `GameData.d[ti][ii]` to look up the item template. Confirmed: `LottoPanel.as:3060`, `GameIntroPanel.as:4447`, `DoubleElevenPanel.as:867`. |
| `ii` | int | Item ID within the `ti` table (the template row ID). Together `ti`+`ii` form a fully-qualified item reference. Confirmed: `GameIntroPanel.as:4448`, `DoubleElevenPanel.as:868`. |
| `n` | int | Quantity / stack count to award. Most entries give `1`; multi-stack consumables use higher values (5, 10, 20, 50…). Read as `.n` in `GameIntroPanel.as:4449` and `LottoPanel.as:3084`. |
| `r` | float | Numeric drop-rate/weight field. In the Sirius creature subset, most values are `0.0`–`1.0`, but 540 rows are above `1.0` and two are `150.0`. Exact combat interpretation is unverified; do not assume percentages, normalized probabilities, or the lotto relative-weight algorithm. |
| `q` | float | Quality / growth-rate hint for the awarded item. When `ti=12` (creature/pet), `q` is the pet's growth rate displayed with `colorByGrowRate(q)`. When `ti=19` (equipment), `q*10+6` is used as a quality level override for the link token. Accessed at `LottoPanel.as:3050`, `LottoPanel.as:3079`, `AutoTaskPanel.as:886`, `TaskSweepPanel.as:1483`. `0.00` = no quality override (use template default). |
| `b` | int | Bind-on-pickup flag. `1` = item awarded bound, `0` = unbound, `-1` = special/no-bind sentinel. `100` appears on 14 rows (inferred: permanent/untradeable). Distribution: `0`×8046, `1`×23512, `-1`×58, `100`×14. `(inferred from data — no direct client usage of this field found)` |
| `p` | int | Plan condition / sub-kind ID. `0` (majority, 29 719 rows) = no condition. Nonzero values appear to reference a sub-plan or conditional requirement ID (e.g., values 11–116 that cluster as IDs). Client checks `_arg_1.p > 10` at `LottoPanel.as:3017` to branch display logic. `-1` on 118 rows = disabled/excluded. `(inferred from data)` |
| `qid` | int | Quest ID prerequisite. `-1` on 31 615 rows = no quest requirement. Nonzero values (e.g., `5143`, `5215`) link to TBL_QUEST, restricting this drop to players who have (or have completed) that quest. |

## Value distributions / sentinels

- `t` (source type): `3`×15 922 (creature drops), `2`×6 321, `14`×665, `15`×736, `16`×720, `17`×570, `9`×1 818, `4`×2 974 (scene chests), `10`×617, `13`×340, `11`×287, `1`×150 (scene-item), `5`×208.
- `ti` (template table): overwhelmingly `29` (TBL_ITEM_TEMPLATE); `19` (TBL_EQUIPT_TEMPLATE) and `12` (TBL_CREATURE) also appear.
- `n` (quantity): `1`×25 001 (79%), then 2, 3, 5, 10 in decreasing frequency.
- `b` (bind): `1`×23 512 (bound), `0`×8 046 (unbound).
- `r` (rate): `1.000000` (guaranteed) is common; rates as low as `0.010000` (1%).
- `q` (quality): `0.00` on most rows (no override); non-zero only when `ti=19` or `ti=12`.
- `qid`: `-1`×31 615; only 15 rows have a quest prerequisite.

## Client usage

- `GameIntroPanel.as:4444–4449` — reads `ti`, `ii`, `n` from a plan entry to populate a reward-preview slot (`DiscountSlot.type`, `.giid`, `.stackNum`).
- `GameIntroPanel.as:7122–7125` — same pattern for a "continual reward" slot.
- `GameIntroPanel.as:7392–7394` — daily reward slot.
- `LottoPanel.as:2051, 3116` — accesses `gameData[TBL_PLAN][id]` to display lotto award previews; reads `ti`, `ii`, `q`, `n`, `cl`.
- `LottoPanel.as:3017` — conditional: `if _arg_1.p > 10` branches display.
- `LottoPanel.as:3050` — `(Number(_arg_1.q) * 10) + 6` to derive equipment quality code.
- `LottoPanel.as:3060` — `if _arg_1.ti == GamePredef.TBL_ITEM_TEMPLATE` to branch item vs. equipment display.
- `LottoPanel.as:3079` — `colorByGrowRate(_arg_1.q)` for creature/pet color.
- `DoubleElevenPanel.as:867–868` — reads `ti`, `ii` from plan to set slot type and item ID.
- `TaskSweepPanel.as:1483, 1876, 1885, 1890` — reads `q`, `n` for task-sweep award display.
- `AutoTaskPanel.as:886–887, 1099–1114` — reads `q`, `ti`, `ii`, `n` for auto-task award preview.
- `MazeLotteryPanel.as:461` — `GameData.d[TBL_PLAN][_arg_1.planId[i]]` to show maze lottery awards.
- Primary index `TBL_INDEX_ARRAY[TBL_PLAN] = "st"` (`GameData.as:8358`) — buckets all plan entries by source type-id, enabling `O(1)` lookup of all drops for a given creature or event.

## Related tables

- `ti` → [[TBL_ITEM_TEMPLATE]] (when `ti=29`), [[TBL_EQUIPT_TEMPLATE]] (when `ti=19`), [[TBL_CREATURE]] (when `ti=12`).
- `qid` → [[TBL_QUEST]] (quest prerequisite).
- `st` second segment → creature ID in [[TBL_CREATURE]] (when `t=3`), NPC/scene item ID (other `t` values).
- Sub-plan tables (all empty in current export): [[TBL_PLAN_KIND]] (id=62), [[TBL_PLAN_REQUIRE]] (id=44), [[TBL_PLAN_AWARD]] (id=43).


## Drop-rate scale audit (Sirius production snapshot, 2026-12-01)

The earlier inferred description of `r` as exclusively `0.0–1.0` is not valid for the recovered creature-drop subset (`t=3`). A read-only query against the Sirius production copy returned 15,921 rows:

- 15,559 rows have `0 < r <= 100`.
- 360 rows have `r = 0`.
- 2 rows have `r = 150` (plan IDs 39115 and 39247).
- No rows in this subset have negative `r`.

This observed distribution is inconsistent with the old `0.0–1.0` inference and does not, by itself, prove whether `r` is a percentage, a weight, or another game-specific scale. The existing Sirius `TBL_CREATURE_LOOT.rate` uses a separate runtime scale (the current combat code rolls against 50,000); no conversion should be assumed without the original server algorithm or a validated client/server trace.

A comparison of overlapping source/item pairs found only 15 exact pairs between `TBL_PLAN` and `TBL_CREATURE_LOOT`, with inconsistent rate, quantity, quality, and bind values. Therefore, do not blindly merge, replace, or multiply the two sources. Preserve raw `r`, `q`, `n`, `b`, `p`, and `qid` until their semantics are verified. In particular, skip or quarantine `r=0`, `r=150`, and non-positive quantities from automatic grants pending validation; never coerce quantity zero to one.


## Creature-plan reference integrity (same snapshot)

A second read-only pass resolved the `ti` values against their actual template tables:

| `ti` | Template | Rows |
|---:|---|---:|
| 29 | TBL_ITEM_TEMPLATE | 14,386 |
| 19 | TBL_EQUIPT_TEMPLATE | 1,074 |
| 12 | TBL_CREATURE | 342 |
| 52 | TBL_SKILL | 93 |
| 86 | TBL_FAIRY_TEMPALTE | 16 |
| 98 | TBL_MEDAL | 10 |
| **Total** | | **15,921** |

Across these six recognized template types, 17 references do not resolve: 16 item-template references (`ti=29`) and 1 equipment-template reference (`ti=19`). All skill, fairy-template, creature, and medal references resolve. The earlier 136 "unresolved" count was only a partial join that omitted the three less common template tables; it must not be treated as an error count.

Additional observed fields: 2,911 rows have a non-zero `q` override; 651 rows have non-zero `p` (conditional/sub-plan semantics still unverified); 1 row has a positive `qid`; 37 rows have `n <= 0`. These values must be preserved exactly during import. No automatic fallback from non-positive quantity to 1 is safe for a faithful reproduction until the original behavior is confirmed.

The source-key prefix `t=3` spans 2,268 distinct creature IDs. This establishes that it is a substantial creature-associated plan set, but does not establish that every creature is active, killable, or should have every plan row automatically rolled by the current combat pipeline.


### Exact missing template references

The 17 unresolved references are:

- Equipment: plan `20300`, source `3-1273`, `ti=19`, item `1833`.
- Items: plans `36104–36107`, source `3-4573`, item IDs `5939–5942`; and plans `36568–36579`, source `3-4599`, item IDs `60901–60912`.

These rows are all bound (`b=1`), quantity 1, and have no quest prerequisite or non-zero conditional field. Their intended templates were not found in the corresponding current item/equipment template tables. Do not award them until the missing templates are recovered or their IDs are mapped to valid canonical templates from the original source.


## Source coverage and runtime handler audit

A read-only join against the Sirius production snapshot found 2,268 distinct creature IDs referenced by `t=3` plan rows. Of these, 1,127 resolve to `TBL_CREATURE` and 1,141 do not. The creature template table itself has 2,016 rows (same count as the Luthebao reference documentation), so this is not simply a missing-table condition. Do not attach unmatched source keys to a guessed creature or automatically roll their plans.

The 15,921 `t=3` rows also contain multiple award-template families:

| `ti` | Rows | Current interpretation |
|---:|---:|---|
| 29 | 14,386 | Item templates |
| 19 | 1,074 | Equipment templates |
| 12 | 342 | Creature/pet templates (capture or pet-award flow; not ordinary bag items) |
| 52 | 93 | Skill templates |
| 86 | 16 | Fairy templates |
| 98 | 10 | Medal templates |

The current combat loot resolver supports item/equipment inventory delivery (`ti=29/19`) and has a separate caught-pet flow, but it does not provide confirmed reward handlers for the 119 rows using `ti=52/86/98`. These rows must be routed through their correct domain systems or quarantined; they must not be coerced into ordinary inventory items.

Field semantics in the creature subset, based on the observed production rows:

- `q=-1` occurs 893 times and is a sentinel; 2,018 rows have positive `q`, and 13,010 have `q=0`. Positive values vary widely, including decimal pet-growth values, so preserve the numeric value exactly and interpret it by `ti`.
- `p=-1` occurs 80 times; 571 rows have positive `p`. The existing client has a `p>10` branch in the lotto display, but this does not establish combat semantics. Do not treat every non-zero `p` as a simple boolean or a direct plan ID.
- Only one creature-plan row has a positive `qid` (`qid=1`); the remaining rows use the no-quest sentinel. Apply quest gating only after confirming the original status rule.
- 37 rows have `n<=0`; do not coerce them to quantity 1.

This audit confirms that the complete plan set cannot be safely switched on by a single generic weighted-roll loop. Source-key validation, template-type dispatch, original rate semantics, conditional `p`, and pet capture behavior all need explicit handling first.


## Cross-check against the original Luthebao creature seed

The original `supabase/seeds/data_tbl_creature.sql` was inspected in four line-range reads: it contains exactly 2,016 unique creature template IDs, ranging from 1 to 2,330. A set comparison against the Sirius `data.data_tbl_creature` table found no missing IDs and no extra IDs: Sirius already matches the original creature-template ID set exactly.

This corrects an important interpretation of the previous source-coverage query. The 1,141 unmatched values are not missing creature templates that can be restored from Luthebao. They are distinct second segments of `st` in the `t=3` plan rows that do not exist as creature-template IDs in either the original Luthebao creature seed or Sirius. The 969 values above the creature table's maximum ID are especially clear orphan references; the remaining 172 are gaps inside the ID range, not proof of missing templates.

Therefore:
- Do not import or fabricate creature templates to satisfy these plan references.
- Treat the 1,141 source keys as orphaned/unresolved plan sources until the original server-side `getPlanByRate` caller and source-ID mapping are verified.
- Keep the existing 1,127 plan source IDs that resolve to real creature templates as the only candidate set for a future controlled comparison; they are still not automatically safe to activate because reward-type dispatch, rate semantics, conditions and duplicate-source handling remain unresolved.

The earlier wording "recover 1,141 missing creature origins" is superseded by this result. The correct task is to identify why those `st` source keys have no corresponding creature template and whether they are obsolete, refer to another entity family, or are legacy data.


## Complete template-reference audit (Sirius production snapshot)

A read-only reference check covered every `ti` family present in all 31,630 plan rows and compared `ii` to its matching data table. Results:

| `ti` | Template family | Rows | Missing references |
|---:|---|---:|---:|
| -1 | Special/sentinel family; not a normal template table | 11 | Not applicable |
| 12 | Creature | 821 | 0 |
| 19 | Equipment | 2,727 | 1 |
| 29 | Item | 22,401 | 16 |
| 45 | Quest | 1,818 | 0 |
| 52 | Skill | 152 | 0 |
| 86 | Fairy | 16 | 0 |
| 94 | Pet soul | 287 | 0 |
| 98 | Medal | 311 | 0 |
| 101 | Pet talent | 1,005 | 0 |
| 119 | Decoration rune | 736 | 0 |
| 123 | Mystre | 720 | 0 |
| 124 | Rune chip | 570 | 0 |
| 127 | PRS chip | 30 | 0 |
| 10000 | Special/pseudo reward family; not a normal template table | 25 | Not applicable |

The table-family names are taken from the Sirius `TableIDToName` registry. The 11 `ti=-1` rows and 25 `ti=10000` rows are intentionally kept out of ordinary template lookup until their special award semantics are verified.

### Exact unresolved template references

The 17 missing references in the current Sirius snapshot are:

- Equipment template `1833`: plan `20300`, source `3-1273`.
- Item templates `5939`, `5940`, `5941`, `5942`: plans `36104–36107`, source `3-4573`.
- Item templates `60901–60912`: plans `36568–36579`, source `3-4599`.

Their plan metadata is intact (bound, quantity 1; original `r` values retained). Do not delete these plan rows, invent replacement templates, or grant the rewards until the missing template definitions are recovered from the original source or their canonical mapping is verified.

### Runtime ownership: TBL_PLAN is not the combat loot table

The current combat reward path reads `TBL_CREATURE_LOOT` through `GetCreatureLootByCreatureID` in `internal/application/combat/rewards.go`; boss rewards use the dedicated boss-loot service. The server's `PlansByType` consumer is the lotto draw flow, which performs its own relative-weight selection. `PlansBySource` currently has a cache/manager accessor and tests, but no production combat caller was found in the repository search.

Therefore, do not wire all `TBL_PLAN` rows into combat drops or copy the lotto weighted draw into the combat pipeline. The plan rows span many different reward families and include special/sentinel types. Each family needs its own verified caller and award handler.


### Source-key prefix is not interchangeable with `t`

The production data also confirms that `t` and the numeric prefix of `st` are not universally identical. Within `t=3`, the 15,921 rows split by `st` prefix as follows: prefix 2 = 46 rows (5 sources), prefix 3 = 15,577 rows (2,252 sources), prefix 4 = 293 rows (18 sources), and prefix 10 = 5 rows (4 sources). Do not use `t` as a substitute for the `st` prefix or assume the second segment is always a creature template ID. The source-family mapping must be recovered from the original caller before these plans are routed.


### Recovery result against the public Luthebao baseline

The original public repository's own `supabase/seeds/data_tbl_plan.sql` contains the same 17 plan rows and exact reward references listed above. However, its corresponding `data_tbl_item_template.sql` does not contain item IDs `5939–5942` or `60901–60912`, and its `data_tbl_equipt_template.sql` does not contain equipment ID `1833`. Thus, the public Luthebao seed is internally incomplete for these references: it preserves the plan rows but not the referenced template definitions.

The currently connected Supabase account exposes only the Sirius project; the prior `Sthellyn2/mcgame` repository is private and the GitHub connection cannot read it. No matching private archive or SQL dump is present in the accessible Library files. Consequently, there is not yet a verified canonical source from which to restore these 17 templates.

**Disposition:** keep all 17 plan rows unchanged and keep the corresponding rewards blocked from production use until the canonical template records are obtained. Do not fabricate names, descriptions, icons, item types, quality, stack limits, or use behavior from neighboring IDs. The next required source is the prior project's item/equipment template dump (or a database export containing these exact IDs).


### Recheck against the Sthellyn-derived Sirius exports (2026-12-01)

The project owner confirmed that the game-data files currently in Sirius are the same dataset imported from Sthellyn. The recovery audit was therefore repeated against the actual Sirius repository exports and production database rather than treating Sthellyn as a separate required integration.

Verified repository exports:
- `docs/database/game_data/TBL_ITEM_TEMPLATE.json`: 6,468 records; none of IDs `5939–5942` or `60901–60912`.
- `docs/database/game_data/TBL_EQUIPT_TEMPLATE.json`: 1,872 records; no ID `1833`.
- `supabase/seeds/data_tbl_item_template.sql`: 6,469 INSERT lines representing 6,468 unique IDs (ID 15 appears twice); none of the 16 missing item IDs.
- `supabase/seeds/data_tbl_equipt_template.sql`: 1,872 INSERT rows; no equipment ID `1833`.

The same four public baseline files in Luthebao were checked and contain the same counts and omissions. The current Sirius JSON/SQL exports and the public baseline therefore do not contain the missing template definitions. This confirms the gap is already present in the imported game-data snapshot; it is not a failure to query the currently connected Sirius database.

A secondary reference search in the production database found no matching IDs in creature loot, quest awards, shop slots, item-award rows, or recipe products. The only surviving references are the 17 `TBL_PLAN` rows listed above. For plan `20300`, item ID `1833` does exist in `TBL_ITEM_TEMPLATE` as the item "Túi Quà Thăng Tinh Thạch", but it does not exist in `TBL_EQUIPT_TEMPLATE`; this is not a valid substitute for the required equipment template.

The source entities also do not provide a safe way to infer the missing templates: source `3-1273` resolves to an existing creature row, while `3-4573` and `3-4599` do not resolve in the current creature, NPC, NPC-creature, or scene-item-instance tables. Their original `st` keys and reward references must remain unchanged.

**Updated disposition:** no template row can be restored faithfully from the files and database currently in Sirius. Keep the 17 plan references intact and their grants blocked. The remaining valid recovery sources are an older Sthellyn database backup/export that predates this omission, or original client/server data outside the current imported snapshot. Do not infer full template attributes from neighboring IDs.


## Template behavior validation for the 17 unresolved references (2026-12-01)

A production read-only query rechecked every affected plan row, including the binding flag:

| Plan IDs | Template table / IDs | Source key | Quantity | Quality override | Bound | Stored `r` |
|---|---|---|---:|---:|---:|---|
| 20300 | Equipment 1833 (`ti=19`) | `3-1273` | 1 | 0.00 | yes | 1.000000 |
| 36104–36107 | Items 5939–5942 (`ti=29`) | `3-4573` | 1 each | 0.00 | yes | 0.150000 / 0.250000 / 0.200000 / 0.100000 |
| 36568–36579 | Items 60901–60912 (`ti=29`) | `3-4599` | 1 each | 0.00 | yes | 1.000000 each |

For these 17 rows, `qid=-1` and `p=0`. The stored `r` values are preserved exactly; their actual game-facing probability meaning is not certified by this check. In particular, they must not be converted to percentages or treated as independent guaranteed drops.

### Runtime behavior checked

- `TBL_PLAN.ti=29` is resolved as an item template; `ti=19` is resolved as an equipment template.
- Lotto claim uses `resolveBagGrant`, then `validateBagGrantTemplate`, and only then `AddItemWithBind`. A missing canonical template causes the claim to fail instead of creating a guessed item.
- The `b=1` flag is passed to the grant path as bound-on-pickup. `n=1` is preserved as the quantity. `q=0.00` means no quality override is recorded for these entries.
- Item use dispatch depends on the missing template's `type`, `use_type`, `req_level`, `kind`, `stack_max`, `skill_id`, `prop_type`, `propl_num`, and other fields. The server has type-specific handlers; without the actual row, it is impossible to certify whether an entry is a potion, book, package, material, pet item, or another effect.
- Equipment use/equip requires the real `position`, `kind`, `req_level`, `main_prop1/2`, `main_prop_num1/2`, `prop1/2`, `prop_num1/2`, `active_equip_id`, durability, appearance and related fields. The equip path rejects missing templates, invalid positions, pet-equipment kind 9, and broken equipment. None of these attributes can be reconstructed from the plan row.

### Validation disposition

**Plan metadata: validated. Template attributes and in-game effects: not validated, because the 17 template rows are absent from every accessible canonical export.** The item/equipment model structs and runtime dispatch contracts are present, but they describe the schema and mechanics, not the missing values. Neighboring IDs are not reliable substitutes.

No production data was changed and no item was granted during this validation. The new regression coverage enumerates all 16 missing item IDs plus equipment 1833 and requires the canonical-template validator to reject each absent record.
