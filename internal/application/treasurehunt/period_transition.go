package treasurehunt

import "time"

// RollBelongsToPeriod checks whether a reserved roll
// belongs to the currently active event edition.
func RollBelongsToPeriod(
	roll *PendingRoll,
	now time.Time,
	anchor string,
) bool {
	if roll == nil || roll.PeriodKey == "" {
		return false
	}

	period, open := ActivePeriod(now, anchor)

	if !open || period.Key != roll.PeriodKey {
		return false
	}

	reserved, err := time.Parse(
		time.RFC3339Nano, roll.ReservedAt,
	)

	if err != nil {
		return false
	}

	return !reserved.Before(period.StartsAt) &&
		reserved.Before(period.EndsAt) &&
		!reserved.After(now)
}
