alter table player.secret_treasure_hunt_movements
    add column if not exists run_id bigint
        references player.secret_treasure_hunt_runs(id)
        on delete restrict;

create index if not exists sth_movements_run_idx
    on player.secret_treasure_hunt_movements(run_id);

create index if not exists sth_runs_active_character_idx
    on player.secret_treasure_hunt_runs(
        period_id,
        character_id,
        started_at
    )
    where status = 'started';
