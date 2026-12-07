package treasurehunt

import "testing"

func TestPenaltyIdentity(t *testing.T) {
	s := NewState()
	if err := s.BeginPenalty(14); err != nil { t.Fatal(err) }
	first := s.PenaltyID
	if first == "" || s.CanPlay { t.Fatal("penalty not active") }
	if s.BeginPenalty(15) == nil { t.Fatal("overlapping penalty accepted") }
	stored, err := FromMap(s.ToMap())
	if err != nil { t.Fatal(err) }
	if stored.PenaltyID != first { t.Fatal("identity lost during persistence") }
	if err := stored.ReleasePenalty(first); err != nil { t.Fatal(err) }
	if stored.ReleasePenalty(first) == nil { t.Fatal("duplicate release accepted") }
	if err := stored.BeginPenalty(14); err != nil { t.Fatal(err) }
	if stored.PenaltyID == first { t.Fatal("identity reused") }
	if stored.ReleasePenalty(first) == nil || stored.CanPlay { t.Fatal("stale release accepted") }
	if err := stored.ReleasePenalty(stored.PenaltyID); err != nil { t.Fatal(err) }
	if !stored.CanPlay || stored.PenaltyType != 0 || stored.PenaltyID != "" { t.Fatal("penalty not cleared") }
}
