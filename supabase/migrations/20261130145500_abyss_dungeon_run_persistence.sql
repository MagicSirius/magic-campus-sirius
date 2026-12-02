-- Persistent run state for Liệt Diễm Thâm Uyên (maps 517-520).
-- This migration deliberately does not enable dungeon entry; handlers will
-- be wired only after the repository/service layer is implemented and tested.

create table if not exists player.abyss_dungeon_runs (
    id bigint generated always as identity primary key,
    group_id bigint not null,
    leader_character_id bigint not null references player.characters(id) on delete cascade,
    channel_id integer not null,
    difficulty smallint not null check (difficulty between 1 and 3),
    current_floor smallint not null default 1 check (current_floor between 1 and 4),
    status text not null default 'active'
        check (status in ('active', 'completed', 'failed', 'abandoned', 'expired')),
    progress jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    expires_at timestamptz not null default (now() + interval '3 hours'),
    completed_at timestamptz
);

create unique index if not exists abyss_dungeon_one_active_run_per_group
    on player.abyss_dungeon_runs (group_id)
    where status = 'active';

create index if not exists abyss_dungeon_runs_expiry_idx
    on player.abyss_dungeon_runs (expires_at)
    where status = 'active';

create table if not exists player.abyss_dungeon_run_members (
    run_id bigint not null references player.abyss_dungeon_runs(id) on delete cascade,
    character_id bigint not null references player.characters(id) on delete cascade,
    joined_at timestamptz not null default now(),
    last_seen_at timestamptz not null default now(),
    left_at timestamptz,
    primary key (run_id, character_id)
);

create index if not exists abyss_dungeon_members_character_idx
    on player.abyss_dungeon_run_members (character_id, run_id);

alter table player.abyss_dungeon_runs enable row level security;
alter table player.abyss_dungeon_run_members enable row level security;

revoke all on player.abyss_dungeon_runs from public, anon, authenticated;
revoke all on player.abyss_dungeon_run_members from public, anon, authenticated;
grant select, insert, update, delete on player.abyss_dungeon_runs to service_role;
grant select, insert, update, delete on player.abyss_dungeon_run_members to service_role;
grant usage, select on sequence player.abyss_dungeon_runs_id_seq to service_role;

create or replace function player.create_abyss_dungeon_run(
    p_group_id bigint,
    p_leader_character_id bigint,
    p_channel_id integer,
    p_difficulty smallint
)
returns bigint
language plpgsql
set search_path to ''
as $function$
declare
    v_run_id bigint;
begin
    if p_group_id is null or p_group_id <= 0
       or p_leader_character_id is null or p_leader_character_id <= 0
       or p_channel_id is null or p_channel_id <= 0
       or p_difficulty is null or p_difficulty not between 1 and 3 then
        raise exception 'invalid abyss dungeon run arguments' using errcode = '22023';
    end if;

    -- Release stale active runs before applying the one-active-run-per-group
    -- constraint, so an expired session cannot block a new attempt.
    update player.abyss_dungeon_runs
    set status = 'expired', updated_at = now()
    where group_id = p_group_id
      and status = 'active'
      and expires_at <= now();

    insert into player.abyss_dungeon_runs (
        group_id, leader_character_id, channel_id, difficulty
    )
    values (
        p_group_id, p_leader_character_id, p_channel_id, p_difficulty
    )
    on conflict (group_id) where status = 'active' do nothing
    returning id into v_run_id;

    if v_run_id is null then
        select id into v_run_id
        from player.abyss_dungeon_runs
        where group_id = p_group_id and status = 'active'
        for update;
    end if;

    return v_run_id;
end;
$function$;

create or replace function player.get_abyss_dungeon_run(p_run_id bigint)
returns setof player.abyss_dungeon_runs
language sql
stable
set search_path to ''
as $function$
    select *
    from player.abyss_dungeon_runs
    where id = p_run_id;
$function$;

create or replace function player.get_active_abyss_dungeon_run(p_group_id bigint)
returns setof player.abyss_dungeon_runs
language sql
stable
set search_path to ''
as $function$
    select *
    from player.abyss_dungeon_runs
    where group_id = p_group_id and status = 'active'
      and expires_at > now();
$function$;

create or replace function player.upsert_abyss_dungeon_run_member(
    p_run_id bigint,
    p_character_id bigint
)
returns boolean
language plpgsql
set search_path to ''
as $function$
declare
    v_rows integer := 0;
begin
    if p_run_id is null or p_run_id <= 0 or p_character_id is null or p_character_id <= 0 then
        raise exception 'invalid abyss dungeon member arguments' using errcode = '22023';
    end if;

    insert into player.abyss_dungeon_run_members (run_id, character_id, left_at, last_seen_at)
    select r.id, p_character_id, null, now()
    from player.abyss_dungeon_runs r
    where r.id = p_run_id
      and r.status = 'active'
      and r.expires_at > now()
    on conflict (run_id, character_id) do update
        set left_at = null, last_seen_at = now();
    get diagnostics v_rows = row_count;
    return v_rows > 0;
end;
$function$;

create or replace function player.update_abyss_dungeon_run(
    p_run_id bigint,
    p_current_floor smallint,
    p_progress jsonb,
    p_status text default 'active'
)
returns boolean
language plpgsql
set search_path to ''
as $function$
declare
    v_rows integer := 0;
begin
    if p_current_floor not between 1 and 4
       or p_status not in ('active', 'completed', 'failed', 'abandoned', 'expired')
       or p_progress is null or jsonb_typeof(p_progress) <> 'object' then
        raise exception 'invalid abyss dungeon progress' using errcode = '22023';
    end if;

    update player.abyss_dungeon_runs
    set current_floor = p_current_floor,
        progress = p_progress,
        status = p_status,
        updated_at = now(),
        completed_at = case when p_status = 'completed' then now() else completed_at end
    where id = p_run_id
      and status = 'active'
      and expires_at > now();
    get diagnostics v_rows = row_count;
    return v_rows > 0;
end;
$function$;

revoke all on function player.create_abyss_dungeon_run(bigint, bigint, integer, smallint) from public, anon, authenticated;
revoke all on function player.get_abyss_dungeon_run(bigint) from public, anon, authenticated;
revoke all on function player.get_active_abyss_dungeon_run(bigint) from public, anon, authenticated;
revoke all on function player.upsert_abyss_dungeon_run_member(bigint, bigint) from public, anon, authenticated;
revoke all on function player.update_abyss_dungeon_run(bigint, smallint, jsonb, text) from public, anon, authenticated;

grant execute on function player.create_abyss_dungeon_run(bigint, bigint, integer, smallint) to service_role;
grant execute on function player.get_abyss_dungeon_run(bigint) to service_role;
grant execute on function player.get_active_abyss_dungeon_run(bigint) to service_role;
grant execute on function player.upsert_abyss_dungeon_run_member(bigint, bigint) to service_role;
grant execute on function player.update_abyss_dungeon_run(bigint, smallint, jsonb, text) to service_role;
