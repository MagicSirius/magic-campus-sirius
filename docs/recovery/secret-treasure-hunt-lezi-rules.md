# Secret Treasure Hunt — MC.Lezi historical rules evidence

## Source found

Official MC.Lezi publication: **秘境历险** (Secret Realm Adventure), published 2015-06-03.

- URL: https://mc.lezi.com/info.php?id=109944
- This is an official historical gameplay announcement, not a server source-code archive.
- The announcement describes an event window of 2015-06-04 12:00 through 2015-06-10; these dates are historical and must not be reused as current Sirius scheduling rules.

## Rules explicitly stated by the official announcement

| Mechanic | Published rule | Confidence / limitation |
|---|---|---|
| Eligibility | Level 50+ | Historical event configuration; re-check against the 2020 client/server version |
| Entry | NPC “Secret Realm Envoy” in Dongxuan City or the event icon | Entry route confirmed historically; NPC ID and current access gate not established |
| Movement | Roll a die and move the matching number of board cells | Confirms the client’s 1–6 roll contract |
| Score | Gain the same number of points as cells moved | Explicitly documented; score should be awarded per accepted movement, not from client-submitted totals |
| Cell event | Resolve the event on the final cell after movement | Explicitly documented; matches the client’s stop-then-callback flow |
| Dice consumption | Each movement consumes one die | Explicitly documented |
| Lucky die | Allows the player to choose the number of steps | Explicitly documented; exact allowed values are not restated in this announcement |
| Free dice / purchase | After free dice are exhausted, more can be purchased with gold | Purchase price and free-dice quantity are not supplied |
| Purchase cap | Maximum 50 purchased dice, combined across both dice types | Explicitly documented for this 2015 event |
| Immobilization | Trap cells or losing a battle restrict movement for a period | Explicitly documented; duration and exact trigger variants are not supplied |
| Release | Ask a friend to remove the restriction or pay gold to remove it | Explicitly documented; costs and acceptance workflow are not supplied |
| Auto-play | Player enters a requested number of auto treasure-hunt moves; the system advances and grants all triggered rewards and penalties | Explicitly documented; cancellation, timing, and atomicity details are not supplied |
| Weekly rankings | Top 10 for weekly cumulative score and top 10 for shortest single-round completion time receive ranking rewards | Explicitly documented |
| Ranking cutoff | Wednesday at 24:00; rewards can be claimed from the event NPC for the following week | Historical schedule only; timezone and current cadence must be verified |

## Ranking rewards in the 2015 announcement

The announcement lists four reward tiers:

- Rank 1: 200 神谕结晶, 35 契约之石, 35 混沌魔晶, 35 无限之尘, 5 神界水晶.
- Rank 2: 200 神谕结晶, 30 契约之石, 30 混沌魔晶, 30 无限之尘, 3 神界水晶.
- Rank 3: 100 神谕结晶, 25 契约之石, 25 混沌魔晶, 25 无限之尘, 2 神界水晶.
- Ranks 4–10: 100 神谕结晶, 20 契约之石, 20 混沌魔晶, 20 无限之尘. No 神界水晶 quantity is listed for this tier.

These are historical reward names and quantities. Do not map them to Sirius item IDs or grant them until each item is matched to the relevant game-data version.

## Cross-check against the current Sirius Flash client

The published movement and stop-cell rules match the client wire contract already recorded in `secret-treasure-hunt-wire-contract.md`:

- `SecretTreasureHuntGo` and `SecretTreasureHuntGoXY` return a roll value `num` from 1 to 6.
- The client animates movement locally and then calls `afterSTHPlayerStop`.
- The client sends the selected lucky-die step count to `SecretTreasureHuntGoXY(steps)`.
- The client has distinct score and speed ranking RPCs.
- The client has friend-help and gold-release RPCs, plus an auto-play RPC family.

The historical rules now give us evidence for the semantics of those calls, but not their exact payloads, persistence schema, timer values, prices, random tables, or ranking SQL.

## Search outcome: source implementation

No publicly indexed Lezi server source repository or server-side implementation was located in the searches performed. Exact client RPC names were not found in the public `luthebao/mcgame` repository search or in the other indexed `mcgame` mirrors searched. This is not proof that no private or unindexed source exists.

The user-provided `client202011.zip` was located in the Library and inspected at the archive level. It contains only `setup.exe` and `xmhsetup.msi`; the official Lezi micro-client notice identifies this exact package as the Windows client installer. It is not a server source package, so it cannot supply the missing gameplay handlers.

## Safe implementation boundary

The historical announcement is sufficient to document these gameplay semantics and to design test cases. It is **not** sufficient to implement all server behavior. Still missing authoritative evidence includes:

1. Exact schedule, eligible lines, level gate, group rules, and timezone for the version represented by `client202011`.
2. Free-dice daily quota, both dice prices, and whether the 50-die purchase cap resets daily or per event.
3. Exact board event weights, chest drop IDs/quantities/probabilities, silver/EXP amounts, and battle opponents/rewards.
4. Trap/defeat immobilization durations and all release costs.
5. Score persistence, timer start/stop boundaries, ranking tie-breaks, weekly rollover, and reward claim idempotency.
6. Auto-play transaction semantics, stop/cancel behavior, and disconnect recovery.

Until a matching server dump, runtime trace, or version-matched authoritative configuration is found, keep the event gate closed and do not enable movement or purchases in production.
