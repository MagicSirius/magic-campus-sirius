# Web Client and Communication Bridge Architecture

**Date:** 2026-11-27  
**Status:** Proposed architecture; implementation not started  
**Scope:** Browser client and browser-to-game-server transport, without changing the decompiled Flash reference.

## Goals

- Deliver a browser-native client that does not require Flash Player or a browser plugin.
- Reuse the existing Go application services, RPC handlers, repositories, authentication, scene management, and game rules.
- Preserve the original game's observable behavior: RPC method names (including legacy spellings), argument order, callback names, payload keys, and state transitions.
- Keep `docs/client/` read-only and leave all existing Flash files and assets untouched.
- Support online development and deployment without requiring the player to install software.

## Repository constraints discovered

- `AGENTS.md` is the source of truth for coding rules: Go for backend, TypeScript + pnpm for frontend; never edit ActionScript `.as` files.
- `docs/client/` is explicitly a read-only decompiled reference.
- The current server accepts RTMP/RTMPE and uses AMF0. The browser has no native RTMPE/RTMP client API.
- `internal/infrastructure/rtmp/transport.go` defines a transport interface and currently has an RTMP/AMF0 implementation. The RPC dispatcher and handlers operate above that transport boundary.
- `Connection` owns session state and sends callbacks through its configured transport. This is a promising integration seam, but lifecycle, authentication, connection registration, and all callback paths must be audited before implementation.
- `frontend/` currently contains the legacy SWF/resource hosting tree, not a web application. Keep that tree intact.
- `DISCLAIMER.md` says third-party game client files/assets and game data do not inherit the repository's Apache-2.0 license. Confirm distribution rights before packaging or publishing those materials.

## Proposed high-level architecture

```text
Browser
  Web Client (TypeScript)
    UI / screens
    Game renderer and input
    Domain state stores
    RPC client + callback router
    Asset manifest / resource loader
          |
          | WSS (versioned JSON message envelope)
          v
Go WebSocket Gateway (new adapter; same game-server process initially)
    Origin and session validation
    Connection lifecycle / heartbeat / limits
    Message schema validation
    RPC method allow-list and rate limiting
    WebSocketTransport implementation
          |
          | existing Connection + RPCDispatcher
          v
Existing handlers -> application services -> domain/repositories
          |
          v
PostgreSQL / Redis / existing game infrastructure
```

The WebSocket gateway is an adapter, not a second game server. It should route supported browser RPC calls into the same dispatcher and use the same connection/session abstractions wherever possible. It must not duplicate game rules or query the database directly.

## Wire protocol proposal

Use a small, explicitly versioned JSON envelope over WebSocket. The first implementation should support only the message forms required by login and character selection; expand only as features are traced and tested.

Client request:

```json
{
  "v": 1,
  "type": "rpc",
  "id": "client-generated-request-id",
  "method": "getLineInfo",
  "args": []
}
```

Server callback:

```json
{
  "v": 1,
  "type": "callback",
  "method": "onStatus",
  "args": [{ "level": "status", "code": "..." }]
}
```

Request result/error:

```json
{ "v": 1, "type": "result", "id": "client-generated-request-id", "result": null }
{ "v": 1, "type": "error", "id": "client-generated-request-id", "code": "RPC_FAILED", "message": "Request failed" }
```

Protocol rules:
- JSON is the browser transport representation only; it does not redefine the legacy RPC contract.
- Preserve argument order and payload property names exactly. Do not normalize legacy typos.
- Keep callback delivery asynchronous and ordered per connection.
- Define explicit limits for frame size, message rate, outstanding requests, and write deadlines.
- Reject unknown protocol versions, message types, and methods.
- Do not expose internal stack traces, database errors, secrets, or authentication details in client-facing errors.
- Use WSS in deployed environments; validate Origin and authenticate the connection. Never treat a client-supplied account or character ID as proof of identity.
- The gateway must support server-pushed callbacks independently of a pending request.
- Add heartbeat/ping handling and deterministic cleanup on disconnect.

The envelope is a proposed browser protocol, not a claim that the legacy Flash client used JSON. A compatibility matrix must map each browser RPC and callback to the exact existing server method and legacy payload contract.

## Go-side integration design

Preferred direction:
1. Introduce a WebSocket transport adapter that implements the existing `Transport` interface (or a narrowly scoped sibling abstraction if the existing interface semantics prove unsuitable).
2. Extract/reuse connection allocation and registration so WebSocket sessions receive the same online checks, line providers, disconnect notifications, and cleanup behavior as RTMP sessions.
3. Establish the correct logical app context (`tcn` for global/login and the configured line/scene app for gameplay) before dispatch. Do not accept arbitrary app names from the browser.
4. Route RPC messages through the existing `RPCDispatcher`, preserving per-method rate limits and the existing handler registration.
5. Route callbacks produced by `Connection.SendCallback` and other server-push paths through the WebSocket transport.
6. Keep RTMP/RTMPE listener and transport behavior unchanged for the original client.

Important unknowns to resolve before coding:
- Whether `Connection` has RTMP-specific assumptions outside `Transport` (for example direct `netConn` use, RTMP connect lifecycle, stream/app state, or methods that type-assert the transport).
- How global login and gameplay/scene connections are currently paired and whether one browser session requires two logical connections, as the Flash client may do.
- Whether any handlers depend on RTMP-specific command metadata, transaction IDs, or callback timing.
- Whether server callbacks are always emitted through `Connection` or some paths bypass it.
- Which WebSocket library/version is acceptable under the project's Go dependency policy. No new dependency should be added until the adapter shape and existing dependency inventory are reviewed.

Do not implement a generic RTMP-over-WebSocket tunnel as the default solution. Tunneling RTMP still requires the browser to implement RTMP/RTMPE and would preserve much of the complexity we are trying to remove. A protocol adapter at the existing RPC/transport boundary is the preferred experiment, subject to the audits above.

## Browser client structure

Proposed location: `frontend/web/` so the existing `frontend/s/` assets and SWF hosting remain untouched.

Suggested modules (create only as the implementation reaches each milestone):

- `src/app/`: bootstrap, routing between login/lobby/game states, configuration.
- `src/network/`: WebSocket lifecycle, envelope types, RPC request manager, callback registry, reconnect policy.
- `src/protocol/`: versioned schemas and typed compatibility mappings.
- `src/state/`: account, character, line, scene, inventory, battle and UI state.
- `src/features/`: login, character selection, scene, chat, inventory, quest, battle and other feature modules.
- `src/rendering/`: renderer abstraction, camera, map layers, sprites, animation and input.
- `src/assets/`: resource URL resolver, manifest, cache and preload strategy.
- `src/ui/`: reusable UI components and screen layouts.
- `tests/`: protocol contract, state transition, rendering and end-to-end tests.

Use TypeScript and pnpm as required by repository rules. Select the rendering engine only after inspecting asset formats, map coordinate conventions, animation/sprite requirements, text rendering, and performance needs. PixiJS is a candidate for 2D rendering, not yet a locked dependency. Keep UI state and game simulation independent from the rendering library.

## Asset strategy

- Preserve `frontend/s/` exactly as-is during the first milestones.
- Inventory file formats, dimensions, naming conventions, map metadata, sprite sheets, fonts, and audio before writing loaders.
- Create a web asset manifest/loader that references only files whose use and redistribution are authorized.
- Prefer reusing compatible existing assets by URL; convert formats only when technically necessary and legally permitted.
- Do not copy Flash SWF binaries or proprietary Flash Player files into the new web client.
- Keep asset conversion outputs in a separate web-specific directory; never overwrite source assets.

## Security and operational requirements

- TLS/WSS at the public edge.
- Strict Origin allow-list, message/frame size caps, read/write deadlines, connection limits, heartbeat and idle timeout.
- Reuse server authentication and session rules; no browser-trusted account IDs.
- Apply dispatcher rate limits and add gateway-level abuse limits.
- Avoid logging credentials, session tokens, or full sensitive payloads.
- Graceful shutdown and disconnect cleanup must save player state through existing mechanisms.
- Keep the current RTMP port and Flash behavior unchanged during rollout.
- Add metrics for active WebSocket sessions, rejected messages, RPC latency/errors, callback queue depth, disconnect causes and reconnects.

## Delivery milestones and acceptance criteria

### Milestone 0 — Contract and lifecycle audit
- Trace RTMP connect/auth, global vs scene connection setup, dispatcher invocation, callback writes, and disconnect cleanup.
- Build a browser-RPC compatibility table from existing handler registrations and the read-only ActionScript reference.
- Confirm exact session topology and identify RTMP-only assumptions.
- No production behavior changes.

### Milestone 1 — Transport adapter proof of concept
- Add an isolated WebSocket endpoint and transport adapter behind a feature/config flag.
- Support connect, one harmless test RPC, callback delivery, heartbeat and clean disconnect.
- Add unit and integration tests for envelope validation and callback ordering.
- Verify the original RTMP client path remains unchanged.

### Milestone 2 — Login and character selection
- Implement browser login, server/line list, character list and character selection.
- Match existing auth/session behavior and error states.
- Verify the same account/session restrictions as the original client.

### Milestone 3 — First playable scene
- Load one verified map and its assets; render player/NPCs; implement movement and chat.
- Validate coordinate transforms, collision/obstacles and server-authoritative position updates.

### Milestone 4 — Game systems
- Add inventory, equipment, quests, pets, battle, trading, guilds and other systems in dependency order.
- Each feature requires an RPC/callback contract test and an end-to-end validation.

### Milestone 5 — Browser rollout
- Deploy web client and gateway alongside the existing RTMP service.
- Run compatibility and load tests, verify reconnect and state persistence, then invite controlled testers.
- Do not remove or disable the Flash path as part of the initial rollout.

## Definition of done for the architecture phase

- This document is reviewed and accepted.
- Milestone 0 has a complete connection lifecycle diagram and RPC/callback compatibility matrix.
- No ActionScript reference files, SWF files, or existing source assets were modified.
- No new dependency, cloud service, paid hosting, database migration, or public deployment is introduced without a separate review and approval.
