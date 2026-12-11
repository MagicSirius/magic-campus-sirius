package treasurehunt

import "testing"

func TestSpecialMovementScore(t *testing.T) {
	for _, event := range []int{11, 15} {
		s := NewState()
		s.AtGridNum = 1
		s.XYSZNum = 1
		s.NullGridMapData[2] = event

		roll, err := s.ReserveRoll("xy", 1)
		if err != nil {
			t.Fatal(err)
		}

		// A cancellation must not award points.
		cancelled := NewState()
		cancelled.NullGridMapData[2] = event

		points, err := SettledMovementScore(
			roll, cancelled,
		)

		if err != nil || points != 0 {
			t.Fatalf("invalid cancellation: %d %v",
				points, err)
		}

		if err := resolveSupportedStop(s); err != nil {
			t.Fatal(err)
		}

		points, err = SettledMovementScore(roll, s)

		if err != nil || points != 1 {
			t.Fatalf("event %d: points=%d err=%v",
				event, points, err)
		}
	}
}
