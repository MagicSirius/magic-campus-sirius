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


## Panel entry gate still unresolved

Before the panel calls `getSecretTreasureHuntData`, `showPanel()` calls `sthPlayIsInGroup`. The Flash callback `ifShowPanel` expects an object with both `openflag` and `group`:
- `openflag=false` displays “event not open” and prevents opening.
- The client also rejects entry when the current line ID is nonzero.
- `group=false` displays “group state cannot enter” and prevents opening.

The Go registration now returns the required object shape `{openflag: false, group: false}` (PR #441), so the Flash callback receives the fields it expects. Both flags intentionally remain false: the original event schedule and group eligibility rules have not yet been verified. Do not replace them with unconditional `true` values, which could bypass intended event or group restrictions. The gate therefore remains closed and blocks the new initial-state RPC from the normal panel flow until authoritative rules are recovered.

The separate `canEnterTreasureHunt` RPC is called from the generic `TREASURE_HUNT` activity entry and is not the same callback as `sthPlayIsInGroup` used by the Secret Treasure Hunt panel.


## Movement and result lifecycle — client-confirmed sequence

The manual movement flow is a two-phase client/server exchange:

1. The player selects the normal die or the special die. The client checks local presentation state (`canPlay`, `moving`, die count, flight and auto-sweep flags) before sending the RPC.
2. `SecretTreasureHuntGo` or `SecretTreasureHuntGoXY(steps)` asks the server to authorize and resolve a roll. The response `num` is expected to be 1–6.
3. The client decrements its displayed die count, advances its displayed cell index, and animates the token locally.
4. When the animation emits `move_end`, the panel calls `afterSTHPlayerStop` without arguments. This is a server synchronization boundary: the server must not trust the locally advanced position or die count as authoritative.
5. The server subsequently updates the UI through `onSetSecTreaHuntPlayStop(eventType, value)`, `onSetSecTreaHuntCanPlay(flag, type)`, and/or a refreshed `getSecretTreasureHuntData` snapshot.

The manual movement button is disabled while `moving=true`, and also when the client has `canPlay=false`. These are usability checks, not security controls; the server must validate state, turn, dice inventory, position, and immobilization independently.

## Callback event codes — exact client behavior

The decompiled `onSetSecTreaHuntPlayStop` switch confirms:

| Callback code | Value interpreted by client | UI behavior |
|---:|---|---|
| 3 | ignored | Auto-play narrative only |
| 4 | item template ID | Small chest item notification |
| 5 | item template ID | Medium chest item notification |
| 6 | item template ID | Large chest completion/reward panel; manual controls disabled |
| 7 | 0 or 1 | Battle result; 0 applies the 2-minute injury state, 1 reports victory |
| 9 | board cell index | Updates displayed position (transfer) |
| 10 | numeric amount | Silver-note notification |
| 11 | ignored | No result text in this switch; catalogue labels this minigame as unavailable |
| 12 | numeric amount | EXP notification |
| 13 | board cell index | Updates displayed position (spring/return) |

The switch has no manual-mode UI branch for callback code 8. The catalogue's three special-creature definitions (IDs 8–10) use callback type 8; this discrepancy means their actual outcome may be delivered through a separate combat/battle flow, or may indicate missing/legacy client handling. Do not fabricate an `onSetSecTreaHuntPlayStop(8,...)` implementation based only on the cell label.

The immobilization callback has two UI classes:
- `type=1`: battle loss; client displays a 2-minute treatment state.
- `type=14..17`: trap immobilization; client displays distinct trap icons and a 5-minute state. The player may request help or pay gold to clear it.

The client uses `onSetSecTreaHuntCanPlay(true,...)` to clear immobilization UI. This callback alone does not prove the exact server-side timer, payment, or friend-help validation.

## Dice, limits, and automatic-play client observations

- `onSetSecTreaHuntSZnum` supplies normal dice (`pt`), special dice (`xy`), total purchased dice (`all`), and a per-die purchase-check object (`check`).
- The client computes `lastNum = 50 - all`, which is evidence of a displayed cap of 50 purchases/units in this client context, not proof of the server's purchase policy or reset period.
- When a die count is zero, the client either prompts for purchase or sends `buySecTreaHuntSZ(type, 1)`; the client does not contain authoritative prices.
- Auto-play is a separate server-controlled flow: `autoPlaySecretTreasureHunt(count)`, `stopAutoPlaySecretTreasureHunt()`, `onSetSecTreaHuntAutoPlay(bool)`, `onSecTreaHuntAutoPlay(steps)`, and `autoSecretTeasureHuntComplete()`.
- The client starts a 2-minute display timer after normal auto-play progress and a 7-minute display timer after selected immobilizing traps. These are UI countdown values, not proof of server timer enforcement.
- The auto-play UI receives result narration for chest, battle, trap, silver-note, EXP, and transfer events. The server must remain authoritative for all item and currency grants.

## Source availability and implementation boundary

A repository-wide search in Sirius and the public `luthebao/mcgame` repository found the client RPC names only in the decompiled client and recovery documentation; no matching server handlers or original event scripts were found. The previously inspected `client202011.zip` is a Lezi installer package (CEF/Flash client wrapper), not a server source archive. Therefore it cannot supply authoritative random reward tables, score formulas, event schedules, battle configuration, or server-side completion rules.

Implementation must remain blocked on those specific rule sources. The next valid recovery targets are an original server backup/source archive, database tables beyond the current exported client catalogues, or trustworthy runtime traces from the original service. The existing Sirius RPC stubs and closed entry gate should remain unchanged until those rules are verified.
