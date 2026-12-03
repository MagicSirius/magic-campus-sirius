-- Recover Expert (rank 4) and Master (rank 5) from the original type-1
-- profession promotion chains. This is additive: never lower an existing rank.
with completed as (
    select character_id, quest_id from player.quest_history
    union
    select character_id, quest_id
    from player.character_quests
    where status = 1
),
facts as (
    select
        c.id as character_id,
        coalesce(bool_or(q.quest_id = case c.class_id
            when 1 then 4038 when 2 then 4039 when 3 then 4040
            when 4 then 4041 when 5 then 4042 when 6 then 4043
            else -1 end), false) as expert_specific,
        coalesce(bool_or(q.quest_id = 4044), false) as expert_shared_a,
        coalesce(bool_or(q.quest_id = 4045), false) as expert_shared_b,
        coalesce(bool_or(q.quest_id = case c.class_id
            when 1 then 5407 when 2 then 5408 when 3 then 5409
            when 4 then 5410 when 5 then 5411 when 6 then 5412
            else -1 end), false) as master_specific,
        coalesce(bool_or(q.quest_id = 5413), false) as master_shared_a,
        coalesce(bool_or(q.quest_id = 5414), false) as master_shared_b
    from player.characters c
    left join completed q on q.character_id = c.id
    group by c.id, c.class_id
),
derived as (
    select character_id,
        case
            when master_specific and master_shared_a and master_shared_b then 5
            when expert_specific and expert_shared_a and expert_shared_b then 4
            else 0
        end as recovered_rank
    from facts
)
update player.character_progression cp
set class_rank = greatest(cp.class_rank, d.recovered_rank)
from derived d
where cp.character_id = d.character_id
  and d.recovered_rank > cp.class_rank;
