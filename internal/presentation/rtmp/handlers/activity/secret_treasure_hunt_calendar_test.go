package activity

import (
	"testing"
	"time"
)

func TestSecretTreasureHuntCalendar(t *testing.T) {
	t.Setenv("SIRIUS_SECRET_TREASURE_HUNT_ANCHOR", "2026-12-07")

	cases := []struct {
		date string
		open bool
	}{
		{"2026-12-06T23:59:59-03:00", false},
		{"2026-12-07T00:00:00-03:00", true},
		{"2026-12-13T23:59:59-03:00", true},
		{"2026-12-14T00:00:00-03:00", false},
		{"2026-12-20T23:59:59-03:00", false},
		{"2026-12-21T00:00:00-03:00", true},
		{"2026-12-28T00:00:00-03:00", false},
		{"2027-01-04T00:00:00-03:00", true},
	}

	for _, tc := range cases {
		t.Run(tc.date, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, tc.date)
			if err != nil {
				t.Fatal(err)
			}

			if got := secretTreasureHuntCalendarOpen(now); got != tc.open {
				t.Fatalf("got %v, want %v", got, tc.open)
			}
		})
	}
}

func TestSecretTreasureHuntInvalidAnchor(t *testing.T) {
	for _, anchor := range []string{"", "invalid", "2026-12-08"} {
		t.Setenv("SIRIUS_SECRET_TREASURE_HUNT_ANCHOR", anchor)

		if secretTreasureHuntCalendarOpen(time.Now()) {
			t.Fatalf("invalid anchor accepted: %q", anchor)
		}
	}
}
