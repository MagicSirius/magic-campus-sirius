package treasurehunt

import "testing"

func TestMovementScore(t *testing.T) {
	cases := []struct {
		origin      int
		steps       int
		destination int
		score       int64
	}{
		{1, 6, 7, 6},
		{20, 4, 24, 4},
		{100, 5, 103, 3},
		{101, 6, 103, 2},
		{102, 4, 103, 1},
	}

	for _, tc := range cases {
		for _, kind := range []string{"pt", "xy"} {
			r := &PendingRoll{
				ID:          "test-roll",
				Kind:        kind,
				Origin:      tc.origin,
				Steps:       tc.steps,
				Destination: tc.destination,
			}

			score, err := MovementScore(r)

			if err != nil || score != tc.score {
				t.Fatalf(
					"roll=%+v score=%d expected=%d err=%v",
					r, score, tc.score, err,
				)
			}
		}
	}
}

func TestMovementScoreRejectsInvalidRoll(t *testing.T) {
	cases := []*PendingRoll{
		nil,
		{ID: "x", Kind: "xy", Origin: 1, Steps: 0, Destination: 1},
		{ID: "x", Kind: "xy", Origin: 1, Steps: 7, Destination: 8},
		{ID: "x", Kind: "xy", Origin: 1, Steps: 3, Destination: 20},
		{ID: "x", Kind: "xy", Origin: 103, Steps: 1, Destination: 103},
		{ID: "x", Kind: "invalid", Origin: 1, Steps: 3, Destination: 4},
		{Kind: "xy", Origin: 1, Steps: 3, Destination: 4},
	}

	for _, r := range cases {
		if _, err := MovementScore(r); err == nil {
			t.Fatalf("accepted invalid roll: %+v", r)
		}
	}
}
