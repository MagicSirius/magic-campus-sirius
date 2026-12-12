package postgres

import (
	"context"
	"errors"
	"fmt"
	"mcgame-server/internal/application/treasurehunt"
)

func (r *StatFeatureRepository) RecordTreasureHuntEncounterResult(
	ctx context.Context,
	charID int64,
	rollID string,
	battleID string,
	encounterType int,
	victory bool,
) error {
	if charID <= 0 || rollID == "" || battleID == "" ||
		encounterType < 7 || encounterType > 10 {
		return fmt.Errorf("treasure hunt: invalid encounter result")
	}

	return r.db.RunInCharacterTransaction(
		ctx, charID,
		func(txCtx context.Context) error {
			_, err := exec(txCtx, r.db.pool, `
                insert into player.secret_treasure_hunt_encounter_results
                    (battle_id, roll_id, character_id,
                     encounter_type, victory)
                values ($1::uuid, $2, $3, $4, $5)
                on conflict do nothing
            `, battleID, rollID, charID, encounterType, victory)

			if err != nil {
				return err
			}

			var matches bool

			err = queryRow(txCtx, r.db.pool, `
                select exists (
                    select 1
                    from player.secret_treasure_hunt_encounter_results
                    where battle_id = $1::uuid
                      and roll_id = $2
                      and character_id = $3
                      and encounter_type = $4
                      and victory = $5
                )
            `, battleID, rollID, charID, encounterType, victory).Scan(&matches)

			if err != nil {
				return err
			}

			if !matches {
				return fmt.Errorf("treasure hunt: conflicting encounter result")
			}

			return nil
		},
	)
}

func (r *StatFeatureRepository) ProcessTreasureHuntEncounterResult(
	ctx context.Context,
	charID int64,
	battleID string,
) error {
	if charID <= 0 || battleID == "" {
		return fmt.Errorf("treasure hunt: invalid encounter identity")
	}

	_, err := r.MutateTreasureHuntCompletion(
		ctx, charID,
		func(txCtx context.Context, state *treasurehunt.State) error {
			var rollID string
			var encounterType int
			var victory, processed bool

			err := queryRow(txCtx, r.db.pool, `
                select roll_id, encounter_type, victory,
                       processed_at is not null
                from player.secret_treasure_hunt_encounter_results
                where battle_id = $1::uuid
                  and character_id = $2
                for update
            `, battleID, charID).Scan(
				&rollID, &encounterType, &victory, &processed,
			)

			if err != nil {
				return err
			}

			if processed {
				return nil
			}

			roll := state.PendingRoll

			if roll == nil ||
				roll.ID != rollID ||
				roll.BattleID != battleID {
				return fmt.Errorf("treasure hunt: encounter identity mismatch")
			}

			event, err := state.CellEventID(roll.Destination)
			if err != nil {
				return err
			}

			if event != encounterType {
				return fmt.Errorf("treasure hunt: encounter type mismatch")
			}

			if err := state.ResolveEncounterResult(
				rollID, victory,
			); err != nil {
				return err
			}

			tag, err := exec(txCtx, r.db.pool, `
                update player.secret_treasure_hunt_encounter_results
                set processed_at = clock_timestamp()
                where battle_id = $1::uuid
                  and character_id = $2
                  and processed_at is null
            `, battleID, charID)

			if err != nil {
				return err
			}

			if tag.RowsAffected() != 1 {
				return fmt.Errorf("treasure hunt: result processing failed")
			}

			return nil
		},
	)

	return err
}

func (r *StatFeatureRepository) RecoverTreasureHuntEncounterResults(
	ctx context.Context,
) error {
	rows, err := r.db.pool.Query(ctx, `
        select character_id, battle_id::text
        from player.secret_treasure_hunt_encounter_results
        where processed_at is null
        order by recorded_at, battle_id
        limit 100
    `)
	if err != nil {
		return err
	}
	defer rows.Close()

	type pendingResult struct {
		charID   int64
		battleID string
	}

	var pending []pendingResult

	for rows.Next() {
		var result pendingResult

		if err := rows.Scan(
			&result.charID,
			&result.battleID,
		); err != nil {
			return err
		}

		pending = append(pending, result)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	rows.Close()

	var failures []error

	for _, result := range pending {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}

		if err := r.ProcessTreasureHuntEncounterResult(
			ctx,
			result.charID,
			result.battleID,
		); err != nil {
			failures = append(failures, fmt.Errorf(
				"treasure hunt: recovery battle %s: %w",
				result.battleID,
				err,
			))
		}
	}

	return errors.Join(failures...)
}
