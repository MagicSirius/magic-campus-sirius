-- Atomically starts one 15-minute automatic Divine Cultivation session.
-- The wallet debit touches only player.characters.money (Pratas), never
-- money_bind (Papel de Prata). The São Paulo calendar day controls the quota.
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

    select a.manually_unlocked_at, a.last_used_day, a.session_status, a.session_ends_at
      into v_unlocked_at, v_last_used_day, v_session_status, v_session_ends_at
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
           updated_at = v_now
     where character_id = p_character_id;

    return query select 'started'::text, v_now + interval '15 minutes', v_money;
end;
$function$;

revoke all on function player.start_spirituality_auto(bigint) from public, anon, authenticated;
grant execute on function player.start_spirituality_auto(bigint) to service_role;
