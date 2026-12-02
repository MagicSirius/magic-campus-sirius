-- Finalize an expired automatic cultivation session exactly once.
-- The Go reward builder supplies the ten stage snapshots from the original
-- quest templates; this function only accepts a complete 10-stage batch.
create or replace function player.claim_spirituality_auto_rewards(
    p_character_id bigint,
    p_stage_rewards jsonb
)
returns table (
    result text,
    rewards jsonb
)
language plpgsql
security definer
set search_path = ''
as $function$
declare
    v_session player.character_spirituality_auto%rowtype;
begin
    if p_stage_rewards is null
       or jsonb_typeof(p_stage_rewards) <> 'array'
       or jsonb_array_length(p_stage_rewards) <> 10 then
        return query select 'invalid_reward_batch'::text, null::jsonb;
        return;
    end if;

    select a.*
      into v_session
      from player.character_spirituality_auto a
     where a.character_id = p_character_id
     for update;

    if not found then
        return query select 'session_not_found'::text, null::jsonb;
        return;
    end if;

    if v_session.session_status = 'completed'
       and v_session.reward_claimed_at is not null then
        return query select 'already_claimed'::text, null::jsonb;
        return;
    end if;

    if v_session.session_status <> 'running'
       or v_session.session_ends_at is null
       or v_session.session_ends_at > now() then
        return query select 'session_not_finished'::text, null::jsonb;
        return;
    end if;

    update player.character_spirituality_auto
       set session_status = 'completed',
           completed_stages = 10,
           pending_rewards = p_stage_rewards,
           reward_claimed_at = now(),
           updated_at = now()
     where character_id = p_character_id;

    return query select 'claimed'::text, p_stage_rewards;
end;
$function$;

revoke all on function player.claim_spirituality_auto_rewards(bigint, jsonb)
    from public, anon, authenticated;
grant execute on function player.claim_spirituality_auto_rewards(bigint, jsonb)
    to service_role;
