package item

import "testing"

func TestResolveWingStarAttemptOfficialProgression(t *testing.T) {
	tests := []struct {
		level, roll, wantLevel, wantChance int
		wantSuccess bool
	}{
		{0, 99, 1, 100, true},
		{1, 99, 2, 100, true},
		{2, 89, 3, 90, true},
		{2, 90, 1, 90, false},
		{3, 80, 4, 80, true},
		{3, 99, 2, 80, false},
		{4, 70, 5, 70, true},
		{4, 99, 3, 70, false},
		{5, 60, 6, 60, true},
		{5, 99, 4, 60, false},
		{6, 50, 7, 50, true},
		{6, 99, 4, 50, false},
		{7, 30, 8, 30, true},
		{7, 99, 5, 30, false},
		{8, 29, 9, 30, true},
		{8, 30, 0, 30, false},
		{9, 29, 10, 30, true},
		{9, 30, 0, 30, false},
	}
	for _, tt := range tests {
		got, err := ResolveWingStarAttempt(tt.level, tt.roll)
		if err != nil {
			t.Fatalf("level %d roll %d: %v", tt.level, tt.roll, err)
		}
		if got.NextLevel != tt.wantLevel || got.Chance != tt.wantChance || got.Success != tt.wantSuccess {
			t.Errorf("level %d roll %d: got %+v, want level=%d chance=%d success=%v",
				tt.level, tt.roll, got, tt.wantLevel, tt.wantChance, tt.wantSuccess)
		}
	}
}

func TestResolveWingStarAttemptRejectsInvalidInputs(t *testing.T) {
	for _, tt := range []struct{ level, roll int }{{-1, 0}, {10, 0}, {0, -1}, {0, 100}} {
		if _, err := ResolveWingStarAttempt(tt.level, tt.roll); err == nil {
			t.Errorf("expected error for level=%d roll=%d", tt.level, tt.roll)
		}
	}
}
