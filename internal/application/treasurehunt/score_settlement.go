package treasurehunt

import "fmt"

// SettledMovementScore requires explicit server settlement.
func SettledMovementScore(
	previous *PendingRoll,
	current *State,
) (int64, error) {
	if current == nil {
		return 0, fmt.Errorf(
			"treasure hunt: missing settlement state",
		)
	}

	if previous == nil || current.PendingRoll != nil {
		return 0, nil
	}

	if err := current.Validate(); err != nil {
		return 0, err
	}

	if current.SettledRollID != previous.ID {
		return 0, nil
	}

	return MovementScore(previous)
}
