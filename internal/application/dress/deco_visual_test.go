package dress

import "testing"

func TestDecoVisualUnlockThresholds(t *testing.T) {
	cases := []struct {
		level float64
		want  int
	}{
		{1, 1},
		{2, 1},
		{29, 1},
		{30, 2},
		{31, 2},
		{49, 2},
		{50, 3},
	}

	for _, tc := range cases {
		got := maxDecoShowLevel(tc.level)
		if got != tc.want {
			t.Errorf(
				"Relic level %v: visual = %d, want %d",
				tc.level, got, tc.want,
			)
		}
	}
}
