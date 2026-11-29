-- Persist each achievement requirement independently. This is required for
-- achievements whose completion depends on multiple distinct bosses or goals.
create table if not exists player.character_achievement_requirements (
    character_id bigint not null,
    achievement_id integer not null,
    requirement_id integer not null,
    progress integer not null default 0,
    target integer not null default 1,
    is_completed boolean not null default false,
    completed_at timestamptz,
    primary key (character_id, requirement_id),
    constraint character_achievement_requirements_parent_fk
        foreign key (character_id, achievement_id)
        references player.character_achievements (character_id, achievement_id)
        on delete cascade,
    constraint character_achievement_requirements_progress_nonnegative
        check (progress >= 0),
    constraint character_achievement_requirements_target_positive
        check (target > 0)
);

create index if not exists character_achievement_requirements_character_achievement_idx
    on player.character_achievement_requirements (character_id, achievement_id);

alter table player.character_achievement_requirements enable row level security;

grant select, insert, update, delete
    on player.character_achievement_requirements to service_role;

create or replace function player.list_character_achievement_requirements(p_character_id bigint)
returns setof player.character_achievement_requirements
language sql
set search_path to ''
as $function$
    select *
    from player.character_achievement_requirements
    where character_id = p_character_id
    order by achievement_id, requirement_id;
$function$;

create or replace function player.upsert_character_achievement_requirement(
    p_character_id bigint,
    p_achievement_id integer,
    p_requirement_id integer,
    p_progress integer,
    p_target integer,
    p_is_completed boolean,
    p_completed_at timestamptz
)
returns setof player.character_achievement_requirements
language sql
set search_path to ''
as $function$
    insert into player.character_achievement_requirements (
        character_id,
        achievement_id,
        requirement_id,
        progress,
        target,
        is_completed,
        completed_at
    )
    values (
        p_character_id,
        p_achievement_id,
        p_requirement_id,
        greatest(p_progress, 0),
        greatest(p_target, 1),
        p_is_completed,
        p_completed_at
    )
    on conflict (character_id, requirement_id) do update set
        achievement_id = excluded.achievement_id,
        progress = excluded.progress,
        target = excluded.target,
        is_completed = excluded.is_completed,
        completed_at = excluded.completed_at
    returning *;
$function$;

grant execute on function player.list_character_achievement_requirements(bigint) to service_role;
grant execute on function player.upsert_character_achievement_requirement(bigint, integer, integer, integer, integer, boolean, timestamptz) to service_role;
