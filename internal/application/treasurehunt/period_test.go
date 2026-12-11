package treasurehunt

import (
	"testing"
	"time"
)

func TestActivePeriodIdentity(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		date string
		key  string
		open bool
	}{
		{"2026-12-06 23:59", "", false},
		{"2026-12-07 00:00", "sth-2026-12-07", true},
		{"2026-12-13 23:59", "sth-2026-12-07", true},
		{"2026-12-14 00:00", "", false},
		{"2026-12-20 23:59", "", false},
		{"2026-12-21 00:00", "sth-2026-12-21", true},
		{"2026-12-27 23:59", "sth-2026-12-21", true},
		{"2026-12-28 00:00", "", false},
		{"2027-01-04 00:00", "sth-2027-01-04", true},
	}

	for _, tc := range cases {
		t.Run(tc.date, func(t *testing.T) {
			now, err := time.ParseInLocation(
				"2006-01-02 15:04", tc.date, loc,
			)
			if err != nil {
				t.Fatal(err)
			}

			period, open := ActivePeriod(
				now, "2026-12-07",
			)

			if open != tc.open || period.Key != tc.key {
				t.Fatalf(
					"period=%+v open=%v; expected key=%s open=%v",
					period, open, tc.key, tc.open,
				)
			}

			if open {
				if now.Before(period.StartsAt) ||
					!now.Before(period.EndsAt) {
					t.Fatal("invalid period boundaries")
				}

				if !period.EndsAt.Equal(
					period.StartsAt.AddDate(0, 0, 7),
				) {
					t.Fatal("invalid period duration")
				}
			}
		})
	}
}
