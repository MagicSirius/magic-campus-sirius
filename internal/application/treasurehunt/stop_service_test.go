package treasurehunt

import "testing"

func TestResolveSupportedStopWithoutPendingRoll(t *testing.T) {
	state := NewState()
	before := state.AtGridNum
	for i := 0; i < 2; i++ {
		if err := resolveSupportedStop(state); err != nil {
			t.Fatal(err)
		}
	}
	if state.AtGridNum != before || state.PendingRoll != nil {
		t.Fatal("stop without pending roll changed movement")
	}
}
