package treasurehunt

import "testing"

func TestStateRoundTrip(t *testing.T) {
	in := &State{AtGridNum: 37, PTSZNum: 4, XYSZNum: 2, AllSZBuyNum: 3,
		Check: map[string]bool{"pt": true, "xy": false},
		NullGridMapData: map[int]int{12: 8, 13: 17}, HaveGo: []int{2, 4, 12}, Play: true, CanPlay: false, PenaltyType: 17}
	if err := in.Validate(); err != nil { t.Fatal(err) }
	out, err := FromMap(in.ToMap())
	if err != nil { t.Fatal(err) }
	if out.AtGridNum != in.AtGridNum || out.PTSZNum != in.PTSZNum || out.XYSZNum != in.XYSZNum ||
		out.AllSZBuyNum != in.AllSZBuyNum || out.Play != in.Play || out.CanPlay != in.CanPlay ||
		out.PenaltyType != in.PenaltyType || out.NullGridMapData[13] != 17 || len(out.HaveGo) != 3 || out.HaveGo[2] != 12 || !out.Check["pt"] {
		t.Fatalf("round trip mismatch: %#v", out)
	}
}

func TestRejectInvalidBoardPosition(t *testing.T) {
	s := NewState()
	s.AtGridNum = 104
	if err := s.Validate(); err == nil { t.Fatal("expected invalid board position") }
}

func TestRejectInvalidCellOverride(t *testing.T) {
	s := NewState()
	s.AtGridNum = 1
	s.NullGridMapData[2] = 20
	if err := s.Validate(); err == nil { t.Fatal("expected invalid cell type") }
}
