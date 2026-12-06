# Secret Treasure Hunt — verified Flash wire contract

This note records only facts confirmed in the original Flash client source. It is not a substitute for authoritative server-side game rules.

## Board data consumed by the client

- `TBL_MEVENT_MAP` contains 103 ordered board positions. Each `pos` is `x,y,dir`; the client indexes positions 1 through 103.
- `TBL_MEVENT_TYPE` contains 19 cell definitions. `meventId` selects the default cell type; `nullGridMapData[cell]` overrides it.
- `haveGo` is iterated by the client to hide NPC markers on already visited cells, except for six hard-coded special positions (14, 34, 49, 57, 64, 90).

## Initial panel callback

`getSecretTreasureHuntData` is called without arguments. The client expects `onGetData(data, canPlayState, autoPlayState)` with all three arguments non-null.

The first object is read for:
- `nullGridMapData`
- `atGridNum`
- `ptSZnum`
- `xySZnum`
- `allSZBuyNum`
- `check`
- `haveGo`

The second object is read for `flag` and `type`. The third object is read for `play`.

The client also has dedicated update callbacks:
- `onSetSecTreaHuntSZnum({pt, xy, all, check})`
- `onSetSecTreaHuntCanPlay(flag, type)`
- `onSetSecTreaHuntIfCheck(check)`
- `onSetSecTreaHuntPlayStop(eventType, value)`
- `onSetSecTreaHuntAutoPlay(value)`
- `onSecTreaHuntAutoPlay(steps)`

## Movement contract

- `SecretTreasureHuntGo` returns an object with `num`, expected by the client to be 1–6.
- `SecretTreasureHuntGoXY(steps)` takes the selected step count; its response also contains `num`, expected to be 1–6.
- The client animates the token locally, then calls `afterSTHPlayerStop` with no arguments.
- The client-side animation decrements the local dice count and advances the displayed position; authoritative state and consumption must therefore be committed server-side before the movement response, not inferred from a later client value.

## Confirmed cell-result presentation

The client handles these event type codes in `onSetSecTreaHuntPlayStop(type, value)`:

| Code | Confirmed client presentation |
|---:|---|
| 3 | Auto-play status text |
| 4 | Item name notification |
| 5 | Item name notification |
| 6 | Opens the end/reward panel with an item template ID; disables movement buttons in manual mode |
| 7 | Status message; value 0 additionally applies the battle-loss immobilization UI |
| 9 | Sets the displayed position to the supplied value |
| 10 | Numeric status message |
| 11 | No client-side presentation in this switch |
| 12 | Numeric status message |
| 13 | Sets the displayed position to the supplied value |

These are UI contracts only. They do not prove the reward amounts, battle outcomes, item selection, or server-side semantics. Other cell effects remain to be recovered from authoritative data or the original server implementation.

## Full 19-record cell catalogue

The game-data export distinguishes record ID from the numeric `type` sent to the result callback. IDs 8, 9 and 10 are three NPC variants that share type 8.

| Record ID | Vietnamese name | Callback type | Grounded category from table tooltip |
|---:|---|---:|---|
| 1 | Điểm đầu | 1 | Start marker |
| 2 | Điểm cuối | 2 | End marker |
| 3 | Điểm giữa | 3 | Path marker |
| 4 | Bảo rương nhỏ | 4 | Small chest; tooltip mentions a random item |
| 5 | Bảo rương trung | 5 | Medium chest; tooltip mentions random items |
| 6 | Bảo rương lớn | 6 | Large chest; tooltip mentions random items |
| 7 | Ô đấu | 7 | Battle cell |
| 8 | Ô Đại Thánh | 8 | Special creature cell |
| 9 | Ô Đại Thánh | 8 | Special creature cell variant |
| 10 | Ô Đại Thánh | 8 | Special creature cell variant |
| 11 | Chuyển trận | 9 | Spatial transfer |
| 12 | Ô bạc | 10 | Silver-note reward |
| 13 | Minigame | 11 | Tooltip explicitly says feature is not open |
| 14 | Ô Exp | 12 | Experience reward |
| 15 | Ô lò xo | 13 | Return to start |
| 16 | Bẫy 1 - Kẹp | 14 | Immobilizing trap |
| 17 | Bẫy 1 - Bẫy | 15 | Immobilizing trap |
| 18 | Bẫy 3 - Trói Cương Thi | 16 | Immobilizing trap |
| 19 | Bẫy 4 - Bắt Alien | 17 | Immobilizing trap |

The categories above are translations/paraphrases of the exported Vietnamese tooltips, not a claim about exact reward values or durations. The original export is `docs/database/game_data/TBL_MEVENT_TYPE.json`.

## Related RPC names found in the client

Core: `getSecretTreasureHuntData`, `SecretTreasureHuntGo`, `SecretTreasureHuntGoXY`, `afterSTHPlayerStop`, `buySecTreaHuntSZ`, `setSTHIfCheck`.

Support: `sthPlayIsInGroup`, `getSTHScoreRank`, `getSTHSpeedRank`, `getFriendOnlList`, `STHForHelp`, `STHCancelTrip`, `friendSecTreaHuntJiechu`, `getTreaHuntJiechuGold`, `SecTreaHuntGoldJiechu`.

Auto-play: `autoPlaySecretTreasureHunt`, `stopAutoPlaySecretTreasureHunt`, `getSecretTreasureHuntLiJiGold`, `AutoPlaySecretTreasureHuntLiJi`, `autoSecretTeasureHuntComplete`.

No prices, reward quantities, dice grants, or eligibility limits are inferred in this document.


## Panel-entry and purchase gates recovered from ActionScript

- Opening the activity icon calls `canEnterTreasureHunt` without a responder.
- The panel itself calls `sthPlayIsInGroup` with a responder. Its callback expects an object containing `openflag` and `group`. If `openflag` is false, the client displays “event not open”; if `group` is false, it displays “group status cannot enter”.
- Even when those flags pass, the client refuses entry when the current line ID is not `0`. Only after all checks does it initialize the board and make the panel visible.
- The current Sirius backlog handler for `sthPlayIsInGroup` returns boolean `false`, not the required object. This is a confirmed protocol mismatch and independently prevents the panel from opening.
- Normal dice purchase uses `buySecTreaHuntSZ(1, count)`; special-dice purchase uses `buySecTreaHuntSZ(2, count)`. The client-side alert caps the selectable quantity using `50 - allSZBuyNum`.
- When the player has no normal dice, the client first checks `check.pt`. If false, it prompts and then calls `setSTHIfCheck(1, 1)` or `setSTHIfCheck(1, 0)`; if true, it requests one normal die with `buySecTreaHuntSZ(1, 1)`.
- The same preference mechanism is used by the special-dice prompt with type `2`.
- Auto-play sends `autoPlaySecretTreasureHunt(count)`; stop sends `stopAutoPlaySecretTreasureHunt()`; completion sends `autoSecretTeasureHuntComplete()` (the client RPC spelling contains this typo).

These findings define payload shape and client gates only. They do not establish the event calendar, line assignment policy, group eligibility rules, currency cost, or dice grants. The `sthPlayIsInGroup` mismatch should be fixed only after those server-side rules are confirmed.
