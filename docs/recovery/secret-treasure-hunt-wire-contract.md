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

## Related RPC names found in the client

Core: `getSecretTreasureHuntData`, `SecretTreasureHuntGo`, `SecretTreasureHuntGoXY`, `afterSTHPlayerStop`, `buySecTreaHuntSZ`, `setSTHIfCheck`.

Support: `sthPlayIsInGroup`, `getSTHScoreRank`, `getSTHSpeedRank`, `getFriendOnlList`, `STHForHelp`, `STHCancelTrip`, `friendSecTreaHuntJiechu`, `getTreaHuntJiechuGold`, `SecTreaHuntGoldJiechu`.

Auto-play: `autoPlaySecretTreasureHunt`, `stopAutoPlaySecretTreasureHunt`, `getSecretTreasureHuntLiJiGold`, `AutoPlaySecretTreasureHuntLiJi`, `autoSecretTeasureHuntComplete`.

No prices, reward quantities, dice grants, or eligibility limits are inferred in this document.
