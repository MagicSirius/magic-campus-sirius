# Bí Cảnh — regras históricas oficiais recuperadas (MC.Lezi)

Status: evidence-backed historical rules. This is not proof that the same schedule, rewards, or configuration remained active in the 2020 client build or should be copied unchanged into Sirius.

## Primary source

Official MC.Lezi announcement: [秘境历险](https://mc.lezi.com/info.php?id=109944), published 2015-06-03 16:25:46, describing the event scheduled from 2015-06-04 12:00 through 2015-06-10 (all day).

The source is a dated event announcement, not a complete server implementation or permanent rules specification.

## Rules explicitly stated by the official announcement

| Mechanic | Historical rule | Evidence boundary |
|---|---|---|
| Eligibility | Level 50 or higher | Explicit in 2015 announcement |
| Server lines | All lines | Explicit for that event |
| Entry | NPC “秘境使者” in East Xuan City or the Secret Treasure Hunt icon | Explicit for that event |
| Movement | Roll dice; move the corresponding number of cells | Explicit |
| Score | Gain points equal to the number of steps moved | Explicit |
| Cell resolution | Event on the cell where movement ends is triggered after movement | Explicit |
| Dice consumption | One die per movement | Explicit |
| Lucky/special die | Player may choose the number of steps | Explicit |
| Free dice | Daily free dice existed; after they were used, players could buy dice with Gold | Explicit, but free quantity is not stated |
| Purchase cap | Maximum 50 purchased dice in total across both dice types | Explicit |
| Immobilization | Trap cells or battle losses restrict movement for a period | Explicit; exact duration not stated in announcement |
| Release | Ask a friend to remove the restriction or pay Gold | Explicit |
| Auto-play | Choose a number of automatic treasure-hunt moves; all event rewards and penalties are applied | Explicit |
| Ranking | Weekly accumulated points and shortest single-round time; top 10 rewarded | Explicit |
| Ranking period | Ranking closes Wednesday at 24:00; rewards can be claimed from the event NPC during the following week | Explicit |

## Historical ranking rewards

The 2015 announcement lists:

- 1st: 200 神谕结晶, 35 契约之石, 35 混沌魔晶, 35 无限之尘, 5 神界水晶.
- 2nd: 200 神谕结晶, 30 契约之石, 30 混沌魔晶, 30 无限之尘, 3 神界水晶.
- 3rd: 100 神谕结晶, 25 契约之石, 25 混沌魔晶, 25 无限之尘, 2 神界水晶.
- 4th–10th: 100 神谕结晶, 20 契约之石, 20 混沌魔晶, 20 无限之尘.

These are historical event rewards only. Do not grant them in Sirius until item IDs, localization, event period, ranking rules, and intended version are independently confirmed.

## Cross-check against the recovered Flash client and Sirius

The 2020-era decompiled client evidence is consistent with several broad mechanics from the 2015 announcement:

- Two dice balances are exposed as `ptSZnum` and `xySZnum`.
- The special die RPC accepts a selected `steps` argument.
- The UI computes `lastNum = 50 - all`, consistent with the historical combined purchase cap.
- The client exposes friend-help, Gold release, auto-play, score ranking, and speed ranking RPCs.
- The 103-cell map and 19 event-cell definitions provide the presentation board.

However, these sources do not establish that the 2015 schedule, daily free-dice quantity, Gold prices, immobilization durations, ranking rewards, or all event eligibility conditions remained unchanged in the 2020 build.

Current Sirius still has only persisted initial state and a closed entry gate. Movement, cell resolution, dice purchase, auto-play, release/help, rankings, and category-507 achievement updates remain unimplemented. Keep the event closed until version-matched rules and reward IDs are verified.

## Next recovery tasks

1. Search for official MC.Lezi announcements after 2015 that revise the activity schedule, dice grants/prices, rewards, or eligibility.
2. Inspect every client handler for the dice counters, score/time leaderboard grids, help flow, and final reward panel to capture exact payload schemas.
3. Identify item IDs for ranking rewards from version-matched item exports; translate the names to PT-BR only after ID matching.
4. Determine whether the current event is a weekly recurring activity or a limited-time event in the intended Sirius version.
5. Implement server-authoritative movement, event resolution, scoring, timing, ranking, and achievements only after the missing version-specific rules are verified.

## Scope

Documentation-only. No Go handlers, SQL migrations, player data, event schedule, entry flags, or production services were changed.
