-- Retroactive achievement reconciliation from durable character facts.
-- This is intentionally conservative: only achievements with exactly one
-- requirement and a source table that proves the condition are reconciled.
-- Rewards are NOT claimed or granted by this function.
create or replace function player.backfill_character_achievements(p_character_id bigint)
returns table(unlocked_achievement_id integer, unlocked_achievement_name text)
language plpgsql
security definer
set search_path to ''
as $function$
declare
    candidate record;
    persisted player.character_achievements%rowtype;
begin
    if p_character_id is null or p_character_id <= 0 then
        return;
    end if;

    for candidate in
        with character_facts as (
            select
                c.id,
                coalesce(c.level, 1)::integer as level,
                greatest(coalesce(c.money, 0) + coalesce(c.money_bind, 0), 0)::bigint as silver_total,
                greatest(coalesce(c.gold, 0) + coalesce(c.gold_bind, 0), 0)::bigint as gold_total,
                greatest(coalesce(c.defense, 0), 0)::integer as physical_defense,
                greatest(coalesce(c.magic_defense, 0), 0)::integer as magical_defense,
                greatest(coalesce(c.speed, 0), 0)::integer as speed,
                greatest(coalesce(c.pop, 0), 0)::bigint as popularity,
                greatest(coalesce(c.reputation, 0), 0)::bigint as reputation
            from player.characters_full c
            where c.id = p_character_id
        ),
        raw_facts as (
            -- Character level milestones.
            select a.id as achievement_id, r.id as requirement_id,
                   least(f.level, (regexp_match(a.description, '(?i)(?:nível|nivel|cấp)\s*([0-9]+)'))[1]::integer) as progress,
                   (regexp_match(a.description, '(?i)(?:nível|nivel|cấp)\s*([0-9]+)'))[1]::integer as target
            from character_facts f
            join data.data_tbl_achievement a on a.id between 1001 and 1004 and a.enable = 1
            join data.data_tbl_achievement_require r on r.aid = a.id and r.type = 4

            union all

            -- Silver and gold balances. Current balances prove possession,
            -- not historical spending; spend achievements are intentionally excluded.
            select a.id, r.id,
                   least(case when a.id between 1017 and 1019 then f.silver_total else f.gold_total end,
                         nullif(regexp_replace(a.description, '[^0-9]', '', 'g'), '')::bigint)::integer,
                   nullif(regexp_replace(a.description, '[^0-9]', '', 'g'), '')::integer
            from character_facts f
            join data.data_tbl_achievement a on a.id between 1017 and 1020 and a.enable = 1
            join data.data_tbl_achievement_require r on r.aid = a.id and r.type = 4

            union all

            -- Combat attributes that are stored as current character stats.
            select a.id, r.id,
                   least(case a.id when 1045 then f.physical_defense when 1046 then f.magical_defense else f.speed end,
                         case a.id when 1045 then 40000 when 1046 then 40000 else 15000 end),
                   case a.id when 1045 then 40000 when 1046 then 40000 else 15000 end
            from character_facts f
            join data.data_tbl_achievement a on a.id in (1045,1046,1047) and a.enable = 1
            join data.data_tbl_achievement_require r on r.aid = a.id and r.type = 33

            union all

            -- Number of distinct titles already obtained.
            select a.id, r.id,
                   least((select count(distinct t.title_id)::integer
                          from player.character_titles t
                          where t.character_id = f.id), r.num::integer),
                   r.num::integer
            from character_facts f
            join data.data_tbl_achievement a on a.id between 1048 and 1050 and a.enable = 1
            join data.data_tbl_achievement_require r on r.aid = a.id and r.type = 7 and r.num > 0

            union all

            -- Historical login days recorded by the daily activity ledger.
            select a.id, r.id,
                   least((select count(distinct d.day)::integer
                          from player.character_daily_act d
                          where d.character_id = f.id and d.first_login_at is not null), r.num::integer),
                   r.num::integer
            from character_facts f
            join data.data_tbl_achievement a on a.id between 1051 and 1054 and a.enable = 1
            join data.data_tbl_achievement_require r on r.aid = a.id and r.type = 8 and r.num > 0

            union all

            -- Distinct pet species currently owned (not duplicate copies).
            select a.id, r.id,
                   least((select count(distinct p.template_id)::integer
                          from player.character_pets p
                          where p.character_id = f.id), r.num::integer),
                   r.num::integer
            from character_facts f
            join data.data_tbl_achievement a on a.id = 2001 and a.enable = 1
            join data.data_tbl_achievement_require r on r.aid = a.id and r.type = 2
                 and lower(coalesce(r.name,'')) in ('quantidade de mascotes','số lượng pet') and r.num > 0

            union all

            -- Total completed quests from the durable quest history.
            select a.id, r.id,
                   least((select count(*)::integer
                          from player.quest_history q
                          where q.character_id = f.id), r.num::integer),
                   r.num::integer
            from character_facts f
            join data.data_tbl_achievement a on a.id between 5042 and 5045 and a.type = 504 and a.enable = 1
            join data.data_tbl_achievement_require r on r.aid = a.id and r.type = 1
                 and lower(coalesce(r.name,'')) in ('số lượng nhiệm vụ hoàn thành','quantidade de missões concluídas') and r.num > 0

            union all

            -- Current popularity and reputation milestones.
            select a.id, r.id,
                   least(case when a.id between 3032 and 3035 then f.popularity else f.reputation end,
                         nullif(regexp_replace(a.description, '[^0-9]', '', 'g'), '')::bigint)::integer,
                   nullif(regexp_replace(a.description, '[^0-9]', '', 'g'), '')::integer
            from character_facts f
            join data.data_tbl_achievement a on a.id between 3032 and 3039 and a.enable = 1
            join data.data_tbl_achievement_require r on r.aid = a.id
        ),
        single_requirement_facts as (
            select rf.*
            from raw_facts rf
            where rf.progress is not null
              and rf.target is not null
              and rf.target > 0
              and (select count(*) from data.data_tbl_achievement_require all_req
                   where all_req.aid = rf.achievement_id) = 1
        )
        select s.achievement_id, s.requirement_id,
               greatest(s.progress, 0)::integer as progress,
               greatest(s.target, 1)::integer as target,
               a.name::text as achievement_name
        from single_requirement_facts s
        join data.data_tbl_achievement a on a.id = s.achievement_id
        order by s.achievement_id
    loop
        insert into player.character_achievements (
            character_id, achievement_id, progress, target,
            is_completed, is_claimed, completed_at, claimed_at
        )
        values (
            p_character_id, candidate.achievement_id, candidate.progress, candidate.target,
            candidate.progress >= candidate.target, false,
            case when candidate.progress >= candidate.target then now() else null end,
            null
        )
        on conflict (character_id, achievement_id) do update set
            progress = greatest(player.character_achievements.progress, excluded.progress),
            target = excluded.target,
            is_completed = player.character_achievements.is_completed
                or greatest(player.character_achievements.progress, excluded.progress) >= excluded.target,
            completed_at = coalesce(
                player.character_achievements.completed_at,
                case when greatest(player.character_achievements.progress, excluded.progress) >= excluded.target
                     then now() else null end
            )
        where not player.character_achievements.is_completed
        returning * into persisted;

        if found then
            insert into player.character_achievement_requirements (
                character_id, achievement_id, requirement_id, progress, target, is_completed, completed_at
            )
            values (
                p_character_id, candidate.achievement_id, candidate.requirement_id,
                candidate.progress, candidate.target, candidate.progress >= candidate.target,
                case when candidate.progress >= candidate.target then now() else null end
            )
            on conflict (character_id, requirement_id) do update set
                progress = greatest(player.character_achievement_requirements.progress, excluded.progress),
                target = excluded.target,
                is_completed = player.character_achievement_requirements.is_completed or excluded.is_completed,
                completed_at = coalesce(player.character_achievement_requirements.completed_at, excluded.completed_at);

            if persisted.is_completed then
                unlocked_achievement_id := candidate.achievement_id;
                unlocked_achievement_name := candidate.achievement_name;
                return next;
            end if;
        end if;
    end loop;
end;
$function$;

revoke all on function player.backfill_character_achievements(bigint) from public, anon, authenticated;
grant execute on function player.backfill_character_achievements(bigint) to service_role;
