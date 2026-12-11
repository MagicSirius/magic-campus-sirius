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

// PrepareEdition preserves earned rewards and daily dice.
func (s *State) PrepareEdition(period EventPeriod) bool {
	if period.Key == "" ||
		s.BoardPeriodKey == period.Key {
		return false
	}

	// Preserve earned rewards and unresolved rolls.
	if s.CompletionID != "" ||
		s.CompletionReward != nil ||
		s.PendingRoll != nil {
		return false
	}

	s.AtGridNum = 1
	s.SettledRollID = ""
	s.HaveGo = []int{}
	s.NullGridMapData = map[int]int{}
	s.PenaltyType = 0
	s.PenaltyID = ""
	s.PenaltyExpiresAt = ""
	s.HelpRequest = nil
	s.Play = false
	s.CanPlay = true
	s.BoardPeriodKey = period.Key

	return true
}
