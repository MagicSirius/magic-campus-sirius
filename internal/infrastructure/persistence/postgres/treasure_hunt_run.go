package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"mcgame-server/internal/application/treasurehunt"
)

func (r *StatFeatureRepository) ensureTreasureHuntRun(
	ctx context.Context,
	charID int64,
	roll *treasurehunt.PendingRoll,
) error {
	if roll == nil || roll.PeriodKey == "" {
		return nil
	}

	reserved, err := time.Parse(
		time.RFC3339Nano, roll.ReservedAt,
	)
	if err != nil {
		return err
	}

	period, open := treasurehunt.ActivePeriod(
		reserved,
		strings.TrimPrefix(roll.PeriodKey, "sth-"),
	)

	if !open || period.Key != roll.PeriodKey {
		return fmt.Errorf("treasure hunt: invalid run period")
	}

	_, err = exec(ctx, r.db.pool, `
        insert into player.secret_treasure_hunt_periods
            (period_key, starts_at, ends_at, status)
        values ($1, $2, $3, 'open')
        on conflict (period_key) do nothing
    `, period.Key, period.StartsAt, period.EndsAt)

	if err != nil {
		return err
	}

	var periodID int64

	err = queryRow(ctx, r.db.pool, `
        select id
        from player.secret_treasure_hunt_periods
        where period_key = $1
          and starts_at = $2
          and ends_at = $3
          and status = 'open'
        for share
    `, period.Key, period.StartsAt,
		period.EndsAt).Scan(&periodID)

	if err != nil {
		return err
	}

	_, err = exec(ctx, r.db.pool, `
        insert into player.secret_treasure_hunt_runs
            (period_id, character_id, started_at,
             score, status)
        values ($1, $2, $3, 0, 'started')
        on conflict (period_id, character_id)
        where status = 'started'
        do nothing
    `, periodID, charID, reserved)

	if err != nil {
		return err
	}

	return queryRow(ctx, r.db.pool, `
        select id
        from player.secret_treasure_hunt_runs
        where period_id = $1
          and character_id = $2
          and status = 'started'
        for update
    `, periodID, charID).Scan(&roll.RunID)
}
