// Open-sourced by BaoLT
//
// Collection rules recovered from the original Divine Beast Soul client and the
// game's published system guide:
//   - free collection: one Collection Guide, 10% fragment chance;
//   - paid collection: 148 gold, 25 Soul Stones, 20% fragment chance;
//   - a failed paid draw grants 148 Soul Crystals;
//   - six paid draws cost 888 gold, grant 25 stones each, guarantee at least one
//     fragment, and award no more than three fragments.
//
// Fragment identity weights are not present in TBL_PRS_CHIP, so the existing
// tunable chipDrawWeights table remains the only unverified distribution assumption.
package prs

import (
	"context"
	"errors"
	"fmt"
	"sort"

	domainchar "mcgame-server/internal/domain/character"

	"go.uber.org/zap"
)

const (
	goldCollectCost         = 148
	goldCollectSixCost      = 888
	goldCollectSixQty       = 6
	maxFragmentsPerSixDraw  = 3
	freeFragmentChance      = 10
	paidFragmentChance      = 20
	soulStonesPerCollection = 25
	soulCrystalsPerMiss     = 148
	collectionGuidePerFree  = 1
)

var (
	ErrInsufficientGold  = errors.New("prs: não há ouro suficiente")
	ErrNoCollectionGuide = errors.New("prs: não há Orvalhos de Coleta suficientes")
	ErrNoChipPool        = errors.New("prs: não há fragmentos cadastrados para sorteio")
)

var chipDrawWeights = map[int]int{
	1: 1, 2: 1, 3: 1, 4: 1, 5: 1,
	6: 1, 7: 1, 8: 1, 9: 1, 10: 1,
}

type weightedChip struct {
	id     int
	weight int
}

func (s *Service) drawPool() ([]weightedChip, int) {
	ids := make([]int, 0, len(chipDrawWeights))
	for id := range chipDrawWeights {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	pool := make([]weightedChip, 0, len(ids))
	total := 0
	for _, id := range ids {
		weight := chipDrawWeights[id]
		if weight <= 0 || s.gameData == nil || s.gameData.GetPrsChip(id) == nil {
			continue
		}
		pool = append(pool, weightedChip{id: id, weight: weight})
		total += weight
	}
	return pool, total
}

func (s *Service) drawChip() (int, bool) {
	pool, total := s.drawPool()
	if total <= 0 {
		return 0, false
	}
	roll := s.randomIntn(total)
	for _, wc := range pool {
		roll -= wc.weight
		if roll < 0 {
			return wc.id, true
		}
	}
	return pool[len(pool)-1].id, true
}

func (s *Service) drawChipWithChance(chance int) (int, bool, error) {
	if s.randomIntn(100) >= chance {
		return 0, false, nil
	}
	id, ok := s.drawChip()
	if !ok {
		return 0, false, ErrNoChipPool
	}
	return id, true, nil
}

func (s *Service) chipTableID(chipID int) int {
	if tpl := s.gameData.GetPrsChip(chipID); tpl != nil {
		return tpl.TableID()
	}
	return 0
}

func (s *Service) FreeCollect(ctx context.Context, charID int64) (*State, []ChipReward, error) {
	lock := s.characterLock(charID)
	lock.Lock()
	defer lock.Unlock()
	if s.txRunner == nil {
		return s.FreeCollectLocked(ctx, charID)
	}
	var state *State
	var rewards []ChipReward
	err := s.txRunner.RunInCharacterTransaction(ctx, charID, func(ctx context.Context) error {
		var err error
		state, rewards, err = s.FreeCollectLocked(ctx, charID)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return state, rewards, nil
}

func (s *Service) FreeCollectLocked(ctx context.Context, charID int64) (*State, []ChipReward, error) {

	if _, total := s.drawPool(); total <= 0 {
		return nil, nil, ErrNoChipPool
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	char, err := s.loadEligibleChar(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	if char.RealSoulWater < collectionGuidePerFree {
		return nil, nil, ErrNoCollectionGuide
	}

	newBag := cloneChipBag(state.ChipBag)
	chipID, gotFragment, err := s.drawChipWithChance(freeFragmentChance)
	if err != nil {
		return nil, nil, err
	}
	rewards := make([]ChipReward, 0, 1)
	if gotFragment {
		if !addChipToBag(newBag, chipID, 1) {
			return nil, nil, ErrChipBagFull
		}
		rewards = append(rewards, ChipReward{TableID: s.chipTableID(chipID), ID: chipID, Num: 1})
	}
	state.ChipBag = newBag

	if err := s.commitCollection(ctx, charID, char, 0, collectionGuidePerFree, soulStonesPerCollection, 0, state); err != nil {
		return nil, nil, err
	}
	return state, rewards, nil
}

func (s *Service) GoldCollect(ctx context.Context, charID int64) (*State, []ChipReward, error) {
	return s.goldCollect(ctx, charID, goldCollectCost, 1, false)
}

func (s *Service) GoldCollectThree(ctx context.Context, charID int64) (*State, []ChipReward, error) {
	return s.goldCollect(ctx, charID, goldCollectSixCost, goldCollectSixQty, true)
}

func (s *Service) goldCollect(ctx context.Context, charID int64, cost, qty int, guaranteeOne bool) (*State, []ChipReward, error) {
	lock := s.characterLock(charID)
	lock.Lock()
	defer lock.Unlock()
	if s.txRunner == nil {
		return s.goldCollectLocked(ctx, charID, cost, qty, guaranteeOne)
	}
	var state *State
	var rewards []ChipReward
	err := s.txRunner.RunInCharacterTransaction(ctx, charID, func(ctx context.Context) error {
		var err error
		state, rewards, err = s.goldCollectLocked(ctx, charID, cost, qty, guaranteeOne)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return state, rewards, nil
}

func (s *Service) goldCollectLocked(ctx context.Context, charID int64, cost, qty int, guaranteeOne bool) (*State, []ChipReward, error) {

	if _, total := s.drawPool(); total <= 0 {
		return nil, nil, ErrNoChipPool
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	char, err := s.loadEligibleChar(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	if char.Gold < int64(cost) {
		return nil, nil, ErrInsufficientGold
	}

	newBag := cloneChipBag(state.ChipBag)
	rewards := make([]ChipReward, 0, maxFragmentsPerSixDraw)
	fragmentCount := 0
	for i := 0; i < qty; i++ {
		chipID, gotFragment, err := s.drawChipWithChance(paidFragmentChance)
		if err != nil {
			return nil, nil, err
		}
		if gotFragment && (!guaranteeOne || fragmentCount < maxFragmentsPerSixDraw) && fragmentCount < maxFragmentsPerSixDraw {
			if !addChipToBag(newBag, chipID, 1) {
				return nil, nil, ErrChipBagFull
			}
			rewards = append(rewards, ChipReward{TableID: s.chipTableID(chipID), ID: chipID, Num: 1})
			fragmentCount++
		}
	}
	if guaranteeOne && fragmentCount == 0 {
		chipID, ok := s.drawChip()
		if !ok {
			return nil, nil, ErrNoChipPool
		}
		if !addChipToBag(newBag, chipID, 1) {
			return nil, nil, ErrChipBagFull
		}
		rewards = append(rewards, ChipReward{TableID: s.chipTableID(chipID), ID: chipID, Num: 1})
		fragmentCount = 1
	}

	misses := qty - fragmentCount
	state.ChipBag = newBag
	if err := s.commitCollection(ctx, charID, char, int64(cost), 0, qty*soulStonesPerCollection, misses*soulCrystalsPerMiss, state); err != nil {
		return nil, nil, err
	}
	if s.txRunner != nil && s.pmExpService == nil {
		return nil, nil, fmt.Errorf("prs: diamond experience service unavailable")
	}
	if s.pmExpService != nil {
		if _, err := s.pmExpService.ChangePMExp(ctx, charID, int64(cost)); err != nil {
			if s.txRunner != nil {
				return nil, nil, fmt.Errorf("prs: grant diamond experience: %w", err)
			}
			s.logger.Error("prs: failed to grant diamond experience", zap.Int64("char_id", charID), zap.Int("gold_spent", cost), zap.Error(err))
		}
	}
	return state, mergeRewards(rewards), nil
}

func (s *Service) commitCollection(ctx context.Context, charID int64, char *domainchar.Character, goldCost int64, guideCost, stoneReward, crystalReward int, state *State) error {
	original := *char
	if goldCost > 0 {
		char.Gold -= goldCost
	}
	if guideCost > 0 {
		if err := char.DeductCurrency(domainchar.CurrencyRealSoulWater, guideCost); err != nil {
			return ErrNoCollectionGuide
		}
	}
	if stoneReward > 0 {
		if err := char.AddCurrency(domainchar.CurrencyRealSoulStone, stoneReward); err != nil {
			return fmt.Errorf("prs: grant soul stones: %w", err)
		}
	}
	if crystalReward > 0 {
		if err := char.AddCurrency(domainchar.CurrencyRealSoulCrystal, crystalReward); err != nil {
			return fmt.Errorf("prs: grant soul crystals: %w", err)
		}
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		*char = original
		return fmt.Errorf("prs: update collection currencies: %w", err)
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		*char = original
		if s.txRunner != nil {
			return err
		}
		if rollbackErr := s.charRepo.Update(ctx, char); rollbackErr != nil && s.logger != nil {
			s.logger.Error("prs: failed to roll back collection currencies after state save failure",
				zap.Int64("char_id", charID), zap.Error(rollbackErr))
		}
		return err
	}
	return nil
}

func cloneChipBag(source map[int]ChipSlot) map[int]ChipSlot {
	clone := make(map[int]ChipSlot, len(source))
	for pos, slot := range source {
		clone[pos] = slot
	}
	return clone
}

func mergeRewards(rewards []ChipReward) []ChipReward {
	if len(rewards) <= 1 {
		return rewards
	}
	index := map[int]int{}
	merged := make([]ChipReward, 0, len(rewards))
	for _, r := range rewards {
		if pos, ok := index[r.ID]; ok {
			merged[pos].Num += r.Num
			continue
		}
		index[r.ID] = len(merged)
		merged = append(merged, r)
	}
	return merged
}
