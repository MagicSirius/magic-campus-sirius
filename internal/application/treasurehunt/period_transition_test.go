package treasurehunt

import (
	"testing"
	"time"
)

func TestRollBelongsToPeriod(t *testing.T) {
	roll := &PendingRoll{
		PeriodKey:  "sth-2026-12-07",
		ReservedAt: "2026-12-13T23:00:00-03:00",
	}

	cases := []struct {
		date string
		want bool
	}{
		{"2026-12-13T22:59:59-03:00", false},
		{"2026-12-13T23:00:00-03:00", true},
		{"2026-12-13T23:59:59-03:00", true},
		{"2026-12-14T00:00:00-03:00", false},
		{"2026-12-20T23:59:59-03:00", false},
		{"2026-12-21T00:00:00-03:00", false},
	}

	for _, tc := range cases {
		t.Run(tc.date, func(t *testing.T) {
			now, err := time.Parse(
				time.RFC3339, tc.date,
			)

			if err != nil {
				t.Fatal(err)
			}

			got := RollBelongsToPeriod(
				roll, now, "2026-12-07",
			)

			if got != tc.want {
				t.Fatalf(
					"got=%v want=%v",
					got, tc.want,
				)
			}
		})
	}
}
