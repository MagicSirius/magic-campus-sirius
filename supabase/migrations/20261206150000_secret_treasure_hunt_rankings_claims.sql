-- Secret Treasure Hunt persistence foundation.
-- This migration deliberately does not enable gameplay or infer scoring rules.
-- Ranking rows are immutable snapshots produced only after an authoritative
-- server-side finalization implementation is available.

create table if not exists player.secret_treasure_hunt_periods (
    id bigint generated always as identity primary key,
    period_key text not null unique,
    starts_at timestamptz not null,
    ends_at timestamptz not null,
    status text not null default 'draft'
        check (status in ('draft', 'open', 'closed', 'finalized')),
    finalized_at timestamptz,
    created_at timestamptz not null default now(),
    check (ends_at > starts_at),
    check (
        (status = 'finalized' and finalized_at is not null)
        or (status <> 'finalized' and finalized_at is null)
    )
);

create table if not exists player.secret_treasure_hunt_runs (
    id bigint generated always as identity primary key,
    run_key uuid not null unique default gen_random_uuid(),
    period_id bigint not null
        references player.secret_treasure_hunt_periods(id) on delete restrict,
    character_id bigint not null
        references player.characters(id) on delete restrict,
    started_at timestamptz not null,
    completed_at timestamptz,
    elapsed_seconds integer,
    score bigint,
    status text not null default 'started'
        check (status in ('started', 'completed', 'abandoned')),
    created_at timestamptz not null default now(),
    check (score is null or score >= 0),
    check (elapsed_seconds is null or elapsed_seconds > 0),
    check (
        (status = 'completed' and completed_at is not null
            and elapsed_seconds is not null and score is not null)
        or (status <> 'completed' and completed_at is null)
    )
);

create index if not exists secret_treasure_hunt_runs_period_character_idx
    on player.secret_treasure_hunt_runs(period_id, character_id, started_at desc);

create table if not exists player.secret_treasure_hunt_rankings (
    id bigint generated always as identity primary key,
    period_id bigint not null
        references player.secret_treasure_hunt_periods(id) on delete restrict,
    ranking_type text not null
        check (ranking_type in ('score', 'speed')),
    rank_position integer not null check (rank_position > 0),
    character_id bigint not null
        references player.characters(id) on delete restrict,
    character_name text not null,
    score bigint,
    time_seconds integer,
    source_run_id bigint not null
        references player.secret_treasure_hunt_runs(id) on delete restrict,
    created_at timestamptz not null default now(),
    check (
        (ranking_type = 'score' and score is not null and score >= 0 and time_seconds is null)
        or (ranking_type = 'speed' and time_seconds is not null and time_seconds > 0 and score is null)
    ),
    unique (period_id, ranking_type, rank_position),
    unique (period_id, ranking_type, character_id),
    unique (source_run_id, ranking_type)
);

create table if not exists player.secret_treasure_hunt_reward_claims (
    id bigint generated always as identity primary key,
    period_id bigint not null
        references player.secret_treasure_hunt_periods(id) on delete restrict,
    ranking_type text not null
        check (ranking_type in ('score', 'speed')),
    character_id bigint not null
        references player.characters(id) on delete restrict,
    rank_position integer not null check (rank_position > 0),
    reward_item_id integer not null
        check (reward_item_id between 5290 and 5297),
    status text not null default 'pending'
        check (status in ('pending', 'granted')),
    claim_key uuid not null unique default gen_random_uuid(),
    granted_at timestamptz,
    created_at timestamptz not null default now(),
    check (
        (status = 'granted' and granted_at is not null)
        or (status = 'pending' and granted_at is null)
    ),
    unique (period_id, ranking_type, character_id)
);

create index if not exists secret_treasure_hunt_claims_pending_idx
    on player.secret_treasure_hunt_reward_claims(status, created_at)
    where status = 'pending';

alter table player.secret_treasure_hunt_periods enable row level security;
alter table player.secret_treasure_hunt_runs enable row level security;
alter table player.secret_treasure_hunt_rankings enable row level security;
alter table player.secret_treasure_hunt_reward_claims enable row level security;

revoke all on player.secret_treasure_hunt_periods,
    player.secret_treasure_hunt_runs,
    player.secret_treasure_hunt_rankings,
    player.secret_treasure_hunt_reward_claims
    from public, anon, authenticated;

grant select, insert, update, delete on player.secret_treasure_hunt_periods,
    player.secret_treasure_hunt_runs,
    player.secret_treasure_hunt_rankings,
    player.secret_treasure_hunt_reward_claims to service_role;

grant usage, select on sequence
    player.secret_treasure_hunt_periods_id_seq,
    player.secret_treasure_hunt_runs_id_seq,
    player.secret_treasure_hunt_rankings_id_seq,
    player.secret_treasure_hunt_reward_claims_id_seq to service_role;

create policy secret_treasure_hunt_periods_service
    on player.secret_treasure_hunt_periods for all to service_role
    using (true) with check (true);
create policy secret_treasure_hunt_runs_service
    on player.secret_treasure_hunt_runs for all to service_role
    using (true) with check (true);
create policy secret_treasure_hunt_rankings_service
    on player.secret_treasure_hunt_rankings for all to service_role
    using (true) with check (true);
create policy secret_treasure_hunt_claims_service
    on player.secret_treasure_hunt_reward_claims for all to service_role
    using (true) with check (true);

comment on table player.secret_treasure_hunt_periods is
    'Secret Treasure Hunt event periods; schedule must be populated from authoritative event configuration.';
comment on table player.secret_treasure_hunt_runs is
    'Server-owned run records. Score and elapsed time are written only by verified finalization logic.';
comment on table player.secret_treasure_hunt_rankings is
    'Immutable per-period score/speed leaderboard snapshots for Flash fields rank/name/score and rank/name/time.';
comment on table player.secret_treasure_hunt_reward_claims is
    'Idempotent claim ledger for ranking rewards 5290-5297; inventory delivery must be integrated transactionally before marking granted.';
