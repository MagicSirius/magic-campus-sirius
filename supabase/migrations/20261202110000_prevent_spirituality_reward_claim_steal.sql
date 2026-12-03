-- Never let a second worker steal an in-flight reward claim after a timeout.
-- Delivery may take longer than two minutes; a different token must not
-- become eligible while the first worker could still be writing inventory.
create or replace function player.reserve_spirituality_auto_rewards(
    p_character_id bigint,
    p_stage_rewards jsonb,
    p_claim_token uuid
)
returns table (
    result text,
    reserved_rewards jsonb,
    claim_token uuid
)
language plpgsql
security definer
set search_path = ''
as $function$
declare
    v_session player.character_spirituality_auto%rowtype;
begin
    if p_claim_token is null
       or p_stage_rewards is null
       or jsonb_typeof(p_stage_rewards) <> 'array'
       or jsonb_array_length(p_stage_rewards) <> 10 then
        return query select 'invalid_reward_batch'::text, null::jsonb, null::uuid;
        return;
    end if;

    select a.* into v_session
      from player.character_spirituality_auto a
     where a.character_id = p_character_id
     for update;

    if not found then
        return query select 'session_not_found'::text, null::jsonb, null::uuid;
        return;
    end if;

    if v_session.reward_claimed_at is not null then
        return query select 'already_delivered'::text, null::jsonb, null::uuid;
        return;
    end if;

    if v_session.session_status <> 'running'
       or v_session.session_ends_at is null
       or v_session.session_ends_at > now() then
        return query select 'session_not_finished'::text, null::jsonb, null::uuid;
        return;
    end if;

    if v_session.reward_claim_token is not null then
        if v_session.reward_claim_token <> p_claim_token then
            return query select 'claim_reserved_for_recovery'::text,
                v_session.pending_rewards, v_session.reward_claim_token;
            return;
        end if;

        -- Idempotent retry by the original worker/recovery process.
        return query select 'reserved'::text,
            v_session.pending_rewards, v_session.reward_claim_token;
        return;
    end if;

    update player.character_spirituality_auto
       set session_status = 'completed',
           completed_stages = 10,
           pending_rewards = p_stage_rewards,
           reward_claim_token = p_claim_token,
           reward_claim_started_at = now(),
           updated_at = now()
     where character_id = p_character_id;

    return query select 'reserved'::text, p_stage_rewards, p_claim_token;
end;
$function$;

revoke all on function player.reserve_spirituality_auto_rewards(bigint, jsonb, uuid)
    from public, anon, authenticated;
grant execute on function player.reserve_spirituality_auto_rewards(bigint, jsonb, uuid)
    to service_role;
