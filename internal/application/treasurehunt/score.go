package treasurehunt

import "fmt"

// MovementScore calculates points from the accepted
// server-side movement, excluding steps beyond the board.
func MovementScore(r *PendingRoll) (int64, error) {
	if r == nil ||
		r.ID == "" ||
		r.Origin < 1 ||
		r.Origin >= BoardCellCount ||
		r.Steps < 1 ||
		r.Steps > 6 ||
		(r.Kind != "pt" && r.Kind != "xy") ||
		r.Destination != rollDestination(r.Origin, r.Steps) {
		return 0, fmt.Errorf(
			"treasure hunt: invalid scoring movement",
		)
	}

	return int64(r.Destination - r.Origin), nil
}
