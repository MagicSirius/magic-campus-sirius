// Open-sourced by BaoLT

// PRS fragment exchange. The client help text defines the recipe: three different
// fragment types in the three exchange slots are consumed for one random fragment.
// The fast action repeats that recipe as many times as the smallest stack permits.
package prs

import (
	"context"
	"errors"
	"sort"
)

var ErrInvalidSwapSet = errors.New("prs: coloque três tipos diferentes de fragmento para trocar")

func (s *Service) SwapChip(ctx context.Context, charID int64) (*State, []ChipReward, error) {
	return s.swap(ctx, charID, false)
}

func (s *Service) SwapChipTimes(ctx context.Context, charID int64) (*State, []ChipReward, error) {
	return s.swap(ctx, charID, true)
}

func (s *Service) swap(ctx context.Context, charID int64, all bool) (*State, []ChipReward, error) {
	lock := s.characterLock(charID)
	lock.Lock()
	defer lock.Unlock()

	if _, total := s.drawPool(); total <= 0 {
		return nil, nil, ErrNoChipPool
	}
	if _, err := s.loadEligibleChar(ctx, charID); err != nil {
		return nil, nil, err
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}

	positions := occupiedExcPositions(state.ExcBag)
	if len(positions) != excBagSlots {
		return nil, nil, ErrInvalidSwapSet
	}

	seen := make(map[int]struct{}, excBagSlots)
	sets := int(^uint(0) >> 1)
	for _, pos := range positions {
		slot := state.ExcBag[pos]
		if _, duplicate := seen[slot.ChipID]; duplicate {
			return nil, nil, ErrInvalidSwapSet
		}
		seen[slot.ChipID] = struct{}{}
		if slot.ChipNum < sets {
			sets = slot.ChipNum
		}
	}
	if !all {
		sets = 1
	}
	if sets <= 0 {
		return nil, nil, ErrInvalidSwapSet
	}

	// Work on copies so a full bag or failed draw cannot consume staged fragments.
	newChipBag := make(map[int]ChipSlot, len(state.ChipBag))
	for pos, slot := range state.ChipBag {
		newChipBag[pos] = slot
	}
	newExcBag := make(map[int]ChipSlot, len(state.ExcBag))
	for pos, slot := range state.ExcBag {
		newExcBag[pos] = slot
		slot.ChipNum -= sets
		if slot.ChipNum <= 0 {
			delete(newExcBag, pos)
		} else {
			newExcBag[pos] = slot
		}
	}

	rewards := make([]ChipReward, 0, sets)
	for i := 0; i < sets; i++ {
		chipID, ok := s.drawChip()
		if !ok {
			return nil, nil, ErrNoChipPool
		}
		if !addChipToBag(newChipBag, chipID, 1) {
			return nil, nil, ErrChipBagFull
		}
		rewards = append(rewards, ChipReward{TableID: s.chipTableID(chipID), ID: chipID, Num: 1})
	}

	state.ChipBag = newChipBag
	state.ExcBag = newExcBag
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, nil, err
	}
	return state, mergeRewards(rewards), nil
}

func occupiedExcPositions(bag map[int]ChipSlot) []int {
	positions := make([]int, 0, len(bag))
	for pos, slot := range bag {
		if slot.ChipNum > 0 {
			positions = append(positions, pos)
		}
	}
	sort.Ints(positions)
	return positions
}
