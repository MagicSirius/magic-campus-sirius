# Secret Treasure Hunt — server implementation search findings

## Finding: the closest server-side pattern in the recovered data is the Maze system, not a matching Bí Cảnh implementation

The repository contains an exported server-script field in `TBL_MAZE.resultScript` (table ID 99), including the final-award script for the Mê Trận maze. The script demonstrates a legacy server-side pattern:

- Load the character with `getCharactor(cid)`.
- Read per-character event state from `mazeData[cid]`.
- Calculate EXP or rebirth merit using level-dependent constants.
- Grant the configured item package through `takePackageBySTWithBindedInit`.
- Update daily activity progress.
- Broadcast a system message on completion.

This is valuable architectural evidence for how legacy Magic Campus activities were implemented, but **it is not the Bí Cảnh / Secret Treasure Hunt implementation**. Do not copy the Maze formulas, reward arrays, rate weights, or reset rules into Secret Treasure Hunt.

## What the current source tree actually contains for Bí Cảnh

- Client board geometry: `TBL_MEVENT_MAP`, 103 cells.
- Client cell catalogue: `TBL_MEVENT_TYPE`, 19 definitions.
- Flash client UI and RPC call sites: `SecretTreasureHuntPanel.as`, `SecretTreasureHuntPlayerView.as`, related alert/auto-play panels.
- Sirius server: persisted feature state and initial callback only.
- Sirius server: no registered gameplay handlers found for roll/movement, post-stop resolution, die purchase, auto-play, friend help, release, or rankings.

## Why this is not enough to reconstruct the original logic

Unlike the Maze table, the Bí Cảnh tables contain board positions and cell presentation data, not a server result script or authoritative reward configuration. The client tooltip text and RPC names do not define random weights, reward quantities, battle outcomes, prices, schedules, or cooldown persistence.

## Next source search targets

1. Inspect the official Lezi website's public historical event pages and any linked downloadable data for version-matched rules.
2. Search all public mirrors/forks of `luthebao/mcgame` for the legacy server method family and alternative method names, not only the client RPC strings.
3. Inspect the remaining client code around event callbacks and achievement IDs 6401–6408 to enumerate exact observable state changes and expected callback payloads.
4. Compare all 19 `TBL_MEVENT_TYPE` records with the board's 103 cells and achievement requirements; keep presentation evidence separate from server-authoritative behavior.
5. If no authoritative server logic is found, implement only after the user explicitly approves a documented reconstruction, with the event kept disabled until end-to-end tests pass.

## Scope

Research/documentation only. No gameplay code, production database, event schedule, or access gate changed.
