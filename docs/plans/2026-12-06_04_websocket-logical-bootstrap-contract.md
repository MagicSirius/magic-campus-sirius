# WebSocket Logical Bootstrap Contract

**Status:** Design contract derived from the existing RTMP connection handlers.
**Scope:** Defines the safe boundary for the next implementation PR. No runtime behavior is changed here.

## Existing behavior that must be preserved

### Global connection

The RTMP adapter currently extracts six positional credential fields and calls the shared dispatcher:

`onConnectAuth(connectType, username, password, timeStr, bySession, hash)`

After successful authentication, the dispatcher populates the connection's `SessionContext`. The RTMP handler then applies account-online policy:

- `G` (ordinary login): reject if the account is already online locally or on a line server.
- `F` (force login): request local and remote disconnects for the authenticated account.
- `C` (change-line flow): skip the global duplicate-login force/disconnect policy.

The authenticated `AccountID` comes from the server-side authentication handler. It must never be accepted as an authoritative browser field.

Global login then initializes `NeedOnLineList=true`, `OnLineListConfirmed=false`, creates the stop channel, and starts the existing retry loop. The RTMP adapter additionally negotiates chunk size; this is not part of logical session bootstrap.

### Scene connection

The RTMP adapter extracts:
`connectType, username, password, timeStr, bySession, lineID, characterID`

It dispatches:
`onConnectAuth(connectType, username, password, timeStr, bySession, "")`

After authentication it sets the requested channel ID. For `C` with a positive character ID, it sets the character/state and dispatches `chooseCharactor(characterID)` after the existing 500 ms delay. Otherwise it dispatches the existing character-list callback after 500 ms.

The gateway must not accept an arbitrary app name or infer authorization from a client-provided line/character ID. The selected line must be resolved against server configuration, and the selected character must be verified as belonging to the authenticated account by the existing game handler before use.

## Proposed typed API boundary

The next code PR should introduce explicit request types, rather than expose the RTMP message structure to WebSocket code:

- `GlobalBootstrapRequest`: connect type and credential proof fields only.
- `SceneBootstrapRequest`: connect type and credential proof fields plus a server-validated line selection; optional character selection only for the existing change-line flow.
- `BootstrapGlobal(request)`: authenticate through the existing `onConnectAuth` dispatcher, apply the existing global online policy, then initialize the onLineList retry state.
- `BootstrapScene(request)`: authenticate through the existing dispatcher, set the validated line context, and preserve the current change-line / character-list behavior.

The API should return a typed error that distinguishes invalid credentials, banned account, maintenance, duplicate login, and unexpected internal failure. The RTMP adapter remains responsible for mapping those errors to existing RTMP close/reject responses. The WebSocket adapter maps them to a versioned JSON error envelope without leaking internal details.

## Session ownership requirements

A browser session owns two logical `Connection` instances:

- one global connection;
- one scene connection.

The owner must close both on WebSocket disconnect, bootstrap failure, timeout, or server shutdown. Each logical connection must be removed through the existing `Server.RemoveConnection` path so player-cache persistence, character disconnect handling, scene removal, and session deletion are preserved.

The owner must not allow an unauthenticated scene connection to survive a failed global authentication. It must not expose raw `Connection` pointers or internal numeric connection IDs to the browser.

## WebSocket envelope contract (initial proposal)

All client messages must include:
- `version`: protocol version, initially 1;
- `type`: one of the explicitly supported message types;
- `requestId`: bounded opaque identifier for request/response correlation;
- `payload`: type-specific validated data.

RPC messages carry a method name and positional argument array and are passed to `Connection.HandleRPCRequest`. The server must enforce an explicit method allow-list for the browser transport; exposing every registered RPC by default is not acceptable.

Server messages distinguish callback, RPC result, RPC error, and connection status. Writes are serialized per logical connection to preserve callback order.

## Security and operational requirements

- Listener disabled by default; no production endpoint in this design PR.
- Strict Origin allow-list; no wildcard origin with credentials.
- Message size, method name, argument depth, rate, and queue limits.
- Read/write deadlines and heartbeat.
- No password, session token, or credential proof in logs.
- Browser cannot choose account ID, arbitrary app name, arbitrary host, or unvalidated line ID.
- No trust in character ID until existing ownership checks have run.
- Disconnect must release both logical sessions and invoke normal cleanup.
- Existing RTMP/RTMPE behavior and configuration remain unchanged.

## Required tests before listener activation

1. Global bootstrap success populates the same server-derived session fields as RTMP.
2. Invalid credentials, banned account, and maintenance return the expected typed errors.
3. Ordinary login rejects local and remote duplicate sessions.
4. Force login preserves existing local and remote disconnect behavior.
5. Scene bootstrap rejects invalid line selection and does not trust browser-supplied account identity.
6. Change-line selection invokes the same character selection path as RTMP.
7. A failed global bootstrap cannot leave an allocated scene connection.
8. WebSocket disconnect closes both logical connections and invokes `RemoveConnection` for each.
9. Callback ordering and queue bounds are tested.
10. Existing RTMP tests remain unchanged and pass.

## Explicitly not implemented in this PR

No bootstrap methods, WebSocket listener, WebSocket dependency, JSON protocol, client changes, database changes, Railway configuration, or deployment.
