# NPC 1726 — Sứ Giả Tinh Linh Thủ Hộ

Reference: Luthebao `TBL_NPC` and `TBL_SHOP_SLOT`.
- NPC ID: 1726
- Shop ID: 96
- The NPC record in the reference has no `func_info` menu; it exposes the shop directly.
- The shop contains 25 active slots, all priced with ordinary gold (`gt=1`), not bound gold or event points.
- Slot 4469 / item 4030 duplicated position 100 with item 3394; the Sirius migration moves item 4030 to position 105 so it has its own visible slot.

## Complete shop item template IDs

| Group | Item template IDs |
|---|---|
| Fairy gift bags | 3394 (Rocky), 3395 (Băng Nữ Koura), 3396 (Puca), 3397 (Rồng Xanh Abu), 3398 (Yêu Tinh Nicole), 3609 (Tuần Lộc Miya), 4030 (Thần Chết) |
| Fairy skill books | 3579, 3580, 3581, 3582, 3987, 3995, 3996, 3997, 3998, 4000, 4001, 4003, 4004, 4005, 4006, 4007, 4008 |
| Fairy skill upgrade book | 3583 |

The 17 skill books are learned through the fairy panel `onSkill` RPC and `SkillItemToTblSkill` mapping. Item 3583 is consumed by `upFairySkill` for skill upgrades. The seven fixed gift bags now open through the fairy roster (`onAddFairy`), using exact `TBL_FAIRY_TEMPALTE` IDs rather than the regular pet roster.

## VIP experience rule

Each successfully spent unit of ordinary gold (`char.Gold` / currency type 4) grants one PM/VIP experience point. Bound gold, silver, points, bonus/E-point and event currencies do not grant PM experience. Shop purchase and fairy-system gold charges use the premium service after the gold transaction is saved.
