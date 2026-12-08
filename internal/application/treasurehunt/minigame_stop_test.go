package treasurehunt

import "testing"

func TestInactiveMinigameLanding(t *testing.T) {
 s := NewState()
 s.AtGridNum = 22
 s.PTSZNum = 5
 s.PendingRoll = &PendingRoll{ID: "12345678901234567890123456789012", Kind: "normal", Steps: 1, Origin: 22, Destination: 23}
 if err := resolveSupportedStop(s); err != nil {
  t.Fatal(err)
 }
 if s.AtGridNum != 23 || s.PendingRoll != nil || s.PTSZNum != 5 || !s.CanPlay {
  t.Fatal("minigame must settle without extra cost or penalty")
 }
 if err := resolveSupportedStop(s); err != nil {
  t.Fatal(err)
 }
}
