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

func TestEditionPersistence(t *testing.T) {
	s := NewState()
	s.BoardPeriodKey = "sth-2026-12-07"
	s.AtGridNum = 48
	s.PTSZNum = 20
	s.XYSZNum = 2
	s.AllSZBuyNum = 5

	period := EventPeriod{
		Key: "sth-2026-12-21",
	}

	if !s.PrepareEdition(period) {
		t.Fatal("transition failed")
	}

	restored, err := FromMap(s.ToMap())
	if err != nil {
		t.Fatal(err)
	}

	if restored.BoardPeriodKey != period.Key ||
		restored.AtGridNum != 1 ||
		restored.PTSZNum != 20 ||
		restored.XYSZNum != 2 ||
		restored.AllSZBuyNum != 5 {
		t.Fatal("invalid restored edition")
	}

	restored.AtGridNum = 10

	if restored.PrepareEdition(period) ||
		restored.AtGridNum != 10 {
		t.Fatal("edition reset twice")
	}
}

func TestEditionPreservesPendingRoll(t *testing.T) {
	s := NewState()
	s.BoardPeriodKey = "sth-2026-12-07"
	s.XYSZNum = 1

	roll, err := s.ReserveRoll("xy", 1)
	if err != nil {
		t.Fatal(err)
	}

	if s.PrepareEdition(EventPeriod{
		Key: "sth-2026-12-21",
	}) {
		t.Fatal("pending roll discarded")
	}

	if s.PendingRoll == nil ||
		s.PendingRoll.ID != roll.ID {
		t.Fatal("pending roll lost")
	}
}

func TestEditionPreservesCompletionReward(t *testing.T) {
	s := NewState()
	s.BoardPeriodKey = "sth-2026-12-07"
	s.AtGridNum = 102
	s.XYSZNum = 1

	roll, err := s.ReserveRoll("xy", 1)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.ResolveFinishRoll(roll.ID); err != nil {
		t.Fatal(err)
	}

	if s.PrepareEdition(EventPeriod{
		Key: "sth-2026-12-21",
	}) {
		t.Fatal("unclaimed reward discarded")
	}

	restored, err := FromMap(s.ToMap())
	if err != nil {
		t.Fatal(err)
	}

	if restored.CompletionID != roll.ID ||
		restored.CompletionReward == nil ||
		restored.AtGridNum != BoardCellCount {
		t.Fatal("completion reward lost")
	}
}

func TestAutomaticEditionTransition(t *testing.T) {
	t.Setenv("SIRIUS_SECRET_TREASURE_HUNT_ENABLED", "true")
	t.Setenv("SIRIUS_SECRET_TREASURE_HUNT_ANCHOR", "2026-12-07")

	s := NewState()
	s.BoardPeriodKey = "sth-2026-12-07"
	s.AtGridNum = 50

	now, err := time.Parse(
		time.RFC3339,
		"2026-12-21T00:00:00-03:00",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := prepareDailyEdition(s, now); err != nil {
		t.Fatal(err)
	}

	if s.BoardPeriodKey != "sth-2026-12-21" ||
		s.AtGridNum != 1 ||
		s.PTSZNum != 25 ||
		s.XYSZNum != 2 {
		t.Fatal("automatic edition transition failed")
	}

	s.AtGridNum = 15

	if err := prepareDailyEdition(s, now); err != nil {
		t.Fatal(err)
	}

	if s.AtGridNum != 15 {
		t.Fatal("current edition reset twice")
	}
}
