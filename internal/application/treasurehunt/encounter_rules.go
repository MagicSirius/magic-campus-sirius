package treasurehunt

import "fmt"

// EncounterDifficulty identifies Sirius encounter tiers, not original monster IDs.
func EncounterDifficulty(event int) (int, error) {
	if event < 7 || event > 10 {
		return 0, fmt.Errorf("treasure hunt: invalid encounter")
	}
	return event - 6, nil
}

// ResolveEncounterResult is for trusted combat completion only, never client input.
// The caller must verify the battle identity and persist this transition atomically.
func (s *State) ResolveEncounterResult(rollID string, victory bool) error {
	if err := s.Validate(); err != nil {
		return err
	}
	r := s.PendingRoll
	if r == nil || r.ID != rollID || rollID == "" || r.Reward != nil || r.Destination == BoardCellCount || !s.CanPlay || s.PenaltyType != 0 || s.PenaltyID != "" {
		return fmt.Errorf("treasure hunt: invalid encounter result")
	}
	event, err := s.CellEventID(r.Destination)
	if err != nil {
		return err
	}
	if _, err := EncounterDifficulty(event); err != nil {
		return err
	}
	if !victory {
		if err := s.BeginPenalty(1); err != nil {
			return err
		}
	}
	s.AtGridNum = r.Destination
	s.SettledRollID = s.PendingRoll.ID
	s.PendingRoll = nil
	return s.Validate()
}
