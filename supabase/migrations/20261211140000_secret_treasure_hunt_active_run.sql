-- Impede duas partidas simultâneas do mesmo personagem
-- na mesma edição do evento.

create unique index if not exists
    sth_runs_one_active_character_idx
on player.secret_treasure_hunt_runs (
    period_id,
    character_id
)
where status = 'started';
