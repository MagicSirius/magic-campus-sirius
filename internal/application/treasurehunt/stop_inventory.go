package treasurehunt

import (
	"context"
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
)

// ResolveStopInventoryAtomic resolves supported stops and grants reserved chest
// rewards in the same transaction. Items are returned only after commit.
func (s *Service) ResolveStopInventoryAtomic(ctx context.Context, charID int64, inventory chestInventory) (*State, *domainitem.Item, error) {
	if s == nil || s.repo == nil || charID <= 0 || inventory == nil {
		return nil, nil, fmt.Errorf("treasure hunt: invalid inventory stop request")
	}
	repo, ok := s.repo.(completionRepository)
	if !ok {
		return nil, nil, fmt.Errorf("treasure hunt: atomic inventory stop unavailable")
	}
	var granted *domainitem.Item
	state, err := repo.MutateTreasureHuntCompletion(ctx, charID, func(txCtx context.Context, state *State) error {
		if err := state.Validate(); err != nil {
			return err
		}
		r := state.PendingRoll
		if r == nil || r.Reward == nil || r.Destination == BoardCellCount {
			return resolveSupportedStop(state)
		}
		return resolveChestReward(txCtx, state, charID, r.ID, func(ctx context.Context, id int64, reward ChestReward) error {
			if reward.Quantity != 1 {
				return fmt.Errorf("treasure hunt: invalid reward quantity")
			}
			var err error
			if reward.MaterialLevel != 0 {
				granted, err = inventory.GrantTreasureMaterial(ctx, id, reward.ItemID, reward.MaterialLevel, false)
			} else {
				if reward.ItemID != 5298 && reward.ItemID != 2335 {
					return fmt.Errorf("treasure hunt: invalid chest item")
				}
				granted, err = inventory.AddItemToSlot(ctx, id, reward.ItemID, domainitem.ItemTypeConsumable, 1, reward.ItemID == 5298, domainitem.SlotTypeBag)
			}
			if err != nil {
				return err
			}
			if granted == nil {
				return fmt.Errorf("treasure hunt: missing granted item")
			}
			return nil
		})
	})
	if err != nil {
		return nil, nil, err
	}
	return state, granted, nil
}
