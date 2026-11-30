// Open-sourced by BaoLT

package pet

import (
	"context"
	cryptorand "crypto/rand"
	"math/big"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type petSkillFoodConfig struct {
	PetTemplateIDs []int
	SkillIDs       []int
}

// The allowed pet templates and skill IDs are sourced from
// TBL_CREATURE_SKILL and the descriptions of the corresponding food items.
var petSkillFoodItems = map[int]petSkillFoodConfig{
	2544: {PetTemplateIDs: []int{876, 1422}, SkillIDs: []int{5133, 5144}},
	2793: {PetTemplateIDs: []int{903, 1423}, SkillIDs: []int{5363, 5366}},
	3401: {PetTemplateIDs: []int{1177, 1427}, SkillIDs: []int{5827, 5824}},
	3623: {PetTemplateIDs: []int{1270, 1428}, SkillIDs: []int{5947, 5944}},
	4191: {PetTemplateIDs: []int{1672, 1677}, SkillIDs: []int{6361, 6358}},
	5234: {PetTemplateIDs: []int{2071, 2072}, SkillIDs: []int{6626, 6635}},
	5938: {PetTemplateIDs: []int{2145, 2146}, SkillIDs: []int{6721, 6751}},
	6133: {PetTemplateIDs: []int{2221, 2222}, SkillIDs: []int{6842, 6845}},
	6500: {PetTemplateIDs: []int{2249, 2250}, SkillIDs: []int{6929, 6932}},
	6584: {PetTemplateIDs: []int{2273, 2274}, SkillIDs: []int{6959, 6962}},
	6707: {PetTemplateIDs: []int{735, 1418}, SkillIDs: []int{4042}},
	6717: {PetTemplateIDs: []int{776, 851, 1419}, SkillIDs: []int{4739}},
	6898: {PetTemplateIDs: []int{722, 1421}, SkillIDs: []int{4017}},
}

func IsPetSkillFoodItem(templateID int) bool {
	_, ok := petSkillFoodItems[templateID]
	return ok
}

// LearnSkillFromFood teaches the selected pet one of the skill(s) registered
// for that food. If one candidate is already known, the other eligible skill
// is selected. The item is consumed only after the pet save succeeds.
func (s *Service) LearnSkillFromFood(ctx context.Context, charID int64, petID int64, itemID int64) (*PetSkillBookResult, error) {
	if s == nil || s.itemRepo == nil || s.gameDataManager == nil || s.petRepo == nil {
		return nil, errors.ErrSystemError
	}

	bookItem, err := s.itemRepo.FindByID(ctx, itemID)
	if err != nil {
		if errors.Is(err, errors.ErrItemNotFound) || errors.Is(err, errors.ErrNotFound) {
			return nil, newPetSkillBookError(PetSkillBookFailureInput, -1, err)
		}
		return nil, err
	}
	if bookItem == nil || bookItem.CharacterID != charID || bookItem.StackCount <= 0 {
		return nil, newPetSkillBookError(PetSkillBookFailureInput, -1, nil)
	}

	config, ok := petSkillFoodItems[bookItem.TemplateID]
	if !ok {
		return nil, newPetSkillBookError(PetSkillBookFailureBook, bookItem.StackCount, nil)
	}

	foodTemplate := s.gameDataManager.GetItem(bookItem.TemplateID)
	if foodTemplate == nil || int(foodTemplate.Type) != 550 || int(foodTemplate.UseType) != 2 {
		return nil, newPetSkillBookError(PetSkillBookFailureBook, bookItem.StackCount, nil)
	}

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return nil, newPetSkillBookError(PetSkillBookFailureInput, bookItem.StackCount, err)
		}
		return nil, err
	}
	if !petTemplateAllowed(p.TemplateID, config.PetTemplateIDs) {
		return nil, newPetSkillBookError(PetSkillBookFailureBook, bookItem.StackCount, nil)
	}

	requiredQuality := int(foodTemplate.ProplNum)
	if requiredQuality > 0 && s.petSkillQualityLevel(p) < requiredQuality {
		return nil, newPetSkillBookError(PetSkillBookFailureBook, bookItem.StackCount, nil)
	}

	eligibleSkills := make([]int, 0, len(config.SkillIDs))
	for _, skillID := range config.SkillIDs {
		skill := s.gameDataManager.GetSkill(skillID)
		if skill == nil {
			return nil, newPetSkillBookError(PetSkillBookFailureBook, bookItem.StackCount, nil)
		}
		if !s.petHasConflictingSkill(p, skill) {
			eligibleSkills = append(eligibleSkills, skillID)
		}
	}
	if len(eligibleSkills) == 0 {
		return nil, newPetSkillBookError(PetSkillBookFailureLearn, bookItem.StackCount, nil)
	}

	selectedSkillID := eligibleSkills[0]
	if len(eligibleSkills) > 1 {
		index, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(len(eligibleSkills))))
		if err != nil {
			return nil, errors.ErrSystemError
		}
		selectedSkillID = eligibleSkills[int(index.Int64())]
	}

	slot, ok := firstAvailablePetSkillSlot(p)
	if !ok {
		return nil, newPetSkillBookError(PetSkillBookFailureLearn, bookItem.StackCount, nil)
	}

	originalPet := clonePetSnapshot(p)
	setPetSkillSlotValue(p, slot, selectedSkillID)
	s.syncPetSkillBonuses(p)
	p.RecalculateStats()

	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}

	remainingStack, err := s.consumePetSkillBookItem(ctx, bookItem)
	if err != nil {
		if rollbackErr := s.petRepo.Save(ctx, originalPet); rollbackErr != nil && s.logger != nil {
			s.logger.Error("Failed to rollback pet after special skill food consume error",
				zap.Int64("character_id", charID),
				zap.Int64("pet_id", petID),
				zap.Int64("item_id", itemID),
				zap.Error(rollbackErr))
		}
		return nil, err
	}

	if s.logger != nil {
		s.logger.Info("Pet learned skill from special food",
			zap.Int64("character_id", charID),
			zap.Int64("pet_id", petID),
			zap.Int64("item_id", itemID),
			zap.Int("skill_id", selectedSkillID),
			zap.Int("slot", slot))
	}

	return &PetSkillBookResult{
		Pet:            p,
		Slot:           slot,
		SlotKey:        petSkillSlotKey(slot),
		SkillID:        selectedSkillID,
		RemainingStack: remainingStack,
	}, nil
}

func petTemplateAllowed(templateID int64, allowed []int) bool {
	for _, allowedID := range allowed {
		if int(templateID) == allowedID {
			return true
		}
	}
	return false
}

// Keep the domain item import used in this file to make the item ownership
// contract explicit for the compiler and future item repository changes.
var _ = (*domainitem.Item)(nil)
