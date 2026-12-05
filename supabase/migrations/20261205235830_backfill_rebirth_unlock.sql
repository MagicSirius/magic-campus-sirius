-- Preserve existing merit and level; recover only the initial unlock.
with completed as (
    select character_id from player.quest_history where quest_id = 1946
    union
    select character_id from player.character_quests where quest_id = 1946 and status = 1
)
update player.character_progression cp
set rebirth_exp = greatest(cp.rebirth_exp, 1),
    rebirth_level = greatest(cp.rebirth_level, 1)
from completed c
where cp.character_id = c.character_id
  and (cp.rebirth_exp < 1 or cp.rebirth_level < 1);
