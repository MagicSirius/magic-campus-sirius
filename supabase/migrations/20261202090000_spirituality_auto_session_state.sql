-- Persistent state for the NPC 929 automatic Divine Cultivation feature.
-- Unlocking is granted by the server only after the character completes one
-- full manual 10-stage loop (lid 7). Daily quota uses America/Sao_Paulo.
create table if not exists player.character_spirituality_auto (
    character_id bigint primary key references player.characters(id) on delete cascade,
    manually_unlocked_at timestamptz,
    last_used_day date,
    session_started_at timestamptz,
    session_ends_at timestamptz,
    session_status text not null default 'idle'
        check (session_status in ('idle', 'running', 'completed', 'failed')),
    completed_stages smallint not null default 0
        check (completed_stages between 0 and 10),
    -- Snapshot of the ten original stage rewards; the server validates and
    -- applies this payload once, only after the 15-minute session expires.
    pending_rewards jsonb not null default '[]'::jsonb
        check (jsonb_typeof(pending_rewards) = 'array'),
    reward_claimed_at timestamptz,
    updated_at timestamptz not null default now(),
    constraint spirituality_auto_session_dates_check check (
        (session_started_at is null and session_ends_at is null)
        or
        (session_started_at is not null and session_ends_at is not null
         and session_ends_at > session_started_at)
    ),
    constraint spirituality_auto_claim_state_check check (
        reward_claimed_at is null or session_status = 'completed'
    )
);

create index if not exists character_spirituality_auto_running_idx
    on player.character_spirituality_auto (session_ends_at)
    where session_status = 'running';

comment on table player.character_spirituality_auto is
    'NPC 929 automatic Divine Cultivation: permanent manual unlock, one session per Sao Paulo calendar day, 15-minute timer and one-time batch reward claim.';

grant select, insert, update, delete, references, trigger
    on table player.character_spirituality_auto to service_role;
