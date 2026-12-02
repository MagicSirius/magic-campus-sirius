package item

import "testing"

func TestResolveNextWingHoleCostOfficialGuide(t *testing.T) {
	want := []int{1, 5, 25, 115, 625}
	for opened, feathers := range want {
		got, err := ResolveNextWingHoleCost(opened)
		if err != nil {
			t.Fatalf("opened=%d: %v", opened, err)
		}
		if got.NextHole != opened+1 || got.Feathers != feathers || got.Silver != 50000 {
			t.Errorf("opened=%d: got %+v", opened, got)
		}
	}
}

func TestResolveNextWingHoleCostRejectsInvalidCounts(t *testing.T) {
	for _, opened := range []int{-1, 5, 6} {
		if _, err := ResolveNextWingHoleCost(opened); err == nil {
			t.Errorf("expected error for opened=%d", opened)
		}
	}
}
