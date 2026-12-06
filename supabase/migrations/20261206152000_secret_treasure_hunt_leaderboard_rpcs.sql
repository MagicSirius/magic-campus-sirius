-- Read-only leaderboard RPCs. They expose only finalized snapshots;
-- they do not calculate scores, select winners, or open event participation.
create or replace function player.get_secret_treasure_hunt_score_rank()
returns jsonb
language sql
stable
security definer
set search_path = pg_catalog, player
as $$
    select coalesce(
        jsonb_agg(
            jsonb_build_object(
                'rank', r.rank_position,
                'name', r.character_name,
                'score', r.score
            )
            order by r.rank_position
        ),
        '[]'::jsonb
    )
    from player.secret_treasure_hunt_rankings r
    join player.secret_treasure_hunt_periods p on p.id = r.period_id
    where r.ranking_type = 'score'
      and p.status = 'finalized'
      and p.finalized_at is not null
      and p.finalized_at = (
          select max(p2.finalized_at)
          from player.secret_treasure_hunt_periods p2
          where p2.status = 'finalized'
      );
$$;

create or replace function player.get_secret_treasure_hunt_speed_rank()
returns jsonb
language sql
stable
security definer
set search_path = pg_catalog, player
as $$
    select coalesce(
        jsonb_agg(
            jsonb_build_object(
                'rank', r.rank_position,
                'name', r.character_name,
                'time', r.time_seconds
            )
            order by r.rank_position
        ),
        '[]'::jsonb
    )
    from player.secret_treasure_hunt_rankings r
    join player.secret_treasure_hunt_periods p on p.id = r.period_id
    where r.ranking_type = 'speed'
      and p.status = 'finalized'
      and p.finalized_at is not null
      and p.finalized_at = (
          select max(p2.finalized_at)
          from player.secret_treasure_hunt_periods p2
          where p2.status = 'finalized'
      );
$$;

revoke all on function player.get_secret_treasure_hunt_score_rank() from public, anon, authenticated;
revoke all on function player.get_secret_treasure_hunt_speed_rank() from public, anon, authenticated;
grant execute on function player.get_secret_treasure_hunt_score_rank() to service_role;
grant execute on function player.get_secret_treasure_hunt_speed_rank() to service_role;

comment on function player.get_secret_treasure_hunt_score_rank() is
    'Returns the latest finalized Secret Treasure Hunt score leaderboard in Flash rank/name/score shape.';
comment on function player.get_secret_treasure_hunt_speed_rank() is
    'Returns the latest finalized Secret Treasure Hunt speed leaderboard in Flash rank/name/time shape; time is seconds.';
