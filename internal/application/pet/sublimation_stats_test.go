package pet

import "testing"

func TestPetSublimationPropStartMatchesFlashEquipmentTypes(t *testing.T) {
	cases := []struct{ position, want int }{
		{50, 1}, {51, 1}, {52, 1}, {53, 3}, {54, 3}, {55, 3}, {56, 1}, {57, 3},
		{49, 0}, {58, 0},
	}
	for _, tc := range cases {
		if got := petSublimationPropStart(tc.position); got != tc.want {
			t.Errorf("position %d: got pair start %d, want %d", tc.position, got, tc.want)
		}
	}
}
