# Bí Cảnh — operational details confirmed in the Flash client

Status: documentation-only source audit. This file separates client UI behavior from server-authoritative game rules. No gameplay handlers or production settings were changed.

## New findings from decompiled client code

Source files:
- `docs/client/view/view/compDragable/SecretTreasureHuntPanel.as`
- `docs/client/view/view/compDragable/SecretTreasureHuntAutoPlay.as`
- `docs/client/view/view/compDragable/SecretTreasureHuntAlertPanel.as`
- `docs/client/view/view/compDragable/SecretTreasureHuntAlertOne.as`

### Dice purchase UI and counters

- The panel receives normal-die count as `pt`, lucky/special-die count as `xy`, and total purchased dice as `all` in `onSetSecTreaHuntSZnum`.
- Initial state uses `ptSZnum`, `xySZnum`, and `allSZBuyNum`.
- The client displays remaining purchase allowance as `50 - all`.
- Purchase RPC: `buySecTreaHuntSZ(typeNum, quantity)`, where `typeNum=1` is normal and `typeNum=2` is special/lucky. The one-die prompt sends quantity 1; the quantity dialog sends the entered integer.
- Checkbox preference is persisted via `setSTHIfCheck(typeNum, 0|1)`; if enabled, the UI automatically requests one more die when the selected balance reaches zero.
- The UI blocks movement while immobilized and blocks die purchase during auto-play.

Evidence boundary: these are client argument contracts and presentation rules. They do not provide the gold prices, free-dice quota, server-side purchase validation, or authoritative reset scope. The 50 limit must be enforced server-side from persisted purchase state, not trusted from the client counter.

### Immobilization and friend rescue UI

- `onSetSecTreaHuntCanPlay(false, 1)` displays a battle-loss treatment message with a 2-minute duration.
- Other immobilization types display a 5-minute trap message; types 14–17 select distinct trap icons and text.
- The client shows the Gold-release button while immobilized.
- Friend-help calls `STHForHelp(helperCid, requesterCid)`.
- The local client throttles repeat help requests to the same friend for 60 seconds using an in-memory dictionary. This is a UI cooldown only; the server must independently validate rate limits, friend relationship, helper online status, current penalty, and one-time release.
- After the help request is accepted, the helper client calls `friendSecTreaHuntJiechu()`.
- The UI text does not prove that the server penalty expires at exactly 2 or 5 minutes, nor does it reveal the gold-release price.

### Auto-play lifecycle

- The numeric stepper allows 1–10,000 requested moves in the UI.
- Before starting, the client checks that the player is in a normal (not immobilized) state, the quantity is a positive integer, and the requested amount does not exceed the displayed normal-die count (`ptSZNum`).
- Start RPC: `autoPlaySecretTreasureHunt(count)`.
- Stop RPC: `stopAutoPlaySecretTreasureHunt()`.
- The UI starts a local 120-second countdown; when it reaches zero it calls `autoSecretTeasureHuntComplete()`.
- The “finish now” action first requests a price through `getSecretTreasureHuntLiJiGold()`, then asks the player to confirm spending the returned Gold amount, and only then calls `AutoPlaySecretTreasureHuntLiJi()`.
- The UI keeps a rolling log of at most 25 narrative messages.
- When an immobilization update occurs during auto-play, the UI sets a local 7-minute countdown display for trap types 14–17. This differs from the ordinary 5-minute trap message and requires server/version investigation; do not hardcode either timer from UI alone.

Evidence boundary: the 120-second countdown and 7-minute display are client-side timers. They do not prove when the server starts or ends auto-play, whether it can be resumed after disconnect, or how server-side auto-resolution and penalties are committed.

### Ranking response shape

The score leaderboard callback assigns an array directly to a DataGrid with fields:
- `rank`
- `name`
- `score`

The speed leaderboard callback assigns an array with fields:
- `rank`
- `name`
- `time`

The displayed time column is labeled in seconds. The client does not reveal whether time is integer seconds, how ties are resolved, how many rows are returned, or whether the rankings are global/server/group scoped.

## Implementation decisions

1. Treat the UI contracts above as payload and presentation requirements only.
2. Enforce purchase count, die inventory, auto-play state, cooldowns, penalties, and movement entirely on the server.
3. Persist auto-play jobs and their deadlines server-side; never rely on the Flash countdown as the completion trigger.
4. Use idempotency keys/state transitions for start, stop, timed completion, and instant completion so duplicate RPCs cannot grant repeated rewards or consume multiple times.
5. Do not implement the 2-minute, 5-minute, or 7-minute timers, nor any Gold price, until matched to authoritative server/version evidence.
6. Keep both ranking RPCs and the event gate closed until ranking period, scope, tie-breaks, score accumulation, and reset semantics are verified.

## Confirmed versus unresolved summary

| Area | Confirmed | Still unknown |
|---|---|---|
| Dice purchase | RPC arguments, type IDs, quantity argument, checkbox callback, UI cap display | Prices, daily free quota, reset period, server validation |
| Immobilization | Callback types, UI messages, distinct trap icons, help/release RPC names | Authoritative durations, costs, server-side eligibility and cooldown |
| Auto-play | RPC names, UI range, normal-die precheck, local 120s timer, instant-finish confirmation flow | Server timer, job persistence, disconnect behavior, Gold price, atomic resolution |
| Rankings | Separate score/speed endpoints and response fields | Scope, time precision, tie-breaks, weekly reset/claim |
| Achievements | IDs 6401–6408 and requirement types 59/60 exist in game data | Exact event lifecycle and rank finalization trigger |

No gameplay code, database migration, event schedule, reward table, player record, or production service was changed.
