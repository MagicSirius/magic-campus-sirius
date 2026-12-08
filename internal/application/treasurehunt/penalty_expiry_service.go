package treasurehunt

import (
 "context"
 "fmt"
 "time"
)

// ExpirePenaltyAtomic reports a release only after the transaction commits.
// A delayed timer for an older penalty must not release a newer one.
func (s *Service) ExpirePenaltyAtomic(ctx context.Context, charID int64, expectedID string, now time.Time) (*State, bool, error) {
 if s == nil || s.repo == nil || charID <= 0 || expectedID == "" {
  return nil, false, fmt.Errorf("treasure hunt: invalid expiry request")
 }
 repo, ok := s.repo.(atomicStateRepository)
 if !ok { return nil, false, fmt.Errorf("treasure hunt: atomic expiry unavailable") }
 released := false
 state, err := repo.MutateTreasureHuntState(ctx, charID, func(state *State) error {
  released = false
  if state.PenaltyID != expectedID || state.CanPlay { return nil }
  if err := state.ExpirePenalty(now); err != nil { return err }
  released = state.CanPlay
  return nil
 })
 if err != nil { return nil, false, err }
 return state, released, nil
}
