package scene

import "testing"

func TestRestoredWorldPortalDestination(t *testing.T) {
	for _, tc := range []struct{ gate, room, want int }{
		{3471, 44, 3472}, {3472, 21, 3471},
		{1723, 2001, 1728}, {1728, 2002, 1723},
		{3471, 21, 0}, {1723, 2002, 0}, {1427, 502, 0},
		{9999, 44, 0},
	} {
		if got := restoredWorldPortalDestination(tc.gate, tc.room); got != tc.want {
			t.Errorf("gate %d map %d: got %d want %d", tc.gate, tc.room, got, tc.want)
		}
	}
}
