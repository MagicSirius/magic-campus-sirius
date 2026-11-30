package item

import "testing"

func TestPlayerSublimationPropStartMatchesFlashEquipmentTypes(t *testing.T) {
	cases := []struct{ position, want int }{
		{1, 3}, {2, 3}, {3, 1}, {4, 3}, {5, 3}, {6, 1},
		{7, 1}, {8, 1}, {9, 1}, {10, 3}, {11, 1}, {12, 3},
		{13, 0}, {50, 0},
	}
	for _, tc := range cases {
		if got := playerSublimationPropStart(tc.position); got != tc.want {
			t.Errorf("position %d: got pair start %d, want %d", tc.position, got, tc.want)
		}
	}
}
