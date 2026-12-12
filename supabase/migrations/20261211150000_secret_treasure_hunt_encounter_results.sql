create table if not exists player.secret_treasure_hunt_encounter_results (
    battle_id uuid primary key,
    roll_id text not null unique
        check (roll_id ~ '^[0-9a-f]{32}$'),
    character_id bigint not null
        references player.characters(id),
    encounter_type integer not null
        check (encounter_type between 7 and 10),
    victory boolean not null,
    recorded_at timestamptz not null default now(),
    processed_at timestamptz,
    check (
        processed_at is null
        or processed_at >= recorded_at
    )
);

create index if not exists sth_encounter_pending_idx
on player.secret_treasure_hunt_encounter_results(recorded_at)
where processed_at is null;

alter table player.secret_treasure_hunt_encounter_results
enable row level security;

revoke all on player.secret_treasure_hunt_encounter_results
from public, anon, authenticated;

grant select, insert, update
on player.secret_treasure_hunt_encounter_results
to service_role;

create policy sth_encounter_service_access
on player.secret_treasure_hunt_encounter_results
for all to service_role
using (true)
with check (true);
