// Open-sourced by BaoLT

package pet

import (
	"context"
	cryptorand "crypto/rand"
	"math"
	"math/big"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type petAptitudeRerollConfig struct {
	Aptitude domainpet.AptitudeType
	HighOnly bool
}

type PetAptitudeRerollResult struct {
	Pet            *domainpet.Pet
	AptitudeKey    string
	Before         int
	After          int
	HighOnly       bool
	RemainingStack int
}

var petAptitudeRerollItems = map[int]petAptitudeRerollConfig{
	275:  {Aptitude: domainpet.AptTypeStrength},
	276:  {Aptitude: domainpet.AptTypeAgility},
	277:  {Aptitude: domainpet.AptTypeStamina},
	278:  {Aptitude: domainpet.AptTypeIntelligence},
	279:  {Aptitude: domainpet.AptTypeEnergy},
	1652: {Aptitude: domainpet.AptTypeStrength, HighOnly: true},
	1653: {Aptitude: domainpet.AptTypeAgility, HighOnly: true},
	1654: {Aptitude: domainpet.AptTypeStamina, HighOnly: true},
	1655: {Aptitude: domainpet.AptTypeIntelligence, HighOnly: true},
	1656: {Aptitude: domainpet.AptTypeEnergy, HighOnly: true},
}

func (s *Service) RerollPetAptitude(ctx context.Context, charID, petID, itemID int64) (*PetAptitudeRerollResult, error) {
	if s == nil || s.itemRepo == nil || s.gameDataManager == nil || s.petRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	item, err := s.itemRepo.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if item == nil || item.CharacterID != charID || item.StackCount <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}
	config, ok := petAptitudeRerollItems[item.TemplateID]
	if !ok {
		return nil, pkgerrors.ErrCannotUseItem
	}
	itemTemplate := s.gameDataManager.GetItem(item.TemplateID)
	if itemTemplate == nil || int(itemTemplate.Type) != 507 || int(itemTemplate.UseType) != 4 || int(itemTemplate.PropType) != 2 || int(itemTemplate.ProplNum) != int(config.Aptitude) {
		return nil, pkgerrors.ErrCannotUseItem
	}

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	creature := s.gameDataManager.GetCreature(p.TemplateID)
	if creature == nil {
		return nil, pkgerrors.ErrSystemError
	}

	base := creatureAptitude(creature, config.Aptitude)
	if base <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}
	before := petAptitudeValue(p, config.Aptitude)
	minimum := int(math.Round(float64(base) * 0.8))
	maximum := int(math.Round(float64(base) * 1.2))
	if config.HighOnly {
		minimum = before + 1
	}
	if minimum > maximum {
		return nil, pkgerrors.ErrCannotUseItem
	}
	after, err := randomPetAptitude(minimum, maximum)
	if err != nil {
		return nil, pkgerrors.ErrSystemError
	}

	original := clonePetSnapshot(p)
	setPetAptitudeValue(p, config.Aptitude, after)
	// SetCreatureData overlays the persisted aptitude values so stat
	// recalculation and the Flash DTO use the newly rolled value, not the
	// immutable TBL_CREATURE baseline.
	p.SetCreatureData(creature)
	p.RecalculateStats()
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}

	remaining, err := consumePetRefinementItem(ctx, s.itemRepo, item)
	if err != nil {
		if rollbackErr := s.petRepo.Save(ctx, original); rollbackErr != nil && s.logger != nil {
			s.logger.Error("Failed to rollback pet aptitude after item consumption error",
				zap.Int64("character_id", charID),
				zap.Int64("pet_id", petID),
				zap.Int64("item_id", itemID),
				zap.Error(rollbackErr))
		}
		return nil, err
	}

	return &PetAptitudeRerollResult{
		Pet: p, AptitudeKey: petAptitudeKey(config.Aptitude),
		Before: before, After: after, HighOnly: config.HighOnly,
		RemainingStack: remaining,
	}, nil
}

func creatureAptitude(creature *models.CreatureTemplate, aptitude domainpet.AptitudeType) int {
	switch aptitude {
	case domainpet.AptTypeStrength:
		return int(creature.AptStrength)
	case domainpet.AptTypeAgility:
		return int(creature.AptAgility)
	case domainpet.AptTypeStamina:
		return int(creature.AptStamina)
	case domainpet.AptTypeIntelligence:
		return int(creature.AptIntelligence)
	case domainpet.AptTypeEnergy:
		return int(creature.AptEnergy)
	default:
		return 0
	}
}

func petAptitudeValue(p *domainpet.Pet, aptitude domainpet.AptitudeType) int {
	switch aptitude {
	case domainpet.AptTypeStrength:
		return p.AptStrength
	case domainpet.AptTypeAgility:
		return p.AptAgility
	case domainpet.AptTypeStamina:
		return p.AptStamina
	case domainpet.AptTypeIntelligence:
		return p.AptIntelligence
	case domainpet.AptTypeEnergy:
		return p.AptEnergy
	default:
		return 0
	}
}

func setPetAptitudeValue(p *domainpet.Pet, aptitude domainpet.AptitudeType, value int) {
	switch aptitude {
	case domainpet.AptTypeStrength:
		p.AptStrength = value
	case domainpet.AptTypeAgility:
		p.AptAgility = value
	case domainpet.AptTypeStamina:
		p.AptStamina = value
	case domainpet.AptTypeIntelligence:
		p.AptIntelligence = value
	case domainpet.AptTypeEnergy:
		p.AptEnergy = value
	}
}

func petAptitudeKey(aptitude domainpet.AptitudeType) string {
	switch aptitude {
	case domainpet.AptTypeStrength:
		return "aptStrength"
	case domainpet.AptTypeAgility:
		return "aptAgility"
	case domainpet.AptTypeStamina:
		return "aptStamina"
	case domainpet.AptTypeIntelligence:
		return "aptIntelligence"
	case domainpet.AptTypeEnergy:
		return "aptEnergy"
	default:
		return ""
	}
}

func randomPetAptitude(minimum, maximum int) (int, error) {
	if minimum > maximum {
		return 0, pkgerrors.ErrInvalidInput
	}
	width := int64(maximum-minimum+1)
	offset, err := cryptorand.Int(cryptorand.Reader, big.NewInt(width))
	if err != nil {
		return 0, err
	}
	return minimum + int(offset.Int64()), nil
}

// Keep the repository type explicit at this boundary: refinement consumes
// an owned inventory instance, never a template ID.
var _ domainitem.Repository
