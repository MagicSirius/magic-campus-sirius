-- Remove the earlier one-step claim API. It could mark rewards as
-- claimed before inventory delivery; only reserve + confirm is supported now.
drop function if exists player.claim_spirituality_auto_rewards(bigint, jsonb);

-- Do not allow a session to be started again while a completed reward batch
-- is awaiting delivery confirmation.
create or replace function player.start_spirituality_auto(p_character_id bigint)
returns table (
    result text,
    ends_at timestamptz,
    remaining_pratas bigint
)
language plpgsql
security definer
set search_path = ''
as $function$
declare
    v_vip_type integer;
    v_vip_expires_at timestamptz;
    v_money bigint;
    v_unlocked_at timestamptz;
    v_last_used_day date;
    v_session_status text;
    v_session_ends_at timestamptz;
    v_claimed_at timestamptz;
    v_today date := (now() at time zone 'America/Sao_Paulo')::date;
    v_now timestamptz := now();
begin
    select c.vip_type, c.vip_expires_at, c.money
      into v_vip_type, v_vip_expires_at, v_money
      from player.characters c
     where c.id = p_character_id
     for update;

    if not found then
        return query select 'character_not_found'::text, null::timestamptz, null::bigint;
        return;
    end if;

    if coalesce(v_vip_type, 0) < 3
       or coalesce(v_vip_type, 0) > 9
       or (v_vip_expires_at is not null and v_vip_expires_at <= v_now) then
        return query select 'vip_required'::text, null::timestamptz, v_money;
        return;
    end if;

    select a.manually_unlocked_at, a.last_used_day, a.session_status,
           a.session_ends_at, a.reward_claimed_at
      into v_unlocked_at, v_last_used_day, v_session_status,
           v_session_ends_at, v_claimed_at
      from player.character_spirituality_auto a
     where a.character_id = p_character_id
     for update;

    if not found or v_unlocked_at is null then
        return query select 'manual_cycle_required'::text, null::timestamptz, v_money;
        return;
    end if;

    if v_session_status = 'running' and v_session_ends_at > v_now then
        return query select 'already_running'::text, v_session_ends_at, v_money;
        return;
    end if;

    if v_session_status = 'completed' and v_claimed_at is null then
        return query select 'reward_delivery_pending'::text, null::timestamptz, v_money;
        return;
    end if;

    if v_last_used_day = v_today then
        return query select 'daily_limit_reached'::text, null::timestamptz, v_money;
        return;
    end if;

    if coalesce(v_money, 0) < 200000 then
        return query select 'insufficient_pratas'::text, null::timestamptz, v_money;
        return;
    end if;

    update player.characters
       set money = money - 200000
     where id = p_character_id
     returning money into v_money;

    update player.character_spirituality_auto
       set last_used_day = v_today,
           session_started_at = v_now,
           session_ends_at = v_now + interval '15 minutes',
           session_status = 'running',
           completed_stages = 0,
           pending_rewards = '[]'::jsonb,
           reward_claimed_at = null,
           reward_claim_token = null,
           reward_claim_started_at = null,
           updated_at = v_now
     where character_id = p_character_id;

    return query select 'started'::text, v_now + interval '15 minutes', v_money;
end;
$function$;

revoke all on function player.start_spirituality_auto(bigint) from public, anon, authenticated;
grant execute on function player.start_spirituality_auto(bigint) to service_role;
