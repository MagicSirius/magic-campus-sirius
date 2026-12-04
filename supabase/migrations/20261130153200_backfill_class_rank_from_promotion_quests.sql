-- Recover class rank from the original type-1 promotion quest chains.
-- TBL_QUEST's class advancement missions are not type=3: each rank is
-- completed by a class-specific 3-1 quest and shared 3-2 / 3-3 quests.
with completed as (
    select character_id, quest_id
    from player.quest_history
    union
    select character_id, quest_id
    from player.character_quests
    where status = 1
),
facts as (
    select
        c.id as character_id,
        c.class_id,
        coalesce(bool_or(q.quest_id = case c.class_id
            when 1 then 686 when 2 then 687 when 3 then 688
            when 4 then 690 when 5 then 689 when 6 then 691
            else -1 end), false) as stage1,
        coalesce(bool_or(q.quest_id = case c.class_id
            when 1 then 143 when 2 then 287 when 3 then 639
            when 4 then 640 when 5 then 643 when 6 then 644
            else -1 end), false) as stage2_specific,
        coalesce(bool_or(q.quest_id = 645), false) as stage2_shared_a,
        coalesce(bool_or(q.quest_id = 677), false) as stage2_shared_b,
        coalesce(bool_or(q.quest_id = case c.class_id
            when 1 then 2464 when 2 then 2465 when 3 then 2466
            when 4 then 2467 when 5 then 2468 when 6 then 2469
            else -1 end), false) as stage3_specific,
        coalesce(bool_or(q.quest_id = 2470), false) as stage3_shared_a,
        coalesce(bool_or(q.quest_id = 2471), false) as stage3_shared_b
    from player.characters c
    left join completed q on q.character_id = c.id
    group by c.id, c.class_id
),
derived as (
    select character_id,
        case
            when stage3_specific and stage3_shared_a and stage3_shared_b then 3
            when stage2_specific and stage2_shared_a and stage2_shared_b then 2
            when stage1 then 1
            else 0
        end as recovered_rank
    from facts
)
update player.character_progression cp
set class_rank = greatest(cp.class_rank, d.recovered_rank)
from derived d
where cp.character_id = d.character_id
  and d.recovered_rank > cp.class_rank;
