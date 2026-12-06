# Lezi / Magic Campus recovery — status and audit index

> Status: documentary index only. This file does not certify that the listed mechanics are implemented, that every historical value applies to the Sirius build, or that all 40 research batches have been independently source-verified.

## Purpose

Preserve the recovery effort as a source-aware comparison project across:

1. Original Magic Campus / Lezi documentation and historical announcements.
2. The Luthebao `mcgame` codebase and its available client/data references.
3. The current Magic Campus Sirius implementation and its intentional overrides.

The Lezi material is a reference for investigation, not an instruction to overwrite Sirius behavior. Historical values must be checked against the relevant game version, data tables, client protocol, and existing Sirius requirements before implementation.

## Repository context

The existing project knowledge base already documents the server architecture, 133 game-data table references, feature memories, client contracts, and implementation details:

- [Project Knowledge Base](../PROJECT_KNOWLEDGE_BASE.md)
- [Game-data table index](../database/INDEX.md)
- [Implementation details](../details.md)
- [Client reference](../client/)

The repository README explicitly describes the decompiled client under `docs/client/` as read-only. Do not modify it as part of this documentation effort.

## Research areas covered in the conversation

The 40-batch plan has been discussed across these broad areas. This list is a navigation aid, not proof of complete recovery.

| Area | Topics to verify |
|---|---|
| Characters and classes | Primary/secondary attributes, class progression, skills, level caps |
| Rebirth | Rebirth gates, merit, military ranks, magic formations, exclusive skills and visuals |
| Combat | Element relationships, attack/defense, accuracy/evasion, critical, penetration, PvP modifiers |
| Equipment | Star enhancement, tier evolution, binding, sets, celestial weapons |
| Pets | Fusion, aptitude, rebirth, growth pills, skills, soul-life, equipment and sets |
| Wings and mounts | Fusion, quality, feathers, attributes, appearance, evolution |
| Economy | Gold, Gold Paper, Silver, Silver Paper, bonus currency, shop prices and binding |
| Crafting and enchantment | Materials, probabilities, failure protection, attribute rerolls |
| Dungeons and mazes | Entry requirements, floors, maps, bosses, resets and rewards |
| Bosses and Monster Log | HP, skills, EXP, drops, drop probabilities, respawn and daily limits |
| Quests and professions | Prerequisites, daily limits, class promotions, gathering and crafting |
| Guilds and social | Buildings, contribution, guild skills, brotherhood, marriage and PvP |
| Events | Schedules, lines, participation limits, rewards and seasonal variants |
| Recent expansions | New instances, minigames, runes, energy crystals and other later systems |

## Evidence and confidence rules

Every mechanic added to a future detailed record should carry:

- Original title and translated title (translation marked provisional when uncertain).
- Source URL, publication/update date, and the exact page or file inspected.
- Game/version context and whether the value is historical, current, promotional, or operator-specific.
- Exact requirements, costs, probabilities, limits, rewards, IDs, and units when actually documented.
- Confidence: `verified-source`, `cross-checked`, `partial`, or `unverified`.
- Sirius comparison: `present`, `missing`, `different-by-design`, or `not-yet-checked`.

Do not turn estimates, translated guesses, screenshots without readable values, or values from another operator/game into production constants. Do not infer missing drop rates, formulas, IDs, or schedules.

## Known version conflicts to resolve

The research notes have identified possible version-dependent differences that must remain unresolved until the original source and code are compared:

- Monster Log daily attempt limits and reward rules.
- Maze level gates, entry costs, floors, and reset behavior.
- Rebirth prerequisites and retroactive attribute grants.
- Star-enhancement failure behavior and protection items.
- Pet aptitude/quality coefficients and transformation rules.
- Wing fusion/evolution probabilities and visual mapping.
- Elemental damage relationships and combat modifier order.
- PvP damage scaling.
- Event schedules, server lines, and reward limits.

A conflict should be recorded with both source references; do not silently select one value.

## Sirius-specific overrides — preserve separately

The following are project requirements previously specified for Magic Campus Sirius. They are not claims about the original Lezi rules and must be validated against the current implementation before changing them:

- Global shop discount: 40%.
- Diamond EXP: 1:1 for Gold spent; Gold Paper does not grant Diamond EXP.
- Daily Diamond EXP cap: 2,000, once per day, reset at 00:00.
- Items bought with Gold Paper are bound; items bought with Gold are unbound.
- Gold-funded enchantment: 2 Gold per dust unit.
- Awakening failure increment: +5 percentage points.
- Character level-up: +1 point to each primary attribute and +5 freely distributable points per level, preserving initial base attributes.
- Monster Log death/flee must not consume a ticket.
- Automatic Sanctity missions: VIP 3+, 200,000 Silver (not Silver Paper), once daily, 15-minute panel timer.

These overrides must be checked against the latest accepted Sirius requirements and implementation notes; this list is not a deployment checklist.

## Required next steps

1. Create one detailed document per system, using the evidence fields above.
2. Attach source URLs and publication dates to each individual numeric claim.
3. Compare documented mechanics with the existing `docs/database/` table definitions and `docs/memory/` feature notes.
4. Inspect the Luthebao implementation and client protocol before deciding whether a system is absent or merely disabled.
5. Record differences between Lezi, Luthebao, and Sirius in a discrepancy log.
6. Add tests and acceptance criteria before implementing any change.
7. Keep documentation-only changes separate from game-code, database, SWF, and deployment changes.

## Safety and scope

This branch is documentation-only. It does not modify game code, SQL migrations, seeds, client SWFs, Railway configuration, Supabase data, or production services. No CI result or deployment should be inferred from this document.
