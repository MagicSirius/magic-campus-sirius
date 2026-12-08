package treasurehunt

import (
	"context"
	"fmt"
)

// ResolveStopAtomic resolves supported destinations under the character lock.
// Unsupported effects retain the pending roll for later recovery.
func (s *Service) ResolveStopAtomic(ctx context.Context, charID int64) (*State, error) {
	if s == nil || s.repo == nil || charID <= 0 {
		return nil, fmt.Errorf("treasure hunt: invalid stop request")
	}
	repo, ok := s.repo.(atomicStateRepository)
	if !ok {
		return nil, fmt.Errorf("treasure hunt: atomic stop repository unavailable")
	}
	return repo.MutateTreasureHuntState(ctx, charID, resolveSupportedStop)
}

func resolveSupportedStop(state *State) error {
	if err := state.Validate(); err != nil {
		return err
	}
	r := state.PendingRoll
	if r == nil {
		return nil
	}
	if r.Destination == BoardCellCount {
		return state.ResolveFinishRoll(r.ID)
	}
	event, err := state.CellEventID(r.Destination)
	if err != nil {
		return err
	}
	if event == 3 && r.Reward == nil {
		return state.ResolvePathRoll(r.ID, event)
	}
	return fmt.Errorf("treasure hunt: destination effect not supported by stop resolver")
}
