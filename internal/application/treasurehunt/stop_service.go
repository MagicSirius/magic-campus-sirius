package treasurehunt

import (
	"context"
	"crypto/rand"
	"math/big"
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
	// Inactive original minigame: settle the landing without extra effects.
	if event == 13 && r.Reward == nil {
		if !state.CanPlay || state.PenaltyType != 0 || state.PenaltyID != "" {
			return fmt.Errorf("treasure hunt: movement blocked")
		}
		state.AtGridNum = r.Destination
		state.PendingRoll = nil
		return state.Validate()
	}
	// Sirius rule: uniform transfer to an interior cell other than the landing cell.
	if event == 11 && r.Reward == nil {
		if !state.CanPlay || state.PenaltyType != 0 || state.PenaltyID != "" {
			return fmt.Errorf("treasure hunt: movement blocked")
		}
		n, err := rand.Int(rand.Reader, big.NewInt(int64(BoardCellCount-3)))
		if err != nil {
			return err
		}
		destination := int(n.Int64()) + 2
		if destination >= r.Destination {
			destination++
		}
		state.AtGridNum = destination
		state.PendingRoll = nil
		return state.Validate()
	}
	// Record 15 (callback 13) returns the token to the start.
	if event == 15 && r.Reward == nil {
		if !state.CanPlay || state.PenaltyType != 0 || state.PenaltyID != "" {
			return fmt.Errorf("treasure hunt: movement blocked")
		}
		state.AtGridNum = 1
		state.PendingRoll = nil
		return state.Validate()
	}
	// TBL_MEVENT_TYPE records 16–19 map to callback types 14–17.
	if event >= 16 && event <= 19 && r.Reward == nil {
		if err := state.BeginPenalty(event - 2); err != nil {
			return err
		}
		state.AtGridNum = r.Destination
		state.PendingRoll = nil
		return state.Validate()
	}
	return fmt.Errorf("treasure hunt: destination effect not supported by stop resolver")
}
