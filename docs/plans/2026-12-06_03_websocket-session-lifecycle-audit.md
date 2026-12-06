# WebSocket Gateway Readiness — Session Lifecycle Audit

**Status:** Audit completed; gateway implementation is not yet safe to enable.
**Scope:** Read-only inspection of the merged transport-neutral RPC ingress and current RTMP connection lifecycle.
**Compatibility rule:** The original RTMP/RTMPE path must remain unchanged.

## Confirmed foundation

- `Connection.HandleRPCRequest(method, transactionID, args)` is the shared inbound RPC dispatch entry point.
- `OnUnknownCommandMessage` remains the RTMP/AMF0 decoder and delegates to that entry point.
- `Connection.SendCallback` and `SendCallbackSync` already write through the configured `Transport`.
- `Server.AllocateConnection` installs shared online checks, line-list provider, disconnect notifier, close callback, and session registration.
- `Server.RemoveConnection` owns player-cache persistence, scene removal, disconnect notification, and session deletion.

## Lifecycle findings from current code

### Global/login connection

The RTMP path currently performs all of the following in `Connection.OnConnect` / `handleGlobalConnect`:

1. Stores app name, TCUrl, protocol, and connection timestamp from RTMP connect metadata.
2. Determines global context from the RTMP app name (`tcn` or `master/test`).
3. Parses the six legacy credential values from AMF ExtraArgs.
4. Stores the username and dispatches `onConnectAuth` with the positional arguments:
   `[connectType, username, password, timeStr, bySession, hash]`.
5. Preserves account-online checks and force-login behavior for connect types `F` and `C`.
6. Initializes the onLineList retry/confirmation state and starts the retry loop.
7. Performs an RTMP-only SetChunkSize exchange when the negotiated chunk size exceeds 128.

The authentication dispatch, online checks, and logical session initialization are reusable concepts. Steps 1, 2, 3 and 7 are RTMP adapter concerns and must not be fabricated by a WebSocket client.

### Scene/line connection

The RTMP scene path currently:

1. Parses credentials plus line and character IDs from AMF ExtraArgs.
2. Stores username and channel/line ID.
3. Dispatches `onConnectAuth` with the legacy five credential values plus an empty hash.
4. Performs the RTMP-only SetChunkSize exchange.
5. For change-line (`connectType == "C"`) with a character ID, preselects the character and dispatches `chooseCharactor` after 500 ms.
6. Otherwise dispatches `sendCharList` through `sendOnIclCallback` after 500 ms.

The line ID and character ID must be validated against server-owned line configuration and the authenticated account. The browser must not choose arbitrary app names or use client-supplied IDs as authorization.

### Connection allocation and cleanup

`Server.AllocateConnection` is the preferred shared allocation seam. It currently registers each logical connection in the same `sessions` map used by online checks and cleanup. A browser login likely needs two logical connections (global and scene), matching the original client's `Core.global` and `Core.remote` topology.

This has an important consequence: a browser transport connection is not necessarily equivalent to one game `Connection`. The implementation must define a browser-session owner that tracks both logical connections and closes them atomically on WebSocket disconnect.

`Server.RemoveConnection` must continue to run for each logical connection so player state is saved and scene membership is removed. Do not bypass this callback during WebSocket cleanup.

## Transport-specific assumptions found

- `Connection.OnConnect` depends on RTMP's `NetConnectionConnect` structure and app/TCUrl metadata.
- Credential extraction depends on AMF0 arrays / ECMA arrays.
- Both global and scene connect handlers contain RTMP-specific chunk-size negotiation by type-asserting `*RTMPTransport`.
- `OnServe` initializes the RTMP transport from the RTMP library connection.
- `Connection.Close` closes both the configured transport and an optional raw `net.Conn`.

The transport-neutral RPC entry point alone does not initialize a valid authenticated logical session. The gateway needs an explicit session bootstrap API, not a fake RTMP connect command.

## Required next implementation slice

1. Introduce a typed, transport-neutral logical connection bootstrap API for global and scene roles. It must accept already-decoded credential values and trusted server-resolved line context, not raw browser app names.
2. Reuse the existing `onConnectAuth` dispatcher handler, online-account checks, session fields, line-list state, and scene initialization behavior without duplicating game rules.
3. Keep RTMP parsing, TCUrl/protocol metadata, chunk-size negotiation, and AMF0 decoding in the RTMP adapter.
4. Add a WebSocket session owner that allocates one global and one scene logical connection as needed, and deterministically closes both.
5. Implement a WebSocket transport with ordered writes, bounded queues, deadlines, heartbeat, strict Origin allow-list, message-size/rate limits, and versioned envelope validation.
6. Add integration tests for successful and rejected authentication, duplicate login, change-line, callback delivery, disconnect persistence, and isolation between two logical connections.
7. Only then add a feature-flagged WebSocket listener. Do not expose it publicly until the security and lifecycle tests pass.

## Explicit non-goals for this slice

- No WebSocket listener or public endpoint.
- No changes to authentication/token semantics, account data, database schema, Redis, Railway, or Supabase.
- No changes to Flash files, SWFs, ActionScript references, or existing RTMP listener.
- No arbitrary account/character identity supplied by the browser is trusted.
- No deployment.

## Acceptance criteria for the gateway PR

- Existing RTMP/RTMPE tests and behavior remain unchanged.
- Browser global and scene connections use the same dispatcher and application services as Flash.
- Browser disconnect triggers the same persistence and scene cleanup as RTMP disconnect.
- A rejected global login cannot leave an orphan scene connection.
- The client cannot select an arbitrary app, line, character, or account identity.
- All WebSocket frames and callbacks are ordered per logical connection and bounded in memory.
- The listener is disabled by default and is not enabled in production by this PR.
