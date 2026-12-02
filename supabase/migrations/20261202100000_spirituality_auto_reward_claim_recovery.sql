-- Recoverable reward-claim protocol for automatic Spirituality.
-- Reservation and delivery confirmation are separate so a server crash
-- cannot permanently mark a reward batch as delivered before inventory work.
alter table player.character_spirituality_auto
    add column if not exists reward_claim_token uuid,
    add column if not exists reward_claim_started_at timestamptz;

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

    select a.*
      into v_session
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

    if v_session.reward_claim_token is not null
       and v_session.reward_claim_started_at > now() - interval '2 minutes'
       and v_session.reward_claim_token <> p_claim_token then
        return query select 'claim_in_progress'::text, null::jsonb, null::uuid;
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

create or replace function player.confirm_spirituality_auto_rewards(
    p_character_id bigint,
    p_claim_token uuid
)
returns text
language plpgsql
security definer
set search_path = ''
as $function$
declare
    v_updated integer;
begin
    update player.character_spirituality_auto
       set reward_claimed_at = now(),
           reward_claim_started_at = null,
           updated_at = now()
     where character_id = p_character_id
       and session_status = 'completed'
       and reward_claim_token = p_claim_token
       and reward_claimed_at is null;

    get diagnostics v_updated = row_count;
    if v_updated = 1 then
        return 'delivered';
    end if;

    if exists (
        select 1 from player.character_spirituality_auto
         where character_id = p_character_id
           and reward_claim_token = p_claim_token
           and reward_claimed_at is not null
    ) then
        return 'already_delivered';
    end if;

    return 'claim_not_found';
end;
$function$;

revoke all on function player.reserve_spirituality_auto_rewards(bigint, jsonb, uuid)
    from public, anon, authenticated;
revoke all on function player.confirm_spirituality_auto_rewards(bigint, uuid)
    from public, anon, authenticated;
grant execute on function player.reserve_spirituality_auto_rewards(bigint, jsonb, uuid)
    to service_role;
grant execute on function player.confirm_spirituality_auto_rewards(bigint, uuid)
    to service_role;
