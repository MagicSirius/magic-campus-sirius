package postgres

import (
	"context"
	"errors"
	"time"
)

func (r *StatFeatureRepository) FinalizeExpiredTreasureHuntPeriods(
	ctx context.Context,
	now time.Time,
) error {
	rows, err := r.db.pool.Query(ctx, `
        select period_key
        from player.secret_treasure_hunt_periods
        where status in ('open', 'closed')
          and ends_at <= $1
        order by ends_at asc, id asc
    `, now.UTC())

	if err != nil {
		return err
	}

	var keys []string

	for rows.Next() {
		var key string

		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return err
		}

		keys = append(keys, key)
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return err
	}

	var failures []error

	for _, key := range keys {
		if err := r.FinalizeTreasureHuntPeriod(
			ctx, key, now,
		); err != nil {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}
