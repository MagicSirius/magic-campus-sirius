package quest

import "testing"

func TestLoopFinalRewardTemplateID(t *testing.T) {
	tests := []struct {
		name string
		loopID int
		completedRounds int
		totalRounds int
		want int
	}{
		{name: "divine cultivation final round", loopID: 7, completedRounds: 10, totalRounds: 10, want: 2336},
		{name: "before final round", loopID: 7, completedRounds: 9, totalRounds: 10, want: 0},
		{name: "different loop", loopID: 6, completedRounds: 10, totalRounds: 10, want: 0},
		{name: "different round count", loopID: 7, completedRounds: 10, totalRounds: 20, want: 0},
		{name: "not complete", loopID: 7, completedRounds: 11, totalRounds: 10, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := loopFinalRewardTemplateID(tt.loopID, tt.completedRounds, tt.totalRounds); got != tt.want {
				t.Fatalf("loopFinalRewardTemplateID(%d,%d,%d) = %d, want %d",
					tt.loopID, tt.completedRounds, tt.totalRounds, got, tt.want)
			}
		})
	}
}
