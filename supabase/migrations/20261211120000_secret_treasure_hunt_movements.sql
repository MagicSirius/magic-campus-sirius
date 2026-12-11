create table if not exists player.secret_treasure_hunt_movements (
    roll_id text primary key,
    period_id bigint not null
        references player.secret_treasure_hunt_periods(id)
        on delete restrict,
    character_id bigint not null
        references player.characters(id)
        on delete restrict,
    origin integer not null,
    destination integer not null,
    steps integer not null,
    score integer not null,
    settled_at timestamptz not null default now(),

    check (roll_id ~ '^[0-9a-f]{32}$'),
    check (origin between 1 and 102),
    check (destination between 2 and 103),
    check (steps between 1 and 6),
    check (destination = least(origin + steps, 103)),
    check (score = destination - origin),
    check (score between 1 and 6)
);

create index if not exists sth_movements_period_character_idx
    on player.secret_treasure_hunt_movements(
        period_id, character_id
    );

alter table player.secret_treasure_hunt_movements
    enable row level security;

revoke all on player.secret_treasure_hunt_movements
    from public, anon, authenticated;

grant select, insert
    on player.secret_treasure_hunt_movements
    to service_role;

create policy sth_movements_service
    on player.secret_treasure_hunt_movements
    for all to service_role
    using (true)
    with check (true);
