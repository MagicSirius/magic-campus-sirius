package item

import "testing"

func TestWingPrefixMaterialCount(t *testing.T) {
	for _, tc := range []struct {
		color, count int
		valid bool
	}{
		{-1, 0, false}, {0, 0, false}, {1, 0, false},
		{2, 0, false}, {3, 5, true}, {4, 15, true},
		{5, 0, false}, {25, 0, false},
	} {
		count, err := WingPrefixMaterialCount(tc.color)
		if count != tc.count || (err == nil) != tc.valid {
			t.Errorf("color %d: got count=%d err=%v", tc.color, count, err)
		}
	}
}
