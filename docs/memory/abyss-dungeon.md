# Liệt Diễm Thâm Uyên — persistent run model

This is the persistence foundation for the four-floor dungeon (maps 517–520).
It is intentionally separate from the live RTMP scene registry: database rows
survive a game-server restart; SceneManager membership is rebuilt from the run and its member list
when the runtime integration is added.

## Tables

- `player.abyss_dungeon_runs` stores the group run, leader, channel, selected difficulty (1–3), current floor (1–4), lifecycle status, JSONB objective counters, and expiry/completion timestamps.
- `player.abyss_dungeon_run_members` records each character in the run, including last-seen and leave timestamps.

A partial unique index permits only one active run per group. Starting a run
expires an old timed-out run before inserting a new one. Both tables have RLS
enabled and direct anon/authenticated privileges revoked; game-server access
is through service_role only.

## Database functions

- `player.create_abyss_dungeon_run(group, leader, channel, difficulty)` creates a run or returns the group's current active run.
- `player.get_abyss_dungeon_run(run_id)` and `player.get_active_abyss_dungeon_run(group_id)` read run state.
- `player.upsert_abyss_dungeon_run_member(run_id, character_id)` adds or reactivates a member only while the run is active and not expired.
- `player.update_abyss_dungeon_run(run_id, floor, progress, status)` persists objective counters and lifecycle transitions.

## Runtime integration still required

This schema alone does not enable the dungeon. The Go repository/service must
validate leader and group membership, persist the run before moving anyone,
load and restore membership on reconnect, and call SceneManager.EnterInstance
for each online participant. Floor changes must use MoveToInstance; exits
must use LeaveInstance. Combat, NPCs, monster spawns, drops and reward claims
must all be scoped to the run ID before the NPC entry action is enabled.

No production migration has been applied by this change.