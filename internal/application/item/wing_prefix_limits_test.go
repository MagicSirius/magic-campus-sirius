package item

import "testing"

func TestWingPrefixLimits(t *testing.T) {
	base := [4]int{100, 200, 50, 0}
	for _, tc := range []struct {
		color, order int
		want [4]int
		bind int
	}{
		{3, 0, [4]int{210, 420, 105, 0}, 21},
		{4, 0, [4]int{350, 700, 175, 0}, 35},
		{3, 10, [4]int{418, 836, 209, 0}, 21},
		{4, 10, [4]int{697, 1393, 348, 0}, 35},
	} {
		got, bind, err := WingPrefixLimits(tc.color, tc.order, base, 10)
		if err != nil || got != tc.want || bind != tc.bind {
			t.Errorf("color %d order %d: got %v, %d, %v; want %v, %d", tc.color, tc.order, got, bind, err, tc.want, tc.bind)
		}
	}
	for _, pair := range [][2]int{{2, 0}, {4, -1}, {4, 11}} {
		if _, _, err := WingPrefixLimits(pair[0], pair[1], base, 10); err == nil {
			t.Errorf("accepted invalid color/order %v", pair)
		}
	}
}
