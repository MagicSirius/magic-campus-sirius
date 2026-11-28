# Flash SWF Portuguese Language Check

**Date:** 2026-11-28  
**Status:** Static language inspection passed; runtime test pending.  
**Scope:** Existing Flash SWF client and its decompiled read-only reference. No client, SWF, asset, or server files changed.

## Finding

The decompiled client reference at `docs/client/config/Language.as` contains a substantial Portuguese localization.

Inspection of the 830,089-character, 9,484-line file found:
- 8,879 array/object localization assignments.
- 14,534 Portuguese accented characters.
- 3,153 matches for common Portuguese UI/game vocabulary (for example: "Você", "Instruções", "Deseja", "Personagem", "missão", "nível", "mochila").
- No CJK ideographs in the inspected source.
- The opening localization entries include Portuguese UI strings such as "Encerrar encontro automático", "Minimizar", "Fechar", and "Você não possui...".

This is strong evidence that the decompiled client reference is a Portuguese-localized build. It is not yet proof that the runtime SWF currently served by the stack loads this exact localization class or that every screen and server-provided string is Portuguese.

## Runtime test prerequisites

The repository README documents the original Flash test path:
- Static client and resources served on port `8888`.
- RTMPE game connection on port `1935`.
- SWF entry point: `http://localhost:8888/s/sv/GameLoaders.swf?isExpand=true`.
- Standalone Flash Player 32 debug projector supplied under `docs/flashplayer/`.
- Server stack is Docker Compose plus the Supabase CLI; initial setup generates `docker/.env` and applies migrations/seeds.

The repository profile at `frontend/s/sv/profile/config.xml` currently points resources to `http://localhost:8888/s/` and game logic to `127.0.0.1:1935/master/test/`. These are local-development endpoints, not a public hosted environment.

## Test checklist

1. Start the game stack without resetting or wiping any existing database.
2. Confirm the SWF and resource edge responds on port 8888 and RTMPE edge on port 1935.
3. Open the SWF with the supplied standalone projector (not a modern browser tab).
4. Check login, line selection, character selection, first map, NPC dialogue, inventory, quests, and battle UI.
5. Record any English/Chinese strings, garbled accents, missing glyphs, or screens that fail to load.
6. Check server-provided content separately: static client localization does not guarantee that database seed data, NPC dialogue, announcements, item names, or event text are all Portuguese.

## Safety and preservation

- Do not edit `docs/client/`; it remains a read-only reference.
- Do not overwrite `frontend/s/sv/GameLoaders.swf` or original resources.
- Do not run a destructive database reset on an environment with data to preserve.
- Use the standalone projector distributed with the project; browser Flash support is not a reliable test path.
- Runtime status remains unverified until the server is started and the SWF is opened against it.
