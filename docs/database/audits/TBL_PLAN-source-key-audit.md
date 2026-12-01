# TBL_PLAN source-key audit

## Creature-template cross-check

The original Luthebao `supabase/seeds/data_tbl_creature.sql` contains exactly 2,016 unique creature template IDs (minimum 1, maximum 2,330). A set comparison found that the Sirius `data.data_tbl_creature` table has the same ID set: no missing IDs and no extra IDs.

## Unresolved `t=3` plan source keys

The Sirius production snapshot contains 2,268 distinct second-segment IDs in `st` for rows with `t=3`. Of these, 1,127 match a creature-template ID and 1,141 do not.

A further check found numeric overlaps between these source IDs and IDs in NPC, scene-item, NPC-creature-link, and map-creature tables. Those overlaps are not proof of source identity because numeric IDs are reused across unrelated tables. The `t`→source-table mapping remains an inference until the original server-side dispatch/caller is recovered.

Therefore the 1,141 unresolved keys are not missing rows in the creature-template import. Do not fabricate creature templates, remap IDs by numeric collision, or enable their plans automatically. Keep them unresolved until the original server-side source mapping is confirmed.

## Rate distribution and lotto distinction

For the 15,921 Sirius `t=3` plan rows:

- 15,019 rows have `0 < r <= 1`.
- 540 rows have `1 < r <= 100`.
- 2 rows have `r=150` (plan IDs 39115 and 39247; source keys `3-5385` and `3-5401`).
- 360 rows have `r=0`.

The current Sirius lotto code uses `R` as a relative weight for one selection from a lotto pool. This confirms lotto behavior only; it does not prove the combat-drop algorithm. The original server-side combat caller for `getPlanByRate` was not found in public Luthebao code search. Do not convert `r` by assuming percentages or copying the lotto roll into combat.
