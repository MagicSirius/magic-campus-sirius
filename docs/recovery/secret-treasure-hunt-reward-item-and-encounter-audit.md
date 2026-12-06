# Bí Cảnh — reward item IDs and encounter-source audit

Status: documentation-only. Static catalogue evidence was found; no reward grants, drop tables, battle handlers, or production settings were changed.

## 1. Ranking reward item templates recovered

The item-template seed contains eight dedicated Secret Treasure Hunt ranking gift packs. Their names/descriptions explicitly identify both ranking categories.

| Item ID | PT-BR interpretation | Catalogue description |
|---:|---|---|
| 5290 | Pacote campeão — ranking de pontos | Rank 1 score reward |
| 5291 | Pacote 2º lugar — ranking de pontos | Rank 2 score reward |
| 5292 | Pacote 3º lugar — ranking de pontos | Rank 3 score reward |
| 5293 | Pacote Top 10 — ranking de pontos | Top 10 score reward |
| 5294 | Pacote campeão — ranking de velocidade | Rank 1 speed reward |
| 5295 | Pacote 2º lugar — ranking de velocidade | Rank 2 speed reward |
| 5296 | Pacote 3º lugar — ranking de velocidade | Rank 3 speed reward |
| 5297 | Pacote Top 10 — ranking de velocidade | Top 10 speed reward |

Source: `supabase/seeds/data_tbl_item_template.sql`, records 5290–5297.

This is strong evidence that the source dataset contains separate reward packs for the two leaderboards, and that the reward system distinguishes 1st/2nd/3rd/Top-10 tiers. It does **not** prove these packs' internal contents, claim timing, bind behavior at grant time, or whether the 2015 official announcement's exact reward quantities are identical to this data revision.

The 2015 MC.Lezi announcement independently lists rewards for both weekly score and fastest-round rankings. Do not assign historical quantities to these item IDs until the pack contents are recovered from authoritative package-award data.

## 2. Real Soul Crystal consumable IDs found

The same item-template seed contains a sequence of consumables that convert into the Real Soul Crystal currency:

| Item ID | Name | Explicit item description |
|---:|---|---|
| 5298 | Kết Tinh Thần Dụ Nhỏ | Opens to grant 100 Real Soul Crystals |
| 5299 | Kết Tinh Thần Dụ Trung | Opens to grant 200 Real Soul Crystals |
| 5300 | Kết Tinh Thần Dụ Lớn | Opens to grant 300 Real Soul Crystals |
| 5301 | Kết Tinh Thần Dụ Cực Lớn | Opens to grant 400 Real Soul Crystals |
| 5302 | Kết Tinh Thần Dụ Siêu Lớn | Opens to grant 500 Real Soul Crystals |

The server currency descriptor identifies this currency as `realSoulCrystal` / “Kết Tinh Thần Dụ” (`internal/domain/character/currency_keys.go`). These are concrete IDs for the reward family named in the Secret Treasure Hunt chest tooltips. However, the static catalogue does not prove that the event's small/medium/large chest directly grants one of these five consumables; the client callback only transports a single item-template ID and the event drop mapping remains missing.

## 3. Special encounter NPC rows are placeholders, not combat definitions

The event type catalogue maps the three “Ô Đại Thánh” variants to NPC IDs 2348, 2349, and 2350. The NPC seed rows show:

- 2348 — Độc Dịch Thú
- 2349 — U Ảo
- 2350 — Tư Tế Bí Cảnh

All three are NPC type 29 display/presentation records on virtual map 999. Their `scriptOff` values are NULL and their `skill` values are empty. The event NPC rows 2335–2347 for silver, minigame, EXP, spring, traps, chests, transfer, and battle marker are likewise type-29 presentation records, not battle scripts.

A search of the exported `data_tbl_npc_creature` found no assignments for NPC IDs 2348–2350. The exported `TBL_NPC_PLAN` is empty. Therefore the available Sirius export does not tell us what creatures, skills, loot plans, or combat scripts the three special-creature cells should launch.

Important: the label “Ô Đại Thánh” and the NPC sprite/name are not enough to infer the encounter opponent or its battle outcome. Do not wire these NPC IDs directly into the normal NPC battle flow.

## 4. What this establishes and what remains missing

| Area | Newly established | Still missing |
|---|---|---|
| Score ranking prizes | IDs 5290–5293 and tier labels | Pack contents, claim protocol, eligibility/window |
| Speed ranking prizes | IDs 5294–5297 and tier labels | Pack contents, claim protocol, tie-break |
| Chest reward family | Crystal consumables 5298–5302 and amounts 100–500 | Which chest grants which item, materials IDs/weights |
| Special creature cells | NPC display IDs and names 2348–2350 | Actual battle opponents, skills, scripts, outcomes, drops |
| Silver/EXP/traps | Presentation NPCs only | Amounts, timers, probabilities, authoritative effects |

## 5. Next technical search

1. Find the actual package-content table/seed or item-use script that expands item templates 5290–5297.
2. Cross-reference item templates 5298–5302 with event-specific plan/award records, if any exist in another export or runtime source.
3. Search the Lezi historical site for later Bí Cảnh announcements that identify changes to ranking rewards or activity rules.
4. Locate server-side event scripts or runtime traces for callback types 4–8, 10, 12, and 14–17.
5. Keep the entry gate closed and do not implement guessed rewards or encounters.

## Scope

Research/documentation only. No code handlers, SQL migrations, player inventories, currency balances, rankings, or production services were changed.


## 6. Package contents verified against live Supabase (2026-12-06)

The production `data.data_tbl_item_award` rows for item IDs 5290–5297 were queried directly. This resolves the prior uncertainty about package contents. All rows have `rate=100` and `payload.guaranteed=true`.

The five guaranteed reward components are:
- Award type 35, award ID 227: 200 or 100 units of the game currency `realSoulCrystal` (currency ID 227; confirmed in `internal/domain/character/character.go`). This is a currency award, not item-template 227.
- Award type 29, item 4979: Contract Stone.
- Award type 29, item 4913: Chaos Magic Crystal.
- Award type 29, item 4841: Infinite Dust.
- Award type 29, item 4758: Divine Realm Crystal.

Verified package matrix:

| Package | Category / place | Real Soul Crystal | Contract Stone | Chaos Magic Crystal | Infinite Dust | Divine Realm Crystal |
|---:|---|---:|---:|---:|---:|---:|
| 5290 | Score — 1st | 200 | 35 | 35 | 35 | 5 |
| 5291 | Score — 2nd | 200 | 30 | 30 | 30 | 3 |
| 5292 | Score — 3rd | 100 | 25 | 25 | 25 | 2 |
| 5293 | Score — Top 10 | 100 | 20 | 20 | 20 | — |
| 5294 | Speed — 1st | 200 | 35 | 35 | 35 | 5 |
| 5295 | Speed — 2nd | 200 | 30 | 30 | 30 | 3 |
| 5296 | Speed — 3rd | 100 | 25 | 25 | 25 | 2 |
| 5297 | Speed — Top 10 | 100 | 20 | 20 | 20 | — |

The quantities match the 2015 MC.Lezi announcement exactly. The item-award data independently confirms the same tier schedule for both ranking categories. This confirms package contents and currency semantics; it does not establish that the 2015 weekly schedule or eligibility remained active in the 2020 client revision.

## 7. Claim NPC identified; dialogue actions are still stubs

A targeted query of the live production `data.data_tbl_npc` by East Xuan City map ID 9 found the exact NPC:

| Field | Verified value |
|---|---|
| NPC ID | **2351** |
| PT-BR name | Emissário do Reino Secreto |
| Map | 9 (Dongxuan / East Xuan City) |
| Coordinates | 987, 961 |
| NPC type | 1 |
| Resource code | `2060090000010` |
| `func_info`, `qid`, `script_off` | NULL |

This corrects the earlier search conclusion: the NPC row does exist. The prior name search missed it because the PT-BR name was not among the search terms. The board-cell NPCs 2335–2350 remain separate presentation placeholders.

The current server already has an NPC menu branch for ID 2351 in `internal/presentation/rtmp/handlers/npc/npc_click.go`, with four options:
- `enter_secret_realm`
- `receive_ranking_reward`
- `receive_speed_ranking_reward`
- `secret_realm_guide`

However, `internal/presentation/rtmp/handlers/npc/npc_script.go` groups all four function IDs into a placeholder response: “Este recurso ainda está em desenvolvimento.” Therefore the menu is wired, but none of these actions currently performs the real event behavior or reward redemption.

The client panel has two leaderboard read calls (`getSTHScoreRank` and `getSTHSpeedRank`), but no dedicated claim-reward RPC was found. The existing claim entry points are NPC dialogue functions, so implementation should extend the existing `NpcScript` dialogue dispatch rather than inventing a new client RPC.

The exact historical server-side dialogue script, claim-window timezone/cadence, and eligibility semantics are still not recovered. Keep both claim actions disabled until the authoritative period and finalized ranking rows exist. When implemented, the claim must verify the caller's character against a finalized ranking snapshot, select the correct package (5290–5297), deliver through the standard item-award pipeline, and atomically transition the claim ledger to granted so retries cannot duplicate rewards.


## 8. NPC 2351 safe dialogue implementation (2026-12-06)

Branch `feat/secret-treasure-hunt-npc-safe-dialogue` replaces the generic placeholder response for the four NPC actions with an explicit safe-state handler:
- `secret_realm_guide` now describes the two ranking categories and the verified package tiers/contents.
- `enter_secret_realm` clearly reports that entry is not enabled.
- `receive_ranking_reward` and `receive_speed_ranking_reward` clearly report that claims remain disabled until a valid finalized ranking is published.
- Unknown NPC function IDs are not intercepted by this handler.

Tests cover all four actions, fail-closed responses, unknown-action pass-through, and all eight package IDs. This is intentionally a dialogue/guide step only. It does not create event periods, calculate score/time, create ranking snapshots, grant package items, or mark claims as paid. It avoids presenting an invented weekly schedule/timezone as current policy.

The production persistence tables remain empty and there is no atomic transaction joining the claim ledger to the existing item-award/inventory pipeline. Therefore reward claims must remain disabled; enabling them before transactional delivery would risk duplicate or lost rewards.


## 9. Read-only reward eligibility query (2026-12-06)

Branch `feat/secret-treasure-hunt-reward-eligibility` adds `player.get_secret_treasure_hunt_reward_eligibility(character_id, ranking_type)` and a `StatFeatureRepository` method. The function:
- Accepts only `score` or `speed` and a positive character ID.
- Selects only the latest finalized period.
- Looks up that character's persisted rank in the requested category.
- Maps score ranks 1/2/3/4–10 to packages 5290/5291/5292/5293; speed ranks 1/2/3/4–10 to 5294/5295/5296/5297.
- Checks the corresponding claim ledger row: `granted` is reported as already claimed, and `pending` as claim in progress; either state blocks eligibility.
- Returns structured eligibility/reason, period, rank, category, and package ID.

The function is `STABLE`, read-only, `SECURITY DEFINER` with a fixed search path, and executable only by `service_role`. It does not reserve a claim, create a claim row, mutate rankings, or grant inventory. This is deliberately a separate eligibility-read step; redemption still requires a single transaction that locks the character, inserts/locks the unique claim row, adds package contents via the standard item-award pipeline, and marks the claim granted only after every award succeeds. The current item grant service's ordinary call alone is not sufficient evidence of atomicity.


## 10. Atomic NPC reward redemption implementation (2026-12-06)

Branch `feat/secret-treasure-hunt-atomic-reward-claim` adds the transactional redemption path and wires it to NPC 2351:
- `StatFeatureRepository.RedeemSecretTreasureHuntReward` acquires the canonical character row lock with `RunInCharacterTransaction`.
- It selects the latest finalized period, verifies the character's persisted rank in the requested category, and maps only positions 1–10 to the already verified package IDs 5290–5297.
- It inserts the unique `pending` claim row, invokes the supplied package grant callback using the same transaction context, and changes the claim to `granted` only after the item grant succeeds.
- Any grant/ledger error rolls back both the inventory mutation and claim reservation. A repeated granted claim returns `AlreadyClaimed`; a pending claim is rejected without a second grant.
- NPC 2351 grants the package template itself through the normal `ItemService.AddItemToSlot` pipeline (type 550 templates are stored as ordinary consumable inventory items), then sends the Flash `onAddItem` and `onAddCharactorSlot` callbacks after the transaction returns successfully.
- The handler verifies the package template is loaded before writing and logs rejected attempts.

The standard cached item repository detects the shared PostgreSQL transaction context, writes to the underlying repository in that transaction, and defers cache updates until commit. This is the basis for keeping the claim ledger and package-item insertion atomic.

This does not activate the event calendar or manufacture ranking rows. Production currently has no finalized period and no ranking rows, so the claim path rejects all players until authoritative finalized snapshots are present. The event-entry action remains closed. No live player inventory or claim rows were modified during this implementation.
