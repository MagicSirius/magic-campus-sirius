package treasurehunt

import (
	"context"
	"fmt"
)

func resolveChestReward(ctx context.Context, state *State, charID int64, rollID string, grant func(context.Context, int64, ChestReward) error) error {
	if err := state.Validate(); err != nil {
		return err
	}
	r := state.PendingRoll
	if r == nil || r.ID != rollID || rollID == "" || r.Reward == nil || !state.CanPlay || state.PenaltyType != 0 || state.PenaltyID != "" || r.Destination == BoardCellCount || grant == nil {
		return fmt.Errorf("treasure hunt: invalid chest claim")
	}
	if err := grant(ctx, charID, *r.Reward); err != nil {
		return err
	}
	state.AtGridNum = r.Destination
	state.SettledRollID = state.PendingRoll.ID
	state.PendingRoll = nil
	return state.Validate()
}

// ClaimChestAtomic uses the same character-locked transaction as completion.
// Grant must use txCtx for every inventory write and must not notify before commit.
func (s *Service) ClaimChestAtomic(ctx context.Context, charID int64, rollID string, grant func(context.Context, int64, ChestReward) error) (*State, error) {
	if s == nil || s.repo == nil || charID <= 0 || rollID == "" || grant == nil {
		return nil, fmt.Errorf("treasure hunt: invalid chest request")
	}
	repo, ok := s.repo.(completionRepository)
	if !ok {
		return nil, fmt.Errorf("treasure hunt: atomic chest repository unavailable")
	}
	return repo.MutateTreasureHuntCompletion(ctx, charID, func(txCtx context.Context, state *State) error {
		return resolveChestReward(txCtx, state, charID, rollID, grant)
	})
}
