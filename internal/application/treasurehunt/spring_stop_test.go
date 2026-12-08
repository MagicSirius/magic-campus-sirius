package treasurehunt

import "testing"

func TestSpringStopPreservesProgress(t *testing.T) {
	s := NewState()
	s.AtGridNum = 13
	s.XYSZNum = 2
	s.HaveGo = []int{8}
	s.NullGridMapData[2] = 4
	if _, err := s.ReserveRoll("xy", 1); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := resolveSupportedStop(s); err != nil {
			t.Fatal(err)
		}
	}
	if s.AtGridNum != 1 || s.PendingRoll != nil || s.XYSZNum != 1 || len(s.HaveGo) != 1 || s.NullGridMapData[2] != 4 {
		t.Fatal("spring changed unrelated progress or failed to return")
	}
}
