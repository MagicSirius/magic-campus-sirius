# Secret Treasure Hunt — live reward configuration and item-use gap

Audit date: 2026-12-06
Scope: read-only audit of the connected Sirius Supabase project and current server source.
Status: documentation only. No database rows, player inventories, gameplay handlers, or production services were changed.

## 1. Live database: reward table is not populated for this event

A read-only query against the live Sirius project returned:

| Check | Live result |
|---|---:|
| All rows in `data.data_tbl_item_award` | 3 |
| Award rows for item templates 5290–5297 | 0 |
| Award rows for item templates 5298–5302 | 0 |
| Ranking package templates 5290–5297 | 8 |
| Crystal consumable templates 5298–5302 | 5 |

All three existing award rows are for item template 2829 (the beginner wing pack), with award IDs 1676, 1677, and 1678, award type 19, one each, rate 100. Thus the earlier historical audit that described the table as empty is now outdated: the table currently contains three rows, but none belongs to Bí Cảnh.

## 2. Ranking packages exist but have no opening configuration

The live item-template records confirm:

| Item ID | Catalogue name | Intended ranking |
|---:|---|---|
| 5290 | Quà Quán Quân Thám Hiểm Bí Cảnh | Score rank 1 |
| 5291 | Quà Hạng 2 Thám Hiểm Bí Cảnh | Score rank 2 |
| 5292 | Quà Hạng 3 Thám Hiểm Bí Cảnh | Score rank 3 |
| 5293 | Quà Top10 Thám Hiểm Bí Cảnh | Score Top 10 |
| 5294 | Quà Quán Quân Tốc Đấu Bí Cảnh | Speed rank 1 |
| 5295 | Quà Hạng 2 Tốc Đấu Bí Cảnh | Speed rank 2 |
| 5296 | Quà Hạng 3 Tốc Đấu Bí Cảnh | Speed rank 3 |
| 5297 | Quà Top10 Tốc Đấu Bí Cảnh | Speed Top 10 |

All eight have `type=550`, `use_type=1`, `i1=i2=i3=0), and their descriptions say they are opened by double-clicking. But no `TBL_ITEM_AWARD` rows define their contents.

The server's current item-use flow explains the practical result:
- The type-550 quest-item handler delegates to the award handler only when award rows exist.
- The simple-box fallback requires `use_type=1` and `i1>0); these eight templates have `i1=0`.
- The gift-box fallback is for selectable pet packs; these ranking descriptions do not describe selectable pet lists.
- The quest-item handler therefore reaches `ErrCannotUseItem` for these packages unless another verified item-specific route is added.

Conclusion: the ranking reward items are catalogue placeholders, not currently configured, openable reward packages. Do not grant them as complete rewards or add guessed award rows.

## 3. Crystal consumables are a separate currency path, and their use is not wired

The live templates 5298–5302 are all type 550, character-usable, with no direct item payload (`i1=i2=i3=0)). Their Vietnamese descriptions state:

| Item ID | Item name | Stated grant |
|---:|---|---:|
| 5298 | Kết Tinh Thần Dụ Nhỏ | 100 Kết Tinh Thần Dụ |
| 5299 | Kết Tinh Thần Dụ Trung | 200 Kết Tinh Thần Dụ |
| 5300 | Kết Tinh Thần Dụ Lớn | 300 Kết Tinh Thần Dụ |
| 5301 | Kết Tinh Thần Dụ Cực Lớn | 400 Kết Tinh Thần Dụ |
| 5302 | Kết Tinh Thần Dụ Siêu Lớn | 500 Kết Tinh Thần Dụ |

Important distinction: `Kết Tinh Thần Dụ` is the PRS / Pet Real Soul currency (`realSoulCrystal`), not the separate character Spirituality balance.

The existing `spiritualityCrystalEffectHandler` does not handle 5298–5302. Its fixed item list is 2336, 2992, 2993, and 2994; it separately handles 2480 and 5903. The handler's amount map must not be reused for these five items.

The current `questItemEffectHandler` checks its spirituality handler, award rows, verified pet bags, selectable pet gift boxes, and other pet-bag routes. With no award rows and no verified special route for 5298–5302, these items currently fall through to `ErrCannotUseItem`.

The PRS service already deducts `realSoulCrystal` when exchanging PRS chips. That proves the currency is used by the Pet Real Soul system, but it does not provide a grant route for these consumable items. A separate, explicitly verified currency-grant handler is needed.

## 4. What the chest tooltips actually establish

The exported `TBL_MEVENT_TYPE` records say:
- Small chest: random 100 Kết Tinh Thần Dụ or level-4 materials.
- Medium chest: random 100 Kết Tinh Thần Dụ, level-5 materials, or Tinh Hồn Linh Giáp.
- Large chest: a large amount of Kết Tinh Thần Dụ, high-grade gems, or high-grade Tẩy Tủy Đan.

This is a list of possible reward families from tooltips, not a full reward table. The live database has no event-specific award rows and no mapping from chest callback types 4–6 to concrete item IDs, currency deltas, or probabilities. In particular, the five crystal consumables' face values (100–500) do not prove that the small chest grants item 5298, or that any chest grants one of these consumables.

The Flash client callback for chest types 4 and 5 expects an item template ID for the notification; type 6 opens the end/reward panel with an item template ID. That is a presentation contract, not proof of which server reward is selected.

## 5. Ranking package reward delivery remains a separate unresolved system

The package templates identify the intended final leaderboard tiers, but the earlier RPC audit found no registered score-rank or speed-rank handlers in Sirius. The source also has achievement records 6401–6408 for score ranks and timed completion, but no verified event-specific achievement hooks.

Therefore there are at least three independent missing pieces:
1. Event scoring, timer, and ranking aggregation/finalization.
2. Award selection and delivery for chest callbacks 4–6.
3. Creation and opening of the eight leaderboard reward packages.

Do not collapse these into a single guessed `TBL_ITEM_AWARD` migration. Each has different triggers and idempotency requirements.

## 6. Recommended next work

1. Recover the original Lezi/server reward definitions or a complete original `TBL_ITEM_AWARD` dataset for IDs 5290–5302 and the three chest types.
2. Identify exact award types, award IDs, counts, weights, quality/bind behavior, and whether rewards are guaranteed or a single weighted pick.
3. Implement a dedicated grant route for 5298–5302 that adds `realSoulCrystal` currency, with inventory consumption and currency refresh in one safe operation.
4. Add open-package configuration only after authoritative package contents are found.
5. Keep the event entry gate closed until movement, chest resolution, battle cells, rankings, and reward claims are all implemented and tested.

## 7. Validation queries

The following read-only checks reproduced the live results:

```sql
select count(*) from data.data_tbl_item_award;

select item_id, count(*) as award_rows
from data.data_tbl_item_award
where item_id between 5290 and 5302
group by item_id
order by item_id;

select id, name, type, use_type, i1, i2, i3, info
from data.data_tbl_item_template
where id between 5290 and 5302
order by id;
```

## Scope and safety

Read-only Supabase queries and source inspection only. No SQL migration, reward configuration, player grant, code handler, CI run, deploy, or production state change was performed.
