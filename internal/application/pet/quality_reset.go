// Open-sourced by BaoLT

package pet

import (
	"context"
	cryptorand "crypto/rand"
	"math"
	"math/big"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const petQualityResetItemID = 1870

type PetQualityResetResult struct {
	Pet            *domainpet.Pet
	Before         float64
	After          float64
	RemainingStack int
}

// ResetPetQuality rerolls the pet's base grow rate without changing its
// Flash-defined color tier. The client derives pet color from growRate using
// Basic.colorByGrowRate and PET_GROWRATE_NUM.
func (s *Service) ResetPetQuality(ctx context.Context, charID, petID, itemID int64) (*PetQualityResetResult, error) {
	if s == nil || s.itemRepo == nil || s.gameDataManager == nil || s.petRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	if itemID <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	item, err := s.itemRepo.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if item == nil || item.CharacterID != charID || item.TemplateID != petQualityResetItemID || item.StackCount <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	template := s.gameDataManager.GetItem(item.TemplateID)
	if template == nil || int(template.Type) != 507 || int(template.UseType) != 4 || int(template.PropType) != 4 || int(template.ProplNum) != 1 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	before := p.GrowRate
	if isMaxPetGrowRate(before) {
		return nil, pkgerrors.ErrCannotUseItem
	}
	after, err := randomGrowRateInSameColor(before)
	if err != nil {
		return nil, pkgerrors.ErrSystemError
	}

	original := clonePetSnapshot(p)
	p.GrowRate = after
	p.RecalculateStats()
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}

	remaining, err := consumePetRefinementItem(ctx, s.itemRepo, item)
	if err != nil {
		if rollbackErr := s.petRepo.Save(ctx, original); rollbackErr != nil && s.logger != nil {
			s.logger.Error("Failed to rollback pet quality after item consumption error",
				zap.Int64("character_id", charID),
				zap.Int64("pet_id", petID),
				zap.Int64("item_id", itemID),
				zap.Error(rollbackErr))
		}
		return nil, err
	}

	return &PetQualityResetResult{Pet: p, Before: before, After: after, RemainingStack: remaining}, nil
}

// The Flash panel disables the reset button when growRate is exactly one of
// the upper thresholds for green, blue, purple, or orange pets.
func isMaxPetGrowRate(rate float64) bool {
	for _, threshold := range domainpet.PetGrowRateBands[1:] {
		if math.Abs(rate-threshold) < 0.0000001 {
			return true
		}
	}
	return false
}

func randomGrowRateInSameColor(current float64) (float64, error) {
	tier := domainpet.ColorByGrowRate(current)
	if tier < 0 || tier >= len(domainpet.PetGrowRateBands) {
		return 0, pkgerrors.ErrInvalidInput
	}

	lowerMilli := int64(1)
	if tier > 0 {
		lowerMilli = int64(math.Floor(domainpet.PetGrowRateBands[tier-1]*1000)) + 1
	}
	upperMilli := int64(math.Round(domainpet.PetGrowRateBands[tier] * 1000))
	if upperMilli < lowerMilli {
		return 0, pkgerrors.ErrInvalidInput
	}

	width := upperMilli - lowerMilli + 1
	for attempt := 0; attempt < 8; attempt++ {
		offset, err := cryptorand.Int(cryptorand.Reader, big.NewInt(width))
		if err != nil {
			return 0, err
		}
		candidate := float64(lowerMilli+offset.Int64()) / 1000
		if candidate != current {
			return candidate, nil
		}
	}
	return 0, pkgerrors.ErrSystemError
}

func consumePetRefinementItem(ctx context.Context, repo domainitem.Repository, item *domainitem.Item) (int, error) {
	if repo == nil || item == nil || item.StackCount <= 0 {
		return 0, pkgerrors.ErrInvalidInput
	}
	remaining := item.StackCount - 1
	if remaining == 0 {
		if err := repo.Delete(ctx, item.ID); err != nil {
			return 0, err
		}
		return 0, nil
	}
	if err := repo.UpdateStack(ctx, item.ID, remaining); err != nil {
		return item.StackCount, err
	}
	return remaining, nil
}
