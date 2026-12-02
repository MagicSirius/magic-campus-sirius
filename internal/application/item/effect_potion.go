// Open-sourced by BaoLT

// Potion effect handler heals HP or MP based on template I1/I2 fields
// or falls back to the hardcoded potion lookup table.
package item

import (
	"context"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

type potionEffectHandler struct {
	itemService *Service
}

type petLifeGrantService interface {
	GetPetDetail(ctx context.Context, charID int64, petID int64) (*domainpet.Pet, error)
	Save(ctx context.Context, pet *domainpet.Pet) error
}

type petLoyaltyGrantService interface {
	GetPetDetail(ctx context.Context, charID int64, petID int64) (*domainpet.Pet, error)
	Save(ctx context.Context, pet *domainpet.Pet) error
}

type petExperienceGrantService interface {
	GetPetDetail(ctx context.Context, charID int64, petID int64) (*domainpet.Pet, error)
	GainExperience(ctx context.Context, charID int64, petID int64, amount int64) (*domainpet.Pet, bool, error)
}

type petExperienceItemConfig struct {
	Amount   int64
	MinLevel int
}

// These four consumables have explicit values and pet-level requirements in
// the original item catalog. Keep this registry ID-based so translated names
// never change gameplay.
var petExperienceItems = map[int]petExperienceItemConfig{
	961:  {Amount: 30000},
	962:  {Amount: 150000},
	964:  {Amount: 300000},
	1139: {Amount: 300000},
	1173: {Amount: 3000000},
	1451: {Amount: 100000000},
	1585: {Amount: 300000},
	1586: {Amount: 2000000, MinLevel: 30},
	1587: {Amount: 6400000, MinLevel: 40},
	1836: {Amount: 12500000, MinLevel: 50},
	3339: {Amount: 100000000, MinLevel: 80},
}

var petLoyaltyItems = map[int]int{425: 5, 426: 30, 427: 100}

// Item 1534 explicitly states +10,000 pet lifespan in the original catalog.
// The domain currently models pet lifespan as Pet.Life, capped at MaxLife.
// Original catalog confirms item 1534 grants +10,000; Sirius owner-approved item 1533 at +1,000. Both respect MaxLife.
var petLifeItems = map[int]int{1533: 1000, 1534: 10000}

func IsPetLoyaltyItem(templateID int) bool {
	_, ok := petLoyaltyItems[templateID]
	return ok
}

func IsPetLifeItem(templateID int) bool {
	_, ok := petLifeItems[templateID]
	return ok
}

func IsPetExperienceItem(templateID int) bool {
	_, ok := petExperienceItems[templateID]
	return ok
}

func (h *potionEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	if IsPetLoyaltyItem(int(tpl.ID)) || IsPetLifeItem(int(tpl.ID)) {
		return true
	}
	if int(tpl.UseType) == 3 {
		return true
	}
	_, _, ok := GetPotionHealAmount(int(tpl.ID))
	return ok
}

func (h *potionEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if amount, ok := petLifeItems[int(tpl.ID)]; ok {
		if uctx == nil || uctx.PetID <= 0 || h.itemService == nil || h.itemService.petService == nil {
			return nil, pkgerrors.ErrCannotUseItem
		}
		petService, ok := h.itemService.petService.(petLifeGrantService)
		if !ok { return nil, pkgerrors.ErrCannotUseItem }
		pet, err := petService.GetPetDetail(ctx, char.ID, uctx.PetID)
		if err != nil { return nil, err }
		if pet == nil || pet.Life >= domainpet.MaxLife { return nil, pkgerrors.ErrCannotUseItem }
		pet.Life += amount
		if pet.Life > domainpet.MaxLife { pet.Life = domainpet.MaxLife }
		if err := petService.Save(ctx, pet); err != nil { return nil, err }
		result := NewEffectResult()
		result.UpdatedPets = []*domainpet.Pet{pet}
		return result, nil
	}

	if amount, ok := petLoyaltyItems[int(tpl.ID)]; ok {
		if uctx == nil || uctx.PetID <= 0 || h.itemService == nil || h.itemService.petService == nil {
			return nil, pkgerrors.ErrCannotUseItem
		}
		petService, ok := h.itemService.petService.(petLoyaltyGrantService)
		if !ok {
			return nil, pkgerrors.ErrCannotUseItem
		}
		pet, err := petService.GetPetDetail(ctx, char.ID, uctx.PetID)
		if err != nil {
			return nil, err
		}
		if pet == nil || !pet.AddLoyalty(amount) {
			return nil, pkgerrors.ErrCannotUseItem
		}
		if err := petService.Save(ctx, pet); err != nil {
			return nil, err
		}
		result := NewEffectResult()
		result.UpdatedPets = []*domainpet.Pet{pet}
		return result, nil
	}

	if config, ok := petExperienceItems[int(tpl.ID)]; ok {
		if uctx == nil || uctx.PetID <= 0 || h.itemService == nil || h.itemService.petService == nil {
			return nil, pkgerrors.ErrCannotUseItem
		}
		petService, ok := h.itemService.petService.(petExperienceGrantService)
		if !ok {
			return nil, pkgerrors.ErrCannotUseItem
		}
		// The pet's level restriction is independent of the character's item
		// requirement (ReqLevel), so validate it before applying any experience.
		selectedPet, err := petService.GetPetDetail(ctx, char.ID, uctx.PetID)
		if err != nil {
			return nil, err
		}
		if selectedPet == nil || (config.MinLevel > 0 && selectedPet.Level < config.MinLevel) {
			return nil, pkgerrors.ErrCannotUseItem
		}
		pet, _, err := petService.GainExperience(ctx, char.ID, uctx.PetID, config.Amount)
		if err != nil {
			return nil, err
		}
		if pet == nil {
			return nil, pkgerrors.ErrSystemError
		}
		result := NewEffectResult()
		result.UpdatedPets = []*domainpet.Pet{pet}
		return result, nil
	}

	result := NewEffectResult()

	hpAmount := int(tpl.I1)
	mpAmount := int(tpl.I2)

	if hpAmount == 0 && mpAmount == 0 {
		if amount, kind, ok := GetPotionHealAmount(int(tpl.ID)); ok {
			switch kind {
			case PotionHealHP:
				hpAmount = amount
			case PotionHealMP:
				mpAmount = amount
			}
		}
	}

	if hpAmount > 0 {
		maxHP := char.MaxHP
		if uctx != nil && uctx.EffectiveMaxHP > maxHP {
			maxHP = uctx.EffectiveMaxHP
		}
		missing := maxHP - char.CurrentHP
		if hpAmount > missing {
			hpAmount = missing
		}
		if hpAmount > 0 {
			char.CurrentHP += hpAmount
			result.HPHealed = hpAmount
		}
	}

	if mpAmount > 0 {
		maxMP := char.MaxMP
		if uctx != nil && uctx.EffectiveMaxMP > maxMP {
			maxMP = uctx.EffectiveMaxMP
		}
		missing := maxMP - char.CurrentMP
		if mpAmount > missing {
			mpAmount = missing
		}
		if mpAmount > 0 {
			char.CurrentMP += mpAmount
			result.MPRestored = mpAmount
		}
	}

	if result.HPHealed == 0 && result.MPRestored == 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	return result, nil
}
