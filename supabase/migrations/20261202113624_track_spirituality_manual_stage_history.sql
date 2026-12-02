-- This migration was applied directly to the Sirius Supabase project at
-- 2026-12-02 11:36 UTC. Keep this exact version in source control so the
-- migration history remains reproducible and db push can resolve remote state.
alter table player.character_quest_loops
    add column if not exists stage_quest_ids integer[] not null default '{}';

drop function if exists player.upsert_character_quest_loop(bigint, integer, integer, bigint, boolean, integer);

create or replace function player.upsert_character_quest_loop(
    p_character_id bigint,
    p_loop_id integer,
    p_ft integer,
    p_take_date_ms bigint,
    p_active boolean,
    p_active_quest_id integer,
    p_stage_quest_ids integer[]
)
returns setof player.character_quest_loops
language sql
set search_path to ''
as $function$
    insert into player.character_quest_loops (
        character_id, loop_id, ft, take_date_ms, active,
        active_quest_id, stage_quest_ids
    )
    values (
        p_character_id, p_loop_id, p_ft, p_take_date_ms, p_active,
        p_active_quest_id, coalesce(p_stage_quest_ids, '{}')
    )
    on conflict (character_id, loop_id) do update set
        ft = excluded.ft,
        take_date_ms = excluded.take_date_ms,
        active = excluded.active,
        active_quest_id = excluded.active_quest_id,
        stage_quest_ids = excluded.stage_quest_ids,
        updated_at = now()
    returning *;
$function$;
