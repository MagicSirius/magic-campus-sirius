package treasurehunt

import "testing"

func TestTransferStop(t *testing.T) {
	for i := 0; i < 100; i++ {
		s := NewState()
		s.AtGridNum = 48
		s.XYSZNum = 2
		s.NullGridMapData[49] = 11
		if _, err := s.ReserveRoll("xy", 1); err != nil {
			t.Fatal(err)
		}
		if err := resolveSupportedStop(s); err != nil {
			t.Fatal(err)
		}
		pos := s.AtGridNum
		if pos < 2 || pos >= BoardCellCount || pos == 49 || s.PendingRoll != nil || s.XYSZNum != 1 || !s.CanPlay {
			t.Fatal("invalid transfer outcome")
		}
		if err := resolveSupportedStop(s); err != nil {
			t.Fatal(err)
		}
		if s.AtGridNum != pos || s.XYSZNum != 1 {
			t.Fatal("repeated stop changed transfer")
		}
	}
}
