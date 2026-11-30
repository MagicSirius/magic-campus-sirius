// Open-sourced by BaoLT

package item

import (
	"context"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

// Luthebao's GamePredef.PET_GROW_ITEM_ADD_EXP values.
// 2144 is the Sirius catalog ID for the same A-grade potion (Luthebao ID 1585).
var petGrowthItemExperience = map[int]int64{
	2144: 300000,
	1585: 300000,
	1586: 2000000,
	1587: 6400000,
	1836: 12500000,
	3339: 100000000,
}

func IsPetExperienceItem(templateID int) bool {
	_, ok := petGrowthItemExperience[templateID]
	return ok
}

type petLifeRestoreService interface {
	GetPetDetail(ctx context.Context, charID int64, petID int64) (*domainpet.Pet, error)
	Save(ctx context.Context, pet *domainpet.Pet) error
}

type petFuncHandler struct {
	itemService *Service
}

func (h *petFuncHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return int(tpl.Type) == 507 || IsPetExperienceItem(int(tpl.ID))
}

func (h *petFuncHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if uctx == nil || uctx.PetID <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	var petService petLifeRestoreService
	if h.itemService != nil && h.itemService.petService != nil {
		if service, ok := h.itemService.petService.(petLifeRestoreService); ok {
			petService = service
		}
	}
	if petService == nil {
		return nil, pkgerrors.ErrCannotUseItem
	}

	pet, err := petService.GetPetDetail(ctx, char.ID, uctx.PetID)
	if err != nil {
		return nil, err
	}

	result := NewEffectResult()
	if exp, growthItem := petGrowthItemExperience[int(tpl.ID)]; growthItem {
		if exp <= 0 || pet.Level >= domainpet.MaxPetLevel {
			return nil, pkgerrors.ErrCannotUseItem
		}
		pet.GainExperience(exp)
	} else {
		restoreAmount := int(tpl.N1)
		if restoreAmount <= 0 {
			restoreAmount = domainpet.MaxLife
		}
		pet.Life += restoreAmount
		if pet.Life > domainpet.MaxLife {
			pet.Life = domainpet.MaxLife
		}
	}

	if err := petService.Save(ctx, pet); err != nil {
		return nil, err
	}
	result.UpdatedPets = []*domainpet.Pet{pet}
	return result, nil
}
