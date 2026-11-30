-- Server-only access hardening for player state and runtime configuration.
-- The game server and dashboard use service_role; public clients must not access
-- player records or mutable runtime configuration directly through PostgREST.

-- player is an internal schema: no direct PostgREST access for client roles.
revoke usage on schema player from public, anon, authenticated;
grant usage on schema player to service_role;

-- Enable RLS on every player table found without it in the production audit.
alter table player.character_attributes enable row level security;
alter table player.character_daily_signins enable row level security;
alter table player.character_feature_states enable row level security;
alter table player.character_interface_settings enable row level security;
alter table player.character_life_skills enable row level security;
alter table player.character_magic_estate_bag enable row level security;
alter table player.character_magic_estate_logs enable row level security;
alter table player.character_magic_estate_replays enable row level security;
alter table player.character_magic_estate_slots enable row level security;
alter table player.character_magic_estates enable row level security;
alter table player.character_pet_arena_entries enable row level security;
alter table player.character_pet_fight_configs enable row level security;
alter table player.character_progression enable row level security;
alter table player.character_quest_loops enable row level security;
alter table player.character_resources enable row level security;
alter table player.character_wallet enable row level security;
alter table player.marriage_audit_log enable row level security;
alter table player.schedule_boss_state enable row level security;

-- Remove any inherited/client grants and ensure backend access is explicit.
revoke all privileges on table
    player.character_attributes,
    player.character_daily_signins,
    player.character_feature_states,
    player.character_interface_settings,
    player.character_life_skills,
    player.character_magic_estate_bag,
    player.character_magic_estate_logs,
    player.character_magic_estate_replays,
    player.character_magic_estate_slots,
    player.character_magic_estates,
    player.character_pet_arena_entries,
    player.character_pet_fight_configs,
    player.character_progression,
    player.character_quest_loops,
    player.character_resources,
    player.character_wallet,
    player.marriage_audit_log,
    player.schedule_boss_state
from public, anon, authenticated;

grant all privileges on table
    player.character_attributes,
    player.character_daily_signins,
    player.character_feature_states,
    player.character_interface_settings,
    player.character_life_skills,
    player.character_magic_estate_bag,
    player.character_magic_estate_logs,
    player.character_magic_estate_replays,
    player.character_magic_estate_slots,
    player.character_magic_estates,
    player.character_pet_arena_entries,
    player.character_pet_fight_configs,
    player.character_progression,
    player.character_quest_loops,
    player.character_resources,
    player.character_wallet,
    player.marriage_audit_log,
    player.schedule_boss_state
to service_role;

grant usage, select on sequence player.marriage_audit_log_id_seq to service_role;

-- Schedule-boss state functions are backend operations, not public RPCs.
revoke execute on function player.fetch_due_schedule_boss_spawns(timestamptz) from public, anon, authenticated;
revoke execute on function player.get_schedule_boss_state(integer, integer) from public, anon, authenticated;
revoke execute on function player.insert_missing_schedule_boss_states(jsonb) from public, anon, authenticated;
revoke execute on function player.list_alive_schedule_bosses(integer) from public, anon, authenticated;
revoke execute on function player.list_schedule_boss_keys() from public, anon, authenticated;
revoke execute on function player.mark_schedule_boss_alive(integer, integer, timestamptz) from public, anon, authenticated;
revoke execute on function player.mark_schedule_boss_killed(integer, integer, bigint, timestamptz, timestamptz) from public, anon, authenticated;
revoke execute on function player.upsert_schedule_boss_state(integer, integer, boolean, timestamptz, bigint, timestamptz, integer) from public, anon, authenticated;
grant execute on function player.fetch_due_schedule_boss_spawns(timestamptz) to service_role;
grant execute on function player.get_schedule_boss_state(integer, integer) to service_role;
grant execute on function player.insert_missing_schedule_boss_states(jsonb) to service_role;
grant execute on function player.list_alive_schedule_bosses(integer) to service_role;
grant execute on function player.list_schedule_boss_keys() to service_role;
grant execute on function player.mark_schedule_boss_alive(integer, integer, timestamptz) to service_role;
grant execute on function player.mark_schedule_boss_killed(integer, integer, bigint, timestamptz, timestamptz) to service_role;
grant execute on function player.upsert_schedule_boss_state(integer, integer, boolean, timestamptz, bigint, timestamptz, integer) to service_role;

-- Runtime configuration contains operational controls and must be server/admin only.
alter table public.game_tuning enable row level security;
alter table public.gateway_config enable row level security;
alter table public.gm_settings enable row level security;
alter table public.server_settings enable row level security;

revoke all privileges on table
    public.game_tuning,
    public.gateway_config,
    public.gm_settings,
    public.server_settings
from public, anon, authenticated;

grant all privileges on table
    public.game_tuning,
    public.gateway_config,
    public.gm_settings,
    public.server_settings
to service_role;

-- The dashboard API uses createAdminClient (service_role); these RPCs are not
-- callable directly by browser clients. The game server uses direct SQL for reads.
revoke execute on function public.delete_gateway_config(smallint) from public, anon, authenticated;
revoke execute on function public.delete_kv_setting(text, text) from public, anon, authenticated;
revoke execute on function public.list_game_tuning() from public, anon, authenticated;
revoke execute on function public.list_gateway_config() from public, anon, authenticated;
revoke execute on function public.list_gm_settings() from public, anon, authenticated;
revoke execute on function public.list_server_settings() from public, anon, authenticated;
revoke execute on function public.set_kv_setting(text, text, jsonb, text, text) from public, anon, authenticated;
revoke execute on function public.upsert_gateway_config(smallint, text, text, integer, boolean, boolean, text, smallint) from public, anon, authenticated;
grant execute on function public.delete_gateway_config(smallint) to service_role;
grant execute on function public.delete_kv_setting(text, text) to service_role;
grant execute on function public.list_game_tuning() to service_role;
grant execute on function public.list_gateway_config() to service_role;
grant execute on function public.list_gm_settings() to service_role;
grant execute on function public.list_server_settings() to service_role;
grant execute on function public.set_kv_setting(text, text, jsonb, text, text) to service_role;
grant execute on function public.upsert_gateway_config(smallint, text, text, integer, boolean, boolean, text, smallint) to service_role;

-- is_admin() is still used by existing authenticated-only RLS policies on
-- account/giftcode tables. Keep authenticated execution for those policies,
-- but never expose it to anon/PUBLIC.
revoke execute on function public.is_admin() from public, anon;
grant execute on function public.is_admin() to authenticated, service_role;
