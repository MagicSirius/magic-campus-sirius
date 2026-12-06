-- Read-only eligibility lookup for NPC 2351 reward dialogue.
-- It only recognizes ranks in the latest finalized period; it never reserves
-- a claim or grants inventory items.
create or replace function player.get_secret_treasure_hunt_reward_eligibility(
    p_character_id bigint,
    p_ranking_type text
)
returns jsonb
language plpgsql
stable
security definer
set search_path = pg_catalog, player
as $$
declare
    v_period_id bigint;
    v_rank integer;
    v_package_id integer;
    v_claim_status text;
begin
    if p_character_id is null or p_character_id <= 0 then
        raise exception 'invalid_character_id';
    end if;
    if p_ranking_type is null or p_ranking_type not in ('score', 'speed') then
        raise exception 'invalid_ranking_type';
    end if;

    select p.id
      into v_period_id
      from player.secret_treasure_hunt_periods p
     where p.status = 'finalized'
       and p.finalized_at is not null
     order by p.finalized_at desc, p.id desc
     limit 1;

    if v_period_id is null then
        return jsonb_build_object(
            'eligible', false,
            'claimed', false,
            'reason', 'no_finalized_period'
        );
    end if;

    select r.rank_position
      into v_rank
      from player.secret_treasure_hunt_rankings r
     where r.period_id = v_period_id
       and r.ranking_type = p_ranking_type
       and r.character_id = p_character_id;

    if v_rank is null or v_rank > 10 then
        return jsonb_build_object(
            'eligible', false,
            'claimed', false,
            'reason', 'not_ranked',
            'period_id', v_period_id
        );
    end if;

    if p_ranking_type = 'score' then
        v_package_id := case v_rank
            when 1 then 5290
            when 2 then 5291
            when 3 then 5292
            else 5293
        end;
    else
        v_package_id := case v_rank
            when 1 then 5294
            when 2 then 5295
            when 3 then 5296
            else 5297
        end;
    end if;

    select c.status
      into v_claim_status
      from player.secret_treasure_hunt_reward_claims c
     where c.period_id = v_period_id
       and c.ranking_type = p_ranking_type
       and c.character_id = p_character_id;

    return jsonb_build_object(
        'eligible', v_claim_status is null,
        'claimed', v_claim_status = 'granted',
        'claim_status', v_claim_status,
        'reason', case
            when v_claim_status = 'granted' then 'already_claimed'
            when v_claim_status = 'pending' then 'claim_in_progress'
            else 'eligible'
        end,
        'period_id', v_period_id,
        'rank', v_rank,
        'ranking_type', p_ranking_type,
        'package_id', v_package_id
    );
end;
$$;

revoke all on function player.get_secret_treasure_hunt_reward_eligibility(bigint, text) from public, anon, authenticated;
grant execute on function player.get_secret_treasure_hunt_reward_eligibility(bigint, text) to service_role;

comment on function player.get_secret_treasure_hunt_reward_eligibility(bigint, text) is
    'Read-only NPC 2351 eligibility lookup for score/speed rewards in the latest finalized period. Does not reserve claims or grant items.';
