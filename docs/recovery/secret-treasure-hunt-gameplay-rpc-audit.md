# Secret Treasure Hunt — gameplay RPC audit

Status: source-contract audit only. No gameplay rules have been enabled and no production data has been changed.

## Verified from the original Flash client

The panel calls these methods and supplies the following arguments:

| RPC | Client arguments | Client-side purpose |
|---|---|---|
| `sthPlayIsInGroup` | none | Entry gate; response must contain `openflag` and `group` |
| `getSecretTreasureHuntData` | none | Initial panel state; callback `onGetData(data, canPlayState, autoPlayState)` |
| `SecretTreasureHuntGo` | none | Roll normal die; response object must contain `num` from 1 to 6 |
| `SecretTreasureHuntGoXY` | `steps` (1–6) | Roll/select movement; response object must contain `num` from 1 to 6 |
| `afterSTHPlayerStop` | none | Called after the local movement animation finishes |
| `buySecTreaHuntSZ` | `typeNum` (1 normal, 2 XY), `1` | Buy one die of selected type |
| `setSTHIfCheck` | `typeNum`, `0/1` | Persist auto-buy checkbox preference |
| `autoPlaySecretTreasureHunt` | requested roll count | Start auto-play |
| `stopAutoPlaySecretTreasureHunt` | none | Stop auto-play |
| `autoSecretTeasureHuntComplete` | none | Complete timed auto-play |
| `getSecretTreasureHuntLiJiGold` | none | Ask for instant-completion price |
| `AutoPlaySecretTreasureHuntLiJi` | none | Confirm instant completion |
| `getSTHScoreRank`, `getSTHSpeedRank` | none | Load score and speed leaderboards |
| `getFriendOnlList` | none | Load online friend list |
| `STHForHelp` | helper character ID, requesting character ID | Ask a friend to remove immobilization |
| `STHCancelTrip` | requester character ID, accepted boolean, helper character ID | Accept or reject help request |
| `friendSecTreaHuntJiechu` | none | Helper confirms removal of buff |
| `getTreaHuntJiechuGold` | none | Ask gold price to remove own buff |
| `SecTreaHuntGoldJiechu` | none | Confirm gold removal of buff |

## Client callbacks and state transitions

- `onGetData(data, canPlayState, autoPlayState)` consumes board position, both dice balances, purchase count, checkbox preferences, cell overrides, visited cells, play state, and immobilization state.
- `onSetSecTreaHuntPlayStop(eventType, value)` handles event result codes 3–13. Item IDs are expected for chest events 4–6; other codes are interpreted as status values or destination cells depending on the event.
- `onSetSecTreaHuntCanPlay(flag, type)` controls the immobilization UI. The client text describes battle loss as 2 minutes and immobilizing traps as 5 minutes.
- `onSetSecTreaHuntSZnum({pt, xy, all, check})`, `onSetSecTreaHuntIfCheck(check)`, `onSetSecTreaHuntAutoPlay(value)`, and `onSecTreaHuntAutoPlay(steps)` update the panel.
- The client decrements its displayed die count and advances its displayed position locally. The server must validate and persist the authoritative roll, consumption, and position before returning the movement result; it must not trust the later `afterSTHPlayerStop` notification as proof of a valid move.

## Verified event catalogue

The exported `TBL_MEVENT_TYPE` has 19 records and callback types 1–17. IDs 8, 9, and 10 are three NPC variants sharing callback type 8.

| Callback type | Exported meaning | What is actually supported |
|---:|---|---|
| 3 | Path/status marker | Client only displays auto-play text |
| 4–6 | Small/medium/large chest | Client expects an item template ID; tooltip lists possible reward families, not authoritative odds |
| 7 | Battle cell | Client distinguishes win/loss using value 1/0; loss immobilization UI |
| 8 | Special creature variants | Tooltip only; exact encounter/battle rules unverified |
| 9 | Spatial transfer | Client expects destination cell number |
| 10 | Silver-note cell | Client displays numeric amount |
| 11 | Minigame | Original tooltip explicitly says the feature is not open |
| 12 | EXP cell | Client displays numeric amount |
| 13 | Spring/return to start | Client expects destination cell number |
| 14–17 | Immobilizing traps | Client displays trap-specific immobilization UI |

The board export has 103 sequential cells. The event table and board export are client data; they do not establish server-side reward weights, prices, eligibility, battle scripts, random-number rules, or daily limits.

## Implementation inventory in Sirius at this audit

- Implemented: initial state persistence and Flash callback payload (`getSecretTreasureHuntData`).
- Compatibility only: `sthPlayIsInGroup` returns the required object shape but deliberately keeps both flags false until event schedule and group eligibility are verified.
- Not registered as gameplay handlers: movement, post-movement event resolution, die purchase, checkbox persistence, auto-play, instant completion, friend rescue, buff removal, and rankings.
- The separate `canEnterTreasureHunt` generic activity gate is not equivalent to the panel's `sthPlayIsInGroup` gate.

## Safe next recovery steps

1. Recover the original server implementation or an authoritative Lezi server-side data/script source for dice pricing, movement, event weights, rewards, battle outcomes, buff duration, and eligibility.
2. Implement movement only after validating the complete board traversal and authoritative state transition, including boundary/finish behavior and duplicate-request protection.
3. Implement each event family against verified scripts and reward tables; keep minigame type 11 disabled if no server implementation exists.
4. Add tests for each event type, persistence, reconnect, concurrent requests, invalid dice, invalid destinations, and reward idempotency.
5. Keep the event entry gate closed until schedule and group rules are recovered.

## Explicit non-goals

Do not invent reward quantities, drop probabilities, dice prices, daily limits, battle mechanics, event schedule, or group requirements. Do not activate this event or deploy gameplay code based only on the client UI.

## Cross-reference found in achievement data

The exported achievement catalogue also contains eight entries (IDs 6401–6408) named for **Mạo Hiểm Bí Cảnh**:

- IDs 6401–6404 describe Top 10, third place, second place, and first place by event reward points.
- IDs 6405–6408 describe completing one event round within 30, 20, 10, and 5 minutes.
- Their requirement records use achievement types 60 (ranking) and 59 (timed completion).

This is useful evidence that the original activity tracked a score-based ranking and elapsed completion time. It does not reveal the scoring formula, ranking period/tie-break rules, when a round starts/ends, how the achievement hooks are fired, or whether the current server's generic achievement engine recognizes these event-specific types. Those pieces remain unverified and must be recovered before wiring rankings or completion awards.


## Achievement catalogue cross-check — verified fields and server gap

The database seed and PT-BR translation migration confirm eight enabled category-507 achievements (kind 5):

| Achievement ID | PT-BR name | PT-BR condition | Requirement row | Requirement type |
|---:|---|---|---:|---:|
| 6401 | Novato Audaz | Top 10 em pontos de recompensa | 726 | 60 |
| 6402 | Guerreiro Destemido | 3º lugar em pontos de recompensa | 727 | 60 |
| 6403 | Elite Audaz | 2º lugar em pontos de recompensa | 728 | 60 |
| 6404 | Rei da Aventura | 1º lugar em pontos de recompensa | 729 | 60 |
| 6405 | Aventura Veloz | Completar 1 partida em até 30 minutos | 730 | 59 |
| 6406 | Aventura Expressa | Completar 1 partida em até 20 minutos | 731 | 59 |
| 6407 | Extremamente Perigoso | Completar 1 partida em até 10 minutos | 732 | 59 |
| 6408 | Vento a Favor | Completar 1 partida em até 5 minutos | 733 | 59 |

Verified source fields:
- All eight achievement rows use category/type 507, kind 5, and are enabled.
- The four ranking achievements use requirement type 60; the four time achievements use requirement type 59.
- Their requirement rows currently have num=0 and show_type=1; numeric completion thresholds are not encoded in those requirement rows.
- Achievement definition rows carry award values 10, 20, 30, and 40 by tier. These are catalogue achievement-award fields, not the activity's leaderboard score thresholds.
- The PT-BR migration changes only text fields, preserving IDs and rule fields.

## Compatibility check against Sirius achievement engine

The generic achievement service currently subscribes to the event bus and implements specific handlers for level-up, arena battle wins, and monster kills. The event bus exposes listeners for those events plus item, quest, gear, login, and pet-contract events. There is no Secret Treasure Hunt completion/ranking event or listener interface, and the achievement service has no handler for category 507 or requirement types 59/60.

Consequently, the eight achievement records are present in game data and translated, but the current server has no verified mechanism to complete them. Type 59 needs an authoritative round start/end timestamp and completion definition; type 60 needs the official event score, ranking window, rank tie-break, and Top-10 eligibility rule. Do not update achievement progress with guessed values.

## Newly confirmed recovery priority

Before gameplay implementation, recover: (1) the definition of one completed round and timer start/stop; (2) how event reward points are accumulated and when ranking is finalized; (3) whether rank achievements are granted immediately, at event reset, or by a separate reward claim; and (4) whether rankings are global, per server, or per group, including tie-break rules.

Until those rules are recovered, keep achievement progress for IDs 6401–6408 untouched and keep the entry gate closed.


## Auto-buy checkbox persistence implementation (2026-12-06)

The Flash RPC `setSTHIfCheck(typeNum, value)` is now registered and persisted:
- `typeNum=1` updates the normal-die preference `check.pt`.
- `typeNum=2` updates the special-die preference `check.xy`.
- The value accepts only boolean or numeric/string 0/1 representations.
- The handler requires an authenticated character, updates the existing feature state without replacing board position, dice balances, visited cells, or overrides, and responds through `onSetSecTreaHuntIfCheck({pt,xy})`.
- Per-character in-process locking protects the load/modify/upsert sequence; this preference operation does not authorize or perform dice purchases.

Dice purchase and movement remain blocked. The client UI's 50-count display is not sufficient evidence of server pricing, inventory item IDs, reset cadence, or purchase entitlement. Movement must not consume dice until authoritative acquisition paths and cross-process atomic state transitions are recovered.


## Daily dice economy rules supplied by server owner (2026-12-06)

Confirmed configuration:
- 25 free normal dice per Brazil-local day.
- 2 free special dice per Brazil-local day.
- Extra normal die: 20 unbound Gold.
- Extra special die: 50 unbound Gold.
- Shared cap: 50 purchased dice per Brazil-local day, across both types.
- Daily reset: 00:00 in `America/Sao_Paulo`.

Implemented in this change:
- Daily quota constants and persisted local reset date (`sthDailyResetDate`).
- Initial panel load grants the daily free balances and clears the shared purchase counter once the local date changes.
- Reopening the panel on the same local date preserves remaining dice and purchase count.
- Unit coverage for first grant, same-day idempotence, and midnight rollover.

Not yet implemented:
- `buySecTreaHuntSZ(typeNum, quantity)` is still not registered.
- No Gold deduction or purchase has been enabled. The next change must use a database-atomic wallet + feature-state transaction, validate positive quantity, price, shared 50-purchase cap, and available unbound Gold, and return the exact Flash callbacks.
- No movement or dice consumption is enabled by this change.


## Atomic dice purchase + Diamond EXP integration (2026-12-06)

The Flash RPC `buySecTreaHuntSZ(typeNum, quantity)` is registered:
- `typeNum=1`: normal die, 20 unbound Gold each.
- `typeNum=2`: special die, 50 unbound Gold each.
- Shared purchased-dice limit remains 50 per `America/Sao_Paulo` day.
- Quantity must be a positive integer; insufficient unbound Gold or a reached daily cap rejects the purchase.

The PostgreSQL purchase now runs under `RunInCharacterTransaction` and performs wallet debit, feature-state update and the existing `PremiumService.ChangePMExp` call using the same transaction context. Thus a failure in any of the three operations rolls back all three. The PM experience grant equals the actual unbound Gold cost, with no daily spend-to-EXP cap; the daily VIP login reward remains a separate entitlement (VIP 1=500, VIP 2=1000, VIP 3+=2000).

To make the shared transaction real across repositories, account reads/updates and character currency/class-progress hydration now use transaction-aware query helpers. After commit the handler sends the verified Flash callbacks `onSetSecTreaHuntSZnum`, `addOrMinusPmExp` and, when applicable, `updateScenePmLevel`.

The purchase RPC must still be validated by CI and in a staging game session before production use. No live player balances were changed while preparing this change.
