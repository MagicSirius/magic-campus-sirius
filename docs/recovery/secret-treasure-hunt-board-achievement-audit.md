# Secret Treasure Hunt — board distribution and achievement integration audit

Status: evidence-only follow-up to the merged RPC contract audit. No gameplay behavior, achievement progress, or production data changed.

## Board layout: all 103 cells

The exported `TBL_MEVENT_MAP` has 103 sequential rows. Counting its `meventId` values against `TBL_MEVENT_TYPE.id` gives:

| Cell definition (record ID) | Client meaning | Count on board | Cell positions |
|---:|---|---:|---|
| 1 | Start | 1 | 1 |
| 3 | Ordinary path | 67 | 2–102 (see source table for exact positions) |
| 4 | Small chest | 6 | 8, 24, 40, 62, 79, 95 |
| 5 | Medium chest | 5 | 16, 32, 54, 76, 87 |
| 6 | Large chest | 1 | 103 |
| 8 | Special creature variant 1 | 4 | 5, 28, 59, 83 |
| 9 | Special creature variant 2 | 4 | 12, 36, 66, 91 |
| 10 | Special creature variant 3 | 4 | 20, 44, 70, 99 |
| 11 | Spatial transfer | 2 | 49, 57 |
| 13 | Minigame (tooltip says not open) | 1 | 23 |
| 15 | Spring / return to start | 4 | 14, 34, 64, 90 |
| 16 | Trap variant | 1 | 6 |
| 17 | Trap variant | 1 | 18 |
| 18 | Trap variant | 1 | 39 |
| 19 | Trap variant | 1 | 88 |

Important distinctions:
- Record IDs 8–10 are three separate NPC/cell variants but all send callback type 8.
- The map contains no row referencing cell definition 14 (the EXP cell), despite that definition existing in `TBL_MEVENT_TYPE`. It must not be treated as a reachable board event unless another runtime override/source proves otherwise.
- The six hard-coded `haveGo` special positions found in the client (14, 34, 49, 57, 64, 90) correspond exactly to the four spring cells and two transfer cells. This is a client rendering exception, not proof of reward or movement rules.
- The board contains one large chest at the final cell 103. The meaning of reaching/landing on this cell and whether it completes a run still require server-side confirmation.

## Achievement data cross-reference

The eight achievement templates 6401–6408 are all category/type `507`:
- 6401–6404: score ranking achievements (Top 10, 3rd, 2nd, 1st).
- 6405–6408: finish-time achievements (30, 20, 10, 5 minutes).

Their requirement rows:
- 6401–6404 use requirement type `60`.
- 6405–6408 use requirement type `59`.

## Current server integration gap

A review of `internal/application/achievement/service.go` shows explicit event handlers for:
- character level milestones (achievement category 101),
- arena wins (401),
- boss kills / grouped boss achievements (501),
- quest completion (504),
- pet species collection (201).

There is no handler for category `507`, no event hook for a Secret Treasure Hunt round start/end, no score-ranking update, and no elapsed-time completion update. The current service's snapshot loader can display persisted progress generically, but it does not calculate these event-specific requirements. Therefore the eight entries can exist in static game data while never being earned through the current event flow.

The source service's handlers also do not dispatch generic achievement progress solely by inspecting every requirement type; progress is updated by explicit event-specific code. The existence of requirement types 59/60 in the data is not sufficient to make them operational.

## Implementation prerequisites

1. Recover the authoritative server scoring formula and score persistence model.
2. Define the authoritative run lifecycle: start timestamp, valid finish condition, abandonment, disconnect/reconnect, and one-time completion.
3. Recover ranking scope and period, score tie-breaker, and eligibility rules.
4. Implement an idempotent round-finalization event that persists score/time before updating achievements.
5. Verify title/achievement reward claim semantics for IDs 6401–6408; do not assume the `award` field grants an item or title automatically.
6. Test duplicate finalization, concurrent requests, reconnect, abandoned runs, and boundary times around 5/10/20/30 minutes.
7. Keep the event entry gate closed until event schedule and group eligibility are authoritative.

## Evidence boundaries

The board counts and positions are direct counts of the exported `TBL_MEVENT_MAP`. The achievement IDs, categories, descriptions, and requirement types are direct reads of `TBL_ACHIEVEMENT` and `TBL_ACHIEVEMENT_REQUIRE`. The server integration inventory is based on the current `internal/application/achievement/service.go`. None of these sources supplies the missing scoring, ranking, timing, or run-completion rules.

## NPC placeholder records do not contain encounter scripts

The NPC export rows referenced by the event catalogue (IDs 2335–2350) are type `29` placeholder/display records on virtual map `999`. They provide labels and resource codes for the event cells, but their `scriptOff` and `skill` fields are empty. The three special-creature cell records reference NPC IDs 2348–2350, but those rows are not battle definitions. Likewise, the chest, silver, EXP, spring, trap, and transfer NPC rows are presentation placeholders.

Consequently, the NPC rows cannot be used to reconstruct combat opponents, random rewards, currency amounts, or trap timing. Those rules must come from the original server-side event implementation or another authoritative event script/config source.


## Sirius implementation status (server-side)

A direct source inspection after the client audit found these current components:

| Component | Current implementation | Status |
|---|---|---|
| `getSecretTreasureHuntData` | Registered RTMP handler loads persisted state and sends `onGetData(data, canPlay, autoPlay)` | Initial snapshot only |
| State persistence | `internal/application/treasurehunt/Service` reads/writes `FeatureSecretTreasureHunt` in character feature-state storage | Persistence only |
| Initial state | `AtGridNum=1`, zero dice, empty visited cells and overrides, can play=true | Safe placeholder defaults |
| `sthPlayIsInGroup` | Legacy handler returns `{openflag:false, group:false}` | Intentionally closed |
| Movement / roll | No registered implementation found for `SecretTreasureHuntGo` or `SecretTreasureHuntGoXY` | Missing |
| Post-animation sync | No registered implementation found for `afterSTHPlayerStop` | Missing |
| Dice purchase / checkbox | No registered implementation found for `buySecTreaHuntSZ` or `setSTHIfCheck` | Missing |
| Results / ranking | No registered implementation found for `getSTHScoreRank`, `getSTHSpeedRank`, or result callbacks | Missing |
| Help / penalty release | No registered implementation found for friend-help or gold-release RPCs | Missing |
| Automatic play | No registered implementation found for the auto-play RPC family | Missing |
| Achievement integration | No category-507 event hook for ranking or completion time | Missing |

The current `State.Validate` checks board position, dice non-negativity, the 50-purchase display bound, penalty code range, visited cells, and override cell IDs. These are data-shape checks only. They do not implement turn resolution, random events, dice purchase, reward grants, timers, score calculation, or leaderboard persistence.

The legacy backlog registration is deliberately a compatibility layer for older activity RPCs; it does not register the Secret Treasure Hunt gameplay methods. Do not mistake the working initial payload for a working activity.

## Safe next implementation boundary

The next code change should not guess game rules. First obtain authoritative scoring/reward/penalty/schedule data. Then implement the server as a transactional state machine with:
- server-generated dice rolls and movement;
- server-owned position and visited-cell state;
- one-time processing of a landed cell;
- idempotent `afterSTHPlayerStop` handling;
- atomic reward and dice updates;
- explicit penalty expiry and validated release/help flows;
- authoritative finalization and leaderboard snapshots;
- category-507 achievement updates only after verified score/time criteria.

Until then, keep `sthPlayIsInGroup` closed. The existing zero-dice initial state is not permission to create a free-play loop, and enabling entry without movement handlers would expose a nonfunctional panel.


## Reward, leaderboard, and finish-panel evidence from Flash data

A second pass through `TBL_MEVENT_TYPE.json`, `SecretTreasureHuntPanel.as`, `SecretTreasureHuntEnd.as`, and the referenced NPC rows confirms these additional client-visible contracts:

### Chest tooltip contents (not server reward tables)

| Cell definition | Tooltip-described possible contents | What is not known |
|---:|---|---|
| 4 — small chest | Randomly: 100 Kết Tinh Thần Dụ and level-4 materials | Item IDs, selection weights, whether the full list is exhaustive |
| 5 — medium chest | Randomly: 100 Kết Tinh Thần Dụ, level-5 materials, and Tinh Hồn Linh Giáp | Item IDs, selection weights, quantity rules |
| 6 — large chest | A large amount of Kết Tinh Thần Dụ, high-grade gems, and high-grade Tẩy Tủy Đan | Exact quantities, item IDs, probability distribution |

The tooltip is descriptive client text only. It does not define a drop table or guarantee that every listed family is awarded. The result callback passes a single item-template ID for chest callbacks 4, 5, and 6. In manual mode, callback type 6 opens `SecretTreasureHuntEnd`, sets its `itemNum` to that ID, and disables the manual/special/auto movement controls. The end panel displays that one item and offers only “go again” and “exit” actions. This supports the interpretation that type 6 is the terminal reward presentation, but the server's actual finish condition and reward grant still need confirmation.

Other cell tooltip evidence:
- Silver cell (callback type 10): randomly grants an unspecified amount of silver notes.
- EXP cell (callback type 12): randomly grants an unspecified amount of EXP. However, no row in the exported 103-cell board references the EXP definition (record ID 14), so it is not reachable on the static board as exported.
- Minigame cell: tooltip explicitly says the feature is not open.
- Special creature tooltips are narrative descriptions only; no opponent ID, combat script, battle result contract, or reward table is embedded there.

### Leaderboard response shape exposed by the client

The Flash panel assigns the RPC response arrays directly to two DataGrid providers. Its declared fields are:
- Score leaderboard: `rank`, `name`, `score`.
- Speed leaderboard: `rank`, `name`, `time`; the displayed time header is in seconds.

This confirms the presentation fields, but not ranking scope, number of rows, score calculation, time precision, reset period, or tie-break policy. The client has separate RPCs (`getSTHScoreRank` and `getSTHSpeedRank`) and separate callbacks (`onGetSTHScoreRank` and `onGetSTHSpeedRank`).

### NPC rows are presentation-only for this activity

NPC IDs 2335–2350 are all type 29 placeholder/display entries on virtual map 999. For the special-creature NPCs 2348–2350, the exported `scriptOff` and `skill` fields are empty; the same is true for the chest and other event-cell NPC placeholders. Their sprite/resource codes, names, and ambient dialogue do not define encounter logic or rewards.

### Updated evidence boundary

We can now recover the client-visible reward families, the one-item finish-panel payload, and leaderboard column names. We still cannot safely implement: item selection, quantities, odds, score accumulation, speed timer start/stop, leaderboard storage/reset, special-creature battles, or finalization. Those require an authoritative server event script/config or runtime trace. Keep all gameplay RPCs and the event gate unchanged until those sources are obtained.


## Persistence foundation PR — ranking and claims (2026-12-06)

Branch `feat/secret-treasure-hunt-rankings-claims` adds migration
`20261206150000_secret_treasure_hunt_rankings_claims.sql` with four service-role-only
tables:

- `player.secret_treasure_hunt_periods`: explicit period key, start/end timestamps,
  lifecycle status, and finalization timestamp. No schedule is seeded because the
  authoritative event calendar has not been recovered.
- `player.secret_treasure_hunt_runs`: server-owned run identity, character, period,
  lifecycle, score, and elapsed seconds. Constraints reject negative scores and
  invalid completed-run records.
- `player.secret_treasure_hunt_rankings`: separate immutable score/speed snapshots,
  unique by period/ranking position and by period/character/ranking type. Score rows
  store only score; speed rows store only seconds, matching the two Flash grids.
- `player.secret_treasure_hunt_reward_claims`: one claim per character, period, and
  ranking type; reward IDs are constrained to the recovered 5290–5297 package range.
  A unique claim key and pending/granted state provide the persistence boundary for
  a future idempotent inventory grant.

All four tables enable RLS, revoke access from public/anon/authenticated, and grant
only the service role. Sequence grants are scoped to the four identity sequences.

This is schema groundwork only. The migration is committed to the feature branch and
has **not** been applied to production. No periods, runs, rankings, or claims are
seeded. The existing event gate remains closed. No score formula, ranking scope,
tie-break rule, period cadence, eligibility rule, or package-to-rank mapping is
invented here. Before enabling claims, implement a single transactional grant path
that writes the inventory reward and marks the claim granted atomically (or uses a
durable outbox/idempotency protocol if inventory persistence is not in the same DB
transaction).


## Read-only leaderboard RPC proposal (2026-12-06)

Branch `feat/secret-treasure-hunt-ranking-rpc` adds two database read functions:
- `player.get_secret_treasure_hunt_score_rank()` returns finalized score snapshot rows as JSON objects with Flash fields `rank`, `name`, `score`.
- `player.get_secret_treasure_hunt_speed_rank()` returns finalized speed snapshot rows as JSON objects with Flash fields `rank`, `name`, `time` (seconds).

Both functions read only the most recently finalized period, order by the already persisted `rank_position`, return an empty JSON array when no finalized period exists, and are executable only by `service_role`. They do not calculate rankings, choose winners, mutate state, or expose draft/open/closed periods.

This is a DB RPC layer only; the RTMP handler registration and application repository/service integration remain a separate step. The migration must not be applied until its PR passes CI and is merged.


## Flash leaderboard handler integration (2026-12-06)

Branch `feat/secret-treasure-hunt-ranking-handlers` wires the recovered Flash RPC names:
- `getSTHScoreRank` -> `onGetSTHScoreRank(rows)`
- `getSTHSpeedRank` -> `onGetSTHSpeedRank(rows)`

The RTMP handlers delegate to the PostgreSQL stat-feature repository, which calls
the service-role-only finalized-snapshot RPCs added in migration
`20261206152000_secret_treasure_hunt_leaderboard_rpcs`. The callback rows retain
the exact Flash grid keys: score `rank/name/score`, speed `rank/name/time`.
No ranking calculation or writes occur in these request handlers. If no finalized
period exists, the DB returns an empty array. If the repository is not configured
or a query fails, the handler returns an error rather than fabricating a successful
empty result.

Production database status: both read RPCs are deployed. Direct privilege checks
confirm service_role can execute them and authenticated cannot. No event period
has been seeded and the event remains inactive.


## Achievement milestone hooks (2026-12-06)

Production data was queried directly for achievement IDs 6401–6408. All eight are enabled, catalogue type 507, and each has exactly one requirement:
- 6401–6404: requirement type 60; descriptions specify Top 10, 3rd, 2nd, and 1st in score ranking.
- 6405–6408: requirement type 59; descriptions specify completing one run within 30, 20, 10, and 5 minutes.
- The `award` values are 10, 20, 30, and 40 achievement points by tier. Structured reward columns are NULL; these rows do not define item grants.

Branch `feat/secret-treasure-hunt-achievement-hooks` adds two event-facing achievement service methods:
- `OnSecretTreasureHuntScoreRanked(ctx, characterID, rank)` evaluates the type-60 placement descriptions.
- `OnSecretTreasureHuntFinished(ctx, characterID, elapsedSeconds)` evaluates the type-59 minute thresholds.

Both methods update the per-requirement and parent achievement progress, preserve claim state, and use the existing unlock notification flow. Repeated events do not re-announce already completed achievements. Unknown/multi-requirement templates are skipped rather than assigned guessed semantics. Unit tests cover 3rd-place qualification, cumulative time thresholds, duplicate events, and invalid values.

Important: these hooks are not yet connected to a Secret Treasure Hunt finalizer. They must only be called after a trusted server-side period ranking or completed run has been finalized. Since the version-matched server implementation remains unavailable, no timer or ranking calculation is inferred and the event gate stays closed.
