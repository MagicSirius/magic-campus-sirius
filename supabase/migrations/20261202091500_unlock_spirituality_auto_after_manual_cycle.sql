-- Unlock automatic cultivation only after the manual NPC 929 loop
-- reaches all ten rounds. A cancelled or abandoned loop never qualifies.
create or replace function player.unlock_spirituality_auto_after_manual_cycle()
returns trigger
language plpgsql
security definer
set search_path = ''
as $function$
begin
    if new.loop_id = 7
       and new.ft >= 10
       and new.active = false
       and (tg_op = 'INSERT' or old.active = true or old.ft < 10) then
        insert into player.character_spirituality_auto (
            character_id, manually_unlocked_at, updated_at
        )
        values (new.character_id, now(), now())
        on conflict (character_id) do update
            set manually_unlocked_at = coalesce(
                    player.character_spirituality_auto.manually_unlocked_at,
                    excluded.manually_unlocked_at
                ),
                updated_at = now();
    end if;
    return new;
end;
$function$;

drop trigger if exists trg_unlock_spirituality_auto_after_manual_cycle
    on player.character_quest_loops;

create trigger trg_unlock_spirituality_auto_after_manual_cycle
after insert or update of ft, active on player.character_quest_loops
for each row
execute function player.unlock_spirituality_auto_after_manual_cycle();

grant execute on function player.unlock_spirituality_auto_after_manual_cycle()
    to service_role;
