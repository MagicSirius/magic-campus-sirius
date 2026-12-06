# Lezi / Luthebao ↔ Sirius — repository and data divergence audit

**Audit basis:** GitHub recursive Git trees on `main`, plus direct raw-file comparison of the differing game-data JSON files.  
**Scope:** source comparison only. No game code, database, client SWF, or production service was changed by this audit.

## Executive result

The two repositories are related, but they are not identical forks anymore.

| Measure | Result |
|---|---:|
| Luthebao tracked blobs in recursive tree | 12,914 |
| Sirius tracked blobs in recursive tree | 13,182 |
| Paths added in Sirius vs Luthebao | 250 |
| Paths removed in Sirius vs Luthebao | 0 |
| Shared paths with different Git blob SHA | 345 |
| Shared game-data JSON files | 133 |
| Additional Sirius localized game-data copies | 2 |

The recursive tree comparison is a snapshot comparison of the current `main` refs. It does not prove runtime activation or production behavior.

## Game-data JSON comparison

The source `docs/database/game_data/` contains 133 JSON files in Luthebao and 135 in Sirius.

- All 133 Luthebao table filenames are present in Sirius.
- 129 of the shared table files have the same Git blob SHA.
- 4 shared table files differ.
- Sirius has 2 additional localized copies: `TBL_CREATURE_HANDBOOK.pt-BR.json` and `TBL_PET_TALENT.pt-BR.json`. Each localized copy currently has the same blob SHA as its corresponding Sirius base JSON file; these are duplicate copies, not distinct translations in content.

### The four differing tables

| Table | Luthebao records | Sirius records | Observed difference |
|---|---:|---:|---|
| `TBL_ANSWER` | 3,627 | 3,627 | 19 records differ; inspected examples show Vietnamese question/answer text replaced with Portuguese. |
| `TBL_CLASS` | 6 | 6 | 5 records differ; inspected fields are class names and descriptive text translated into Portuguese. |
| `TBL_CREATURE_HANDBOOK` | 92 | 92 | 91 records differ; inspected fields are pet names and descriptions translated into Portuguese. |
| `TBL_PET_TALENT` | 1,024 | 1,024 | 1,023 records differ; inspected fields are talent names and descriptions translated into Portuguese. |

For the two pet-related tables, Sirius JSON includes translation metadata stating the language is `pt-BR`, identifying translated fields, and recording that IDs/relationships/numeric data were preserved. The JSON files do not have identical blob hashes to Luthebao, but their record counts are unchanged.

**Important:** The counts above are based on record-by-record JSON comparisons. The sample field comparisons establish the nature of the changes shown; they are not a proof that every numeric field across every record is identical. Before any bulk import or overwrite, perform a schema-aware field-level validation.

## Repository-level divergence

The complete recursive tree comparison found 250 paths present only in Sirius and 345 shared paths whose content differs. No Luthebao path was absent from Sirius in this snapshot.

### New Sirius paths by area

| Area | Added paths |
|---|---:|
| `.github/workflows` | 22 |
| `internal/application` | 64 |
| `internal/domain` | 10 |
| `internal/gamedata` | 5 |
| `internal/infrastructure` | 13 |
| `internal/presentation` | 20 |
| `dashboard/src` | 11 |
| `supabase/migrations` | 57 |
| `docs/audits` | 13 |
| `docs/research` | 8 |
| `docs/plans` | 5 |
| `docs/memory` | 3 |
| `docs/recovery` | 2 |
| Other files and directories | 17 |

This establishes that Sirius contains substantial additional application code, admin features, migrations, CI workflows, research/audit documents, and recovery tooling beyond the Luthebao base.

### Notable changed paths

- `internal/application`, `internal/domain`, `internal/infrastructure`, and `internal/presentation`: many shared Go files changed. These need package-by-package review to classify behavior, not just filenames.
- `docs/client`: 13 shared ActionScript files changed, including language configuration, player/client logic, global callbacks, fairy UI, boss daily panel, PRS panel, pet panel, quest manager/panel, and system shop panel.
- `dashboard/src`: admin APIs, item/loot/boss-loot interfaces, player tabs, and other dashboard files differ.
- `supabase/seeds`: 7 shared paths differ; inspect separately from static game-data exports.
- `docs/database/details`: 6 shared table-detail documents differ, including Creature Handbook and Plan documentation.
- Sirius adds a number of focused audit workflows, including RPC coverage, original shop checks, language checks, and SWF validation.

## Interpretation and next actions

1. **Do not replace Sirius game data wholesale with Luthebao exports.** The Sirius branch contains PT-BR adaptations and intentional project-specific behavior.
2. Compare the remaining 129 identical static table exports with the actual runtime loaders and database seeds. Identical exports do not prove they are imported, enabled, or used.
3. Review the four differing tables with typed field diffs. Preserve localized text and confirm numeric/relationship fields before considering synchronization.
4. Review the 57 added Supabase migrations and seven changed seed paths to understand what database-backed features Sirius added.
5. Review new and modified Go packages by system: combat, quests, items/equipment, pets, economy, wings/mounts, dungeons/events, guild/social, achievements, and admin.
6. Cross-check each candidate feature against ActionScript panels/RPC calls and the Go handler/service. A data table or UI panel alone does not prove the server-side feature works.
7. Maintain a discrepancy register with one status per system: `implemented`, `partial`, `data-only`, `client-only`, `server-only`, `disabled`, `missing`, or `needs-runtime-test`.

## Evidence and limitations

- Git blob SHA comparisons were made from the recursive `main` trees of `luthebao/mcgame` and `MagicSirius/magic-campus-sirius`.
- The four differing JSON files were fetched from each repository's `main` branch and parsed for record counts and record-level differences.
- No live Lezi server/database was accessed in this audit.
- The Fiddler traffic screenshots previously shared are not used as a substitute for source-level server behavior.
- No production state, player data, or live database rows were queried or modified.
