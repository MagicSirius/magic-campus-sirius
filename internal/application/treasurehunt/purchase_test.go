package treasurehunt

import (
	"testing"
	"time"
)

func TestPlanPurchase(t *testing.T) {
	now := time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)
	state := NewState()
	next, cost, err := PlanPurchase(state, now, 1, 3, 60)
	if err != nil || cost != 60 || next.PTSZNum != 28 || next.XYSZNum != 2 || next.AllSZBuyNum != 3 {
		t.Fatalf("normal purchase: %v %d %v", next, cost, err)
	}
	special, cost, err := PlanPurchase(next, now, 2, 2, 100)
	if err != nil || cost != 100 || special.XYSZNum != 4 || special.AllSZBuyNum != 5 {
		t.Fatalf("special purchase: %v %d %v", special, cost, err)
	}
	if state.PTSZNum != 0 || next.XYSZNum != 2 {
		t.Fatal("purchase mutated input")
	}
	for _, tc := range []struct{ kind, quantity int; gold int64 }{
		{1, 46, 10000}, {2, 1, 49}, {1, 0, 100}, {1, -1, 100}, {3, 1, 100}, {1, 51, 10000},
	} {
		if _, _, err := PlanPurchase(special, now, tc.kind, tc.quantity, tc.gold); err == nil {
			t.Fatalf("accepted invalid purchase: %+v", tc)
		}
	}
	full, _, err := PlanPurchase(special, now, 1, 45, 900)
	if err != nil || full.AllSZBuyNum != 50 {
		t.Fatalf("exact cap: %v %v", full, err)
	}
	reset, _, err := PlanPurchase(full, now.Add(24*time.Hour), 2, 1, 50)
	if err != nil || reset.AllSZBuyNum != 1 || reset.PTSZNum != 25 || reset.XYSZNum != 3 {
		t.Fatalf("next day: %v %v", reset, err)
	}
}
