package treasurehunt

import "fmt"

// ResolveFinishRoll records arrival without granting a reward.
func (s *State) ResolveFinishRoll(rollID string) error {
	if err := s.Validate(); err != nil {
		return err
	}
	r := s.PendingRoll
	if r == nil || rollID == "" || r.ID != rollID || r.Destination != BoardCellCount || s.CompletionID != "" || !s.CanPlay || s.PenaltyType != 0 || s.PenaltyID != "" {
		return fmt.Errorf("treasure hunt: invalid finish roll")
	}
	reward, err := drawFinalReward()
	if err != nil {
		return err
	}
	s.CompletionReward = &reward
	s.AtGridNum = BoardCellCount
	s.CompletionID = r.ID
	s.SettledRollID = s.PendingRoll.ID
	s.PendingRoll = nil
	return nil
}

// resetAfterCompletionReward is internal: invoke only within the same
// transaction as a successful reward grant. It does not grant items itself.
func (s *State) resetAfterCompletionReward(completionID string) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if completionID == "" || s.CompletionID != completionID || s.AtGridNum != BoardCellCount {
		return fmt.Errorf("treasure hunt: invalid completion claim")
	}
	s.AtGridNum = 1
	s.CompletionID = ""
	s.CompletionReward = nil
	s.HaveGo = []int{}
	s.NullGridMapData = map[int]int{}
	return nil
}
