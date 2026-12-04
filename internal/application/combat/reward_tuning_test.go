package combat

import (
	"math"
	"testing"
)

func TestApplyRewardMultiplier(t *testing.T) {
	tests := []struct {
		name       string
		value      int64
		multiplier float64
		want       int64
	}{
		{name: "double experience", value: 100, multiplier: 2, want: 200},
		{name: "half experience", value: 100, multiplier: 0.5, want: 50},
		{name: "minimum positive reward", value: 1, multiplier: 0.1, want: 1},
		{name: "zero reward stays zero", value: 0, multiplier: 2, want: 0},
		{name: "invalid multiplier defaults to one", value: 100, multiplier: math.NaN(), want: 100},
		{name: "multiplier is capped", value: 100, multiplier: 20, want: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := applyRewardMultiplier(tt.value, tt.multiplier); got != tt.want {
				t.Fatalf("applyRewardMultiplier(%d, %v) = %d, want %d", tt.value, tt.multiplier, got, tt.want)
			}
		})
	}
}

func TestApplyDropMultiplier(t *testing.T) {
	tests := []struct {
		name       string
		rate       int
		multiplier float64
		want       int
	}{
		{name: "doubles drop chance", rate: 1000, multiplier: 2, want: 2000},
		{name: "halves drop chance", rate: 1000, multiplier: 0.5, want: 500},
		{name: "caps at guaranteed chance", rate: 40000, multiplier: 2, want: 50000},
		{name: "zero chance remains disabled", rate: 0, multiplier: 5, want: 0},
		{name: "invalid multiplier defaults to one", rate: 1000, multiplier: math.Inf(1), want: 1000},
		{name: "small positive chance never rounds below one", rate: 1, multiplier: 0.1, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := applyDropMultiplier(tt.rate, tt.multiplier); got != tt.want {
				t.Fatalf("applyDropMultiplier(%d, %v) = %d, want %d", tt.rate, tt.multiplier, got, tt.want)
			}
		})
	}
}
