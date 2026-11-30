package pet

import (
	"context"
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

var petSkillUpgradeBookByQuality = map[int]int{
	1: 1365,
	2: 1366,
	3: 1367,
}

type PetSkillUpgradeResult struct {
	Pet             *domainpet.Pet
	Slot            int
	SlotKey         string
	SkillID         int
	BookTemplateID  int
	BooksConsumed   int
	RemainingStack  int
}

// UpgradePetSkill follows the Flash PetPanel.petUpSkill contract. The client
// sends a 1-based pet skill slot; book tier is selected by pet qLevel and
// quantity is 1 for level 1 -> 2, or 3 for level 2 -> 3.
func (s *Service) UpgradePetSkill(ctx context.Context, charID, petID int64, slot int) (*PetSkillUpgradeResult, error) {
	if s == nil || s.petRepo == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}
	if slot < 1 || slot > domainpet.TotalPetSkillSlots {
		return nil, pkgerrors.ErrInvalidInput
	}

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	ensurePetSkillSlots(p)
	currentID := petSkillSlotValue(p, slot)
	if currentID <= 0 {
		return nil, pkgerrors.ErrInvalidInput
	}
	current := s.gameDataManager.GetSkill(currentID)
	if current == nil {
		return nil, fmt.Errorf("pet skill %d not found", currentID)
	}
	level := int(current.Level)
	if level < 1 || level >= 3 {
		return nil, fmt.Errorf("pet skill already at maximum level")
	}

	bookTemplateID, ok := petSkillUpgradeBookByQuality[s.petSkillQualityLevel(p)]
	if !ok {
		return nil, fmt.Errorf("unsupported pet quality level %d", s.petSkillQualityLevel(p))
	}
	bookCount := 1
	if level == 2 {
		bookCount = 3
	}
	bookTemplate := s.gameDataManager.GetItem(bookTemplateID)
	if bookTemplate == nil || int(bookTemplate.Type) != 550 || int(bookTemplate.UseType) != 4 {
		return nil, fmt.Errorf("pet skill upgrade book %d is not configured as a pet training book", bookTemplateID)
	}

	next := s.findNextPetSkillLevel(current)
	if next == nil {
		return nil, fmt.Errorf("next level for pet skill %d not found", currentID)
	}

	items, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeBag)
	if err != nil {
		return nil, err
	}
	var book *domainitem.Item
	for _, candidate := range items {
		if candidate != nil && candidate.TemplateID == bookTemplateID && candidate.StackCount >= bookCount {
			book = candidate
			break
		}
	}
	if book == nil {
		return nil, fmt.Errorf("not enough pet skill upgrade books: item %d x%d", bookTemplateID, bookCount)
	}

	originalPet := clonePetSnapshot(p)
	setPetSkillSlotValue(p, slot, next.GetID())
	s.syncPetSkillBonuses(p)
	p.RecalculateStats()
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}

	remaining := book.StackCount - bookCount
	if remaining == 0 {
		err = s.itemRepo.Delete(ctx, book.ID)
	} else {
		err = s.itemRepo.UpdateStack(ctx, book.ID, remaining)
	}
	if err != nil {
		if rollbackErr := s.petRepo.Save(ctx, originalPet); rollbackErr != nil && s.logger != nil {
			s.logger.Error("Failed to rollback pet skill upgrade after book consumption failed",
				zap.Int64("character_id", charID),
				zap.Int64("pet_id", petID),
				zap.Int("slot", slot),
				zap.Error(rollbackErr))
		}
		return nil, err
	}

	if s.logger != nil {
		s.logger.Info("Pet skill upgraded",
			zap.Int64("character_id", charID),
			zap.Int64("pet_id", petID),
			zap.Int("slot", slot),
			zap.Int("old_skill_id", currentID),
			zap.Int("new_skill_id", next.GetID()),
			zap.Int("book_template_id", bookTemplateID),
			zap.Int("books_consumed", bookCount))
	}
	return &PetSkillUpgradeResult{
		Pet: p, Slot: slot, SlotKey: petSkillSlotKey(slot),
		SkillID: next.GetID(), BookTemplateID: bookTemplateID,
		BooksConsumed: bookCount, RemainingStack: remaining,
	}, nil
}

func (s *Service) findNextPetSkillLevel(current *models.SkillTemplate) *models.SkillTemplate {
	if s == nil || s.gameDataManager == nil || current == nil {
		return nil
	}
	for _, candidate := range s.gameDataManager.GetAllSkills() {
		if candidate == nil || int(candidate.Level) != int(current.Level)+1 {
			continue
		}
		if current.CodeName != "" {
			if candidate.CodeName != current.CodeName {
				continue
			}
		} else if candidate.Name != current.Name {
			continue
		}
		if candidate.UseEnv != current.UseEnv || candidate.CreKind != current.CreKind {
			continue
		}
		return candidate
	}
	return nil
}
