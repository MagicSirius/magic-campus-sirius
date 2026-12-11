package postgres

import (
	"context"
	"errors"
)

type TreasureHuntAchievementSink interface {
	OnSecretTreasureHuntScoreRanked(context.Context, int64, int) error
	OnSecretTreasureHuntFinished(context.Context, int64, int) error
}

func (r *StatFeatureRepository) ReconcileTreasureHuntAchievements(
	ctx context.Context,
	sink TreasureHuntAchievementSink,
) error {
	rows, err := r.db.pool.Query(ctx, `
        select distinct r.character_id, r.rank_position
        from player.secret_treasure_hunt_rankings r
        join player.secret_treasure_hunt_periods p
          on p.id = r.period_id
        where p.status = 'finalized'
          and r.ranking_type = 'score'
          and r.rank_position between 1 and 10
    `)
	if err != nil {
		return err
	}

	type result struct {
		charID int64
		value  int
	}

	var rankings []result

	for rows.Next() {
		var v result
		if err := rows.Scan(&v.charID, &v.value); err != nil {
			rows.Close()
			return err
		}
		rankings = append(rankings, v)
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}

	rows, err = r.db.pool.Query(ctx, `
        select character_id, min(elapsed_seconds)
        from player.secret_treasure_hunt_runs
        where status = 'completed'
          and elapsed_seconds between 1 and 1800
        group by character_id
    `)
	if err != nil {
		return err
	}

	var finishes []result

	for rows.Next() {
		var v result
		if err := rows.Scan(&v.charID, &v.value); err != nil {
			rows.Close()
			return err
		}
		finishes = append(finishes, v)
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}

	var failures []error

	for _, v := range rankings {
		if err := sink.OnSecretTreasureHuntScoreRanked(
			ctx, v.charID, v.value,
		); err != nil {
			failures = append(failures, err)
		}
	}

	for _, v := range finishes {
		if err := sink.OnSecretTreasureHuntFinished(
			ctx, v.charID, v.value,
		); err != nil {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}
