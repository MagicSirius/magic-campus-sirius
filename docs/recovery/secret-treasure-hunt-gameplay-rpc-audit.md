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
