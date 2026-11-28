# Web Client Compatibility Audit — Milestone 0

**Date:** 2026-11-28  
**Status:** Partial audit; transport implementation is blocked pending the open questions below.  
**Reference policy:** `docs/client/` was read only. No ActionScript, SWF, or original asset files were changed.

## Executive findings

1. The original client uses two logical `RemoteObj` instances: `Core.global` and `Core.remote`. The reference code explicitly assigns separate callback clients (`CallBackGlobal` and `CallBack`) and invokes gameplay RPCs through `remote`.
2. The server distinguishes global/login app names (`tcn`, `master/test`) from scene/line app names (`line*`, `scene*`). Authentication callbacks differ by connection type: global gets `updateAccount`; scene gets `onLogin`.
3. The scene connection has its own connection setup path. It authenticates using credentials plus line and character identifiers. A change-line connection (`connectType == "C"`) preselects the character and dispatches `chooseCharactor`; a normal scene connection triggers `onIcl` after a short delay.
4. Login/character flow is not a single request/response chain. Important results arrive through server-pushed callbacks, while the RTMP client also uses Responder transaction IDs for selected RPC calls.
5. The existing `Transport` abstraction is useful but not sufficient on its own. RTMP inbound RPC parsing and dispatch live in `Connection.OnUnknownCommandMessage`, which accepts RTMP command messages. A WebSocket adapter must call a shared, transport-neutral RPC entry point or introduce a narrow inbound-message adapter. Simply implementing outbound `Transport` would not make WebSocket requests reach handlers.
6. The current server performs RTMP-specific connect lifecycle work in `Connection.OnConnect` and related methods. The browser gateway must model the required logical app/session initialization without pretending that a WebSocket is an RTMP connection.

## Verified connection and login flow

### Global/login connection

- The server identifies global apps as `tcn` or `master/test`.
- On global connect, RTMP credentials are parsed from the connection's extra arguments.
- `onConnectAuth` is dispatched with the legacy positional argument list:
  `[connectType, username, password, timeStr, bySession, hash]`.
- The auth handler validates credentials and stores session ID, account ID, and username on the `Connection`.
- For global connections, the auth handler pushes `updateAccount({email, password})`.
- The connection starts retrying `onLineList(version, info)` until the client confirms it by calling one of the recognized methods: `getShopConfig`, `getLimitShopConfig`, `getRemainShopConfig`, or `getLineInfo`.
- The global `getLineInfo` handler returns line information and also causes the character-list callback path to run.

### Scene/line connection

- The server recognizes app names with `line*` or `scene*` as scene connections.
- Scene credentials are parsed as:
  `[connectType, username, password, timeStr, bySession, lineID, characterID]`.
- The scene connection also invokes `onConnectAuth` with the first five credentials (and an empty final hash argument).
- For a normal scene connection, the server schedules `onIcl` (character list) after 500 ms.
- For a change-line connection (`connectType == "C"`) with a character ID, the server sets the selected character and dispatches `chooseCharactor` after 500 ms.
- For scene connections, successful auth pushes `onLogin({id: "0", lv: "0"})`.

### Character selection

- The original client calls `chooseCharactor(characterID)` on the gameplay `remote` connection.
- The server validates the character belongs to the authenticated account, loads character/cache state, sets the character on the connection, and emits `onReadCharData(false)`, followed by `onChooseCharactor(payload)` and further initialization callbacks.
- `Core.startGame` explicitly sets the global callback target to `CallBackGlobal` and the gameplay callback target to `CallBack`, then calls `chooseCharactor` and `getShopConfig` on the gameplay remote.

## Compatibility matrix — first vertical slice

| Logical connection | Client request / server event | Server behavior | Browser implementation requirement |
|---|---|---|---|
| Global | Connect to `tcn` / `master/test` | Parses credentials and dispatches `onConnectAuth` | Explicit global-session initialization; never accept arbitrary app name from browser |
| Global | `onConnectAuth` | Validates credentials, sets session, sends `updateAccount` | Preserve auth errors and callback payload keys |
| Global | `onLineList(version, info)` | Pushes line list and login metadata; retries until confirmation | Handle unsolicited callback and retry-safe UI |
| Global | `getLineInfo()` | Returns configured lines and initiates character list callback | Preserve return shape and callback ordering |
| Global | `getShopConfig()`, `getLimitShopConfig()`, `getRemainShopConfig()` | Confirm receipt of initial line-list callback; return data through dispatcher where applicable | Preserve exact method spellings and initial handshake semantics |
| Scene | Connect to `line*` / `scene*` | Parses credentials, line ID, character ID; authenticates | Distinct logical scene session with server-validated line/character context |
| Scene | `onLogin({id:"0",lv:"0"})` | Sent after scene auth | Handle callback separately from global login |
| Scene | `onIcl(characterList)` | Pushes character list for normal scene connection | Character selection UI consumes callback |
| Scene | `chooseCharactor(characterID)` | Selects character, loads state, sends `onReadCharData`, `onChooseCharactor`, and initialization callbacks | Maintain callback ordering and typed payloads |
| Scene | Gameplay RPCs | Routed by dispatcher; callbacks may be pushed asynchronously | Single callback router with exact legacy method names |
| Both | Disconnect / kick / shutdown | Server pushes status/kick callbacks, closes connection, persists/removes scene state | Deterministic cleanup, reconnect handling, save-state semantics |

This is an initial flow matrix, not a complete RPC catalogue. The server has a much larger handler surface; it must be inventoried by feature before those features are ported.

## Important protocol details

- Legacy RPC method names are case-sensitive and include spellings such as `chooseCharactor`, `onIcl`, and `onChooseCharactor`. Do not "correct" them.
- The Flash `RemoteObj` sets `ObjectEncoding.AMF0` and calls `NetConnection.call`. Calls without a Responder are effectively callback-driven; calls with a Responder use RTMP transaction results.
- The server decodes the first AMF command-object/responder slot and then the positional arguments. The WebSocket adapter must preserve the logical argument list and distinguish fire-and-forget calls from calls expecting a result.
- The server sends callbacks using `Connection.SendCallback`; callbacks can be initiated from handlers, timers, broadcasts, scene events, and shutdown/kick flows.
- Dispatcher rate limits are already defined server-side and partly mirror `docs/client/config/RPCConfig.as`. The browser may additionally throttle for UX, but server-side limits remain authoritative.
- The current dispatcher logs full arguments for non-quiet methods. Before enabling browser sessions, review redaction of passwords, session credentials, and private payloads in logging.

## Architectural consequences

### Required server refactor before gateway implementation

1. Extract a transport-neutral inbound method such as `Connection.DispatchRPC(ctx, method, args, responseMode)` from `OnUnknownCommandMessage`. Keep AMF decoding and RTMP transaction encoding in the RTMP adapter.
2. Preserve one common outbound callback path through `Connection.SendCallback`, backed by the configured transport.
3. Factor connection initialization into explicit constructors/initializers for global and scene roles, so WebSocket connections can set trusted app role and line context without fabricating RTMP `NetConnectionConnect` objects.
4. Keep global and scene roles separate initially. Do not collapse them into one socket until all server assumptions about account online checks, character selection, scene state, and callback routing are understood.
5. Ensure browser request IDs are not treated as RTMP transaction IDs. Define explicit result semantics and only return results for RPCs that need them; legacy callbacks remain server-pushed events.
6. Ensure the server-side WebSocket auth flow uses the same auth service and online-session enforcement. Do not trust account ID, character ID, line ID, or role supplied by the browser without validating them against the authenticated session and configured line.

### Proposed browser first slice

- Two logical RPC channels (global and scene) managed by one network session coordinator.
- Shared RPC method client with fire-and-forget and request/result APIs.
- Separate callback registries for global and gameplay callback namespaces.
- State machine: disconnected → global-authenticating → global-ready/character-list → scene-connecting → scene-ready → character-loading → in-world.
- Do not begin map rendering or broad feature implementation until the first login/character flow works end-to-end.

## Open questions / blockers

- Locate and trace the complete client bootstrap/login code that creates and connects `Login_Model.login_app`, `Login_Model.game_app`, `Login_Model.app`, `Core.global`, and `Core.remote`. The inspected `Core.as` excerpt confirms separate global and gameplay remotes but does not by itself reveal every URL, credential, and reconnect transition.
- Confirm whether a WebSocket connection can represent each logical role independently, or whether a shared browser session with two server-side logical `Connection` objects is preferable. The latter likely matches current server semantics more closely.
- Audit all direct uses of `netConn`, RTMP transport type assertions, `AppName`, `TCUrl`, and protocol fields across the server package before extracting the connection lifecycle.
- Audit the complete server callback surface and all broadcast/scene fan-out paths for assumptions about RTMP transport and connection lifetime.
- Establish exact login response timing and line selection transitions from the remaining client bootstrap files and tests.

## Next safe engineering step

Complete the bootstrap/login trace and callback/RPC inventory, then implement only the transport-neutral dispatch seam with unit tests. Do not add the WebSocket listener or modify production connection behavior until the seam is tested and the global/scene lifecycle design is approved.
