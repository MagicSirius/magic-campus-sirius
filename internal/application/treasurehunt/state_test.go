package treasurehunt

import ("testing"; "time")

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

func TestDailyResetGrantsFreeDiceAndResetsPurchaseLimitAtBrasiliaMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil { t.Fatal(err) }
	state := NewState()
	state.PTSZNum = 0
	state.XYSZNum = 0
	state.AllSZBuyNum = 50
	beforeMidnight := time.Date(2026, 12, 6, 23, 59, 0, 0, loc)
	if err := state.ApplyDailyReset(beforeMidnight); err != nil { t.Fatal(err) }
	if state.PTSZNum != DailyFreeNormalDice || state.XYSZNum != DailyFreeSpecialDice || state.AllSZBuyNum != 0 {
		t.Fatalf("daily quotas not initialized: %#v", state)
	}
	state.PTSZNum = 7
	state.XYSZNum = 1
	state.AllSZBuyNum = 4
	if err := state.ApplyDailyReset(beforeMidnight.Add(30*time.Second)); err != nil { t.Fatal(err) }
	if state.PTSZNum != 7 || state.XYSZNum != 1 || state.AllSZBuyNum != 4 {
		t.Fatalf("same-day refresh unexpectedly reset balances: %#v", state)
	}
	if err := state.ApplyDailyReset(time.Date(2026, 12, 7, 0, 0, 0, 0, loc)); err != nil { t.Fatal(err) }
	if state.PTSZNum != 25 || state.XYSZNum != 2 || state.AllSZBuyNum != 0 {
		t.Fatalf("midnight reset incorrect: %#v", state)
	}
}
