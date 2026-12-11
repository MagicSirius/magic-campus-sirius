package postgres

import (
	"context"
	"fmt"
	"time"

	"mcgame-server/internal/application/treasurehunt"
)

func (r *StatFeatureRepository) recordTreasureHuntMovement(
	ctx context.Context,
	charID int64,
	roll *treasurehunt.PendingRoll,
	state *treasurehunt.State,
) error {
	if roll == nil || roll.PeriodKey == "" {
		return nil
	}

	points, err := treasurehunt.SettledMovementScore(
		roll, state,
	)
	if err != nil {
		return err
	}

	if points == 0 {
		return nil
	}

	if roll.RunID <= 0 {
		return fmt.Errorf("treasure hunt: missing run id")
	}

	if !IsInTransaction(ctx) {
		return fmt.Errorf("treasure hunt: missing transaction")
	}

	var periodID int64

	err = queryRow(ctx, r.db.pool, `
        select id
        from player.secret_treasure_hunt_periods
        where period_key = $1
          and status = 'open'
        for share
    `, roll.PeriodKey).Scan(&periodID)

	if err != nil {
		return err
	}

	var runID int64

	err = queryRow(ctx, r.db.pool, `
        select id
        from player.secret_treasure_hunt_runs
        where id = $1
          and period_id = $2
          and character_id = $3
          and status = 'started'
        for update
    `, roll.RunID, periodID, charID).Scan(&runID)

	if err != nil {
		return err
	}

	_, err = exec(ctx, r.db.pool, `
        insert into player.secret_treasure_hunt_movements
            (roll_id, period_id, character_id,
             origin, destination, steps, score, run_id)
        values ($1,$2,$3,$4,$5,$6,$7,$8)
    `, roll.ID, periodID, charID,
		roll.Origin, roll.Destination,
		roll.Steps, points, runID)

	if err != nil {
		return err
	}

	finished := state.AtGridNum == treasurehunt.BoardCellCount &&
		state.CompletionID == roll.ID

	if finished {
		completedAt := time.Now().UTC()

		tag, err := exec(ctx, r.db.pool, `
            update player.secret_treasure_hunt_runs
            set score = coalesce(score, 0) + $2,
                completed_at = $3,
                elapsed_seconds = greatest(
                    1,
                    ceil(extract(epoch from
                        ($3::timestamptz - started_at)))
                )::integer,
                status = 'completed'
            where id = $1
              and status = 'started'
              and started_at <= $3
        `, runID, points, completedAt)

		if err != nil {
			return err
		}

		if tag.RowsAffected() != 1 {
			return fmt.Errorf("treasure hunt: completion failed")
		}

		return nil
	}

	tag, err := exec(ctx, r.db.pool, `
        update player.secret_treasure_hunt_runs
        set score = coalesce(score, 0) + $2
        where id = $1
          and status = 'started'
    `, runID, points)

	if err != nil {
		return err
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("treasure hunt: score update failed")
	}

	return nil
}
