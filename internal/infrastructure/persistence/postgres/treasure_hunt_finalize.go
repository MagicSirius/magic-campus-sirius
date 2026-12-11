package postgres

import (
	"context"
	"fmt"
	"time"
)

// FinalizeTreasureHuntPeriod creates immutable ranking snapshots.
func (r *StatFeatureRepository) FinalizeTreasureHuntPeriod(
	ctx context.Context,
	periodKey string,
	now time.Time,
) error {
	if periodKey == "" || now.IsZero() {
		return fmt.Errorf("treasure hunt: invalid finalization")
	}

	return r.db.RunInTransaction(
		ctx,
		func(txCtx context.Context) error {
			var periodID int64
			var status string
			var endsAt time.Time

			err := queryRow(txCtx, r.db.pool, `
                select id, status, ends_at
                from player.secret_treasure_hunt_periods
                where period_key = $1
                for update
            `, periodKey).Scan(
				&periodID, &status, &endsAt,
			)

			if err != nil {
				return err
			}

			if status == "finalized" {
				return nil
			}

			if now.Before(endsAt) {
				return fmt.Errorf(
					"treasure hunt: period still active",
				)
			}

			if status != "open" && status != "closed" {
				return fmt.Errorf(
					"treasure hunt: invalid period status",
				)
			}

			// Preserve accumulated points from unfinished runs.
			_, err = exec(txCtx, r.db.pool, `
                update player.secret_treasure_hunt_runs
                set status = 'abandoned'
                where period_id = $1
                  and status = 'started'
            `, periodID)

			if err != nil {
				return err
			}

			// Cumulative score ranking.
			_, err = exec(txCtx, r.db.pool, `
                with totals as (
                    select
                        character_id,
                        sum(score)::bigint as total_score,
                        min(run_id) as source_run_id
                    from player.secret_treasure_hunt_movements
                    where period_id = $1
                      and run_id is not null
                      and settled_at < $2
                    group by character_id
                ),
                ranked as (
                    select *,
                        row_number() over (
                            order by total_score desc,
                                     character_id asc
                        ) as position
                    from totals
                    where total_score > 0
                )
                insert into player.secret_treasure_hunt_rankings
                    (period_id, ranking_type, rank_position,
                     character_id, character_name,
                     score, source_run_id)
                select
                    $1, 'score', ranked.position,
                    ranked.character_id, c.name,
                    ranked.total_score, ranked.source_run_id
                from ranked
                join player.characters c
                  on c.id = ranked.character_id
                where ranked.position <= 10
            `, periodID, endsAt)

			if err != nil {
				return err
			}

			// Best completed run per character.
			_, err = exec(txCtx, r.db.pool, `
                with best as (
                    select distinct on (character_id)
                        id, character_id,
                        elapsed_seconds, completed_at
                    from player.secret_treasure_hunt_runs
                    where period_id = $1
                      and status = 'completed'
                      and completed_at < $2
                      and elapsed_seconds > 0
                    order by character_id,
                             elapsed_seconds asc,
                             completed_at asc,
                             id asc
                ),
                ranked as (
                    select *,
                        row_number() over (
                            order by elapsed_seconds asc,
                                     completed_at asc,
                                     character_id asc
                        ) as position
                    from best
                )
                insert into player.secret_treasure_hunt_rankings
                    (period_id, ranking_type, rank_position,
                     character_id, character_name,
                     time_seconds, source_run_id)
                select
                    $1, 'speed', ranked.position,
                    ranked.character_id, c.name,
                    ranked.elapsed_seconds, ranked.id
                from ranked
                join player.characters c
                  on c.id = ranked.character_id
                where ranked.position <= 10
            `, periodID, endsAt)

			if err != nil {
				return err
			}

			tag, err := exec(txCtx, r.db.pool, `
                update player.secret_treasure_hunt_periods
                set status = 'finalized',
                    finalized_at = $2
                where id = $1
                  and status in ('open', 'closed')
            `, periodID, now.UTC())

			if err != nil {
				return err
			}

			if tag.RowsAffected() != 1 {
				return fmt.Errorf(
					"treasure hunt: finalization failed",
				)
			}

			return nil
		},
	)
}
