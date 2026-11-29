# Type 509 reward-item audit (Sirius)

Audit date: 2026-11-29  
Source database: Sirius Supabase project `ikjqpgejmqljiqmogmhy`  
Reference baseline: accessible `luthebao/mcgame` repository.

## Live database findings

The query `data.data_tbl_item_template WHERE type = '509' AND use_type = '1'` returns **97 rows**.

- All 97 have a non-empty description.
- None has a non-zero direct `i1/i2/i3` item parameter.
- 51 descriptions/names match key-related terms.
- 15 descriptions/names mention pets or beasts.
- 36 descriptions match chest, opening, or random-reward terms.
- These keyword groups overlap and must not be added together.
- `data.data_tbl_item_award` currently contains **0 rows**.

The 97 records therefore cannot be considered reward-complete merely because their item templates exist. In particular, key-like items need their original reward configuration restored before their contents can be verified. Do not invent reward IDs, counts, or rates.

## Pet-related type 509 records requiring source-backed reward definitions

The current descriptions identify several items that can award pets, including:

- 273 — Chìa Khóa May Mắn
- 1169 — Chìa Khoá Kim Ngưu
- 1531 — Chìa Khóa Dứa Mật
- 1540 — Chìa Khóa Long Hồn
- 1624 — Chìa Khóa Nữ Tỳ
- 1878 — Chìa Khóa Đinh Long
- 2354 — Chìa Khóa Thần Thú
- 2407 — Chìa Khóa Momo
- 2787 — Túi Rồng Cao Cấp
- 3276 — Chìa Khóa Nữ Thần
- 3689 — Búa Vạn Thú

This is a keyword-derived candidate list, not a complete reward mapping. Some descriptions say the item can award a pet alongside other rewards, so the actual award table and probabilities are needed.

## Gift-bag validation findings

- Item 4817 declares 10 choices but names only 9 pets. The nine exact creature mappings are Thỏ Baby (903), Momo (776), Nhím Xanh (876), Kim Hổ (735), Công Chúa Ác Ma (722), Hoàng Tử Thiên Sứ (721), Kỳ Kỳ (1270), Hắc Nhân Mã (1672), and Đại Thánh Chí Tôn (2145). The tenth option is not present in the description and remains unknown. The server now rejects this incomplete choice list instead of offering an incomplete menu.
- Item 5266 names five options, all resolved exactly to creature template IDs 2073 (Thiên Ma Chiến Tướng), 2075 (Thái Cổ Cự Nhân), 2076 (Mãng Xà Thượng Cổ), 1671 (Nai Xanh), and 2074 (Ma Nhãn). Regression coverage verifies all five choices.
- Item 5978 names Camy (1088), Dê Con II (728), Loni (1151), and Pony Cam. The first three resolve exactly. The creature table contains Pony (1177) and Pony【Tiến Hóa】 (1427), but no exact Pony Cam template; neither is substituted automatically. The server rejects the incomplete list rather than awarding the wrong pet.
- Item 6050 declares 12 blue pets but does not name them in the item description. Its options remain unverified; the server refuses to fabricate or auto-grant a guessed set.

## Decimal quality

The player table stores pet growth in `player.character_pets.grow_rate NUMERIC(5,3)`, which supports values such as 1.630. Flash gift-box choice quality is sent in tenths (for example, growth rate 1.63 is represented as `q = 16.3`); pet creation converts that back to the raw growth rate.

## Reproducible checks

```sql
select count(*)
from data.data_tbl_item_template
where type = '509' and use_type = '1';

select count(*)
from data.data_tbl_item_award;

select count(*)
from data.data_tbl_item_template
where type = '509' and use_type = '1'
  and (coalesce(i1, 0) <> 0 or coalesce(i2, 0) <> 0 or coalesce(i3, 0) <> 0);
```

## Release gate

Do not publish or merge unverified reward mappings. Restore the original populated `TBL_ITEM_AWARD` export (or an authoritative equivalent) first, then reconcile item IDs, award IDs, types, quantities, probabilities, and quality values. Test item consumption, inventory capacity, pet granting, and player choice in the game before deploying to Railway.
