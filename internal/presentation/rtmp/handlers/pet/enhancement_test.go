package pet

import "testing"

func TestPetStarResult(t *testing.T) {
	tests := []struct {
		name       string
		current    int
		success    bool
		protected  bool
		want       int
	}{
		{name: "success advances exactly one star", current: 4, success: true, want: 5},
		{name: "success from +11 advances to +12", current: 11, success: true, want: 12},
		{name: "failure through +8 keeps stars", current: 7, success: false, want: 7},
		{name: "failure attempting +9 resets without protection", current: 8, success: false, want: 0},
		{name: "failure attempting +10 resets without protection", current: 9, success: false, want: 0},
		{name: "failure attempting +12 resets without protection", current: 11, success: false, want: 0},
		{name: "protection preserves stars when +9 attempt fails", current: 8, success: false, protected: true, want: 8},
		{name: "protection preserves stars when +12 attempt fails", current: 11, success: false, protected: true, want: 11},
		{name: "protection does not block a successful star", current: 10, success: true, protected: true, want: 11},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := petStarResult(tt.current, tt.success, tt.protected); got != tt.want {
				t.Fatalf("petStarResult(%d, %t, %t) = %d, want %d", tt.current, tt.success, tt.protected, got, tt.want)
			}
		})
	}
}
