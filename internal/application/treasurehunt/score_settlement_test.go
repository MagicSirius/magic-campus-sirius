package treasurehunt

import "testing"

func TestSettledMovementScore(t *testing.T) {
	s := NewState()
	s.AtGridNum = 20
	s.XYSZNum = 1
	s.NullGridMapData[23] = 3

	roll, err := s.ReserveRoll("xy", 3)
	if err != nil {
		t.Fatal(err)
	}

	check := func(want int64) {
		t.Helper()

		points, err := SettledMovementScore(roll, s)

		if err != nil || points != want {
			t.Fatalf(
				"points=%d want=%d err=%v",
				points, want, err,
			)
		}
	}

	// Pending movement must not award points.
	check(0)

	// Resolve through the real movement operation.
	if err := s.ResolvePathRoll(roll.ID, 3); err != nil {
		t.Fatal(err)
	}

	check(3)

	// An unrelated settlement cannot award points.
	s.SettledRollID = "unrelated-roll"
	check(0)

	// Missing settlement confirmation.
	s.SettledRollID = ""
	check(0)

	// Missing previous roll.
	points, err := SettledMovementScore(nil, s)
	if err != nil || points != 0 {
		t.Fatalf("points=%d err=%v", points, err)
	}
}

func TestCancelledMovementScore(t *testing.T) {
	s := NewState()
	s.XYSZNum = 1

	roll, err := s.ReserveRoll("xy", 1)
	if err != nil {
		t.Fatal(err)
	}

	s.PendingRoll = nil

	points, err := SettledMovementScore(roll, s)

	if err != nil || points != 0 {
		t.Fatalf(
			"cancelled movement: points=%d err=%v",
			points, err,
		)
	}
}
