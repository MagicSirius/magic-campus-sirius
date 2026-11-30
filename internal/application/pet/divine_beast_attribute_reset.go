// Open-sourced by BaoLT

package pet

import (
	"context"
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const divineBeastAttributeResetItemID = 1526

var distributedAptitudeLedger = []struct {
	key string
	get func(*domainpet.Pet) int
	set func(*domainpet.Pet, int)
}{
	{
		key: "distributedAptStrength",
		get: func(p *domainpet.Pet) int { return p.AptStrengthEx },
		set: func(p *domainpet.Pet, value int) { p.AptStrengthEx = value },
	},
	{
		key: "distributedAptAgility",
		get: func(p *domainpet.Pet) int { return p.AptAgilityEx },
		set: func(p *domainpet.Pet, value int) { p.AptAgilityEx = value },
	},
	{
		key: "distributedAptStamina",
		get: func(p *domainpet.Pet) int { return p.AptStaminaEx },
		set: func(p *domainpet.Pet, value int) { p.AptStaminaEx = value },
	},
	{
		key: "distributedAptIntelligence",
		get: func(p *domainpet.Pet) int { return p.AptIntelligenceEx },
		set: func(p *domainpet.Pet, value int) { p.AptIntelligenceEx = value },
	},
	{
		key: "distributedAptEnergy",
		get: func(p *domainpet.Pet) int { return p.AptEnergyEx },
		set: func(p *domainpet.Pet, value int) { p.AptEnergyEx = value },
	},
}

type DivineBeastAttributeResetResult struct {
	Pet            *domainpet.Pet
	ReturnedPoints int
	RemainingStack int
}

// ResetDivineBeastAttributePoints returns allocated points to the free pool.
// It only subtracts aptitude bonuses that were explicitly recorded as
// distributed by AllocateAttributePoints; cultivation and other bonuses stay.
func (s *Service) ResetDivineBeastAttributePoints(ctx context.Context, charID, petID, itemID int64) (*DivineBeastAttributeResetResult, error) {
	if s == nil || s.petRepo == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}
	if itemID <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	item, err := s.itemRepo.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if item == nil || item.CharacterID != charID || item.TemplateID != divineBeastAttributeResetItemID || item.StackCount <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	itemTemplate := s.gameDataManager.GetItem(item.TemplateID)
	if itemTemplate == nil || int(itemTemplate.Type) != 507 || int(itemTemplate.UseType) != 4 || int(itemTemplate.PropType) != 1 || int(itemTemplate.ProplNum) != 1 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	creature := s.gameDataManager.GetCreature(p.TemplateID)
	if creature == nil || int(creature.ClassIds) != 10 {
		return nil, pkgerrors.ErrCannotUseItem
	}
	if p.DistributedAttrPoints <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	allocations, tracked, err := distributedAptitudeAllocations(p)
	if err != nil {
		return nil, err
	}
	if !tracked && hasAnyExtraAptitude(p) {
		// Legacy records may combine distributed points with cultivation
		// bonuses in Apt*Ex. Refuse to erase either source when they cannot
		// be distinguished safely.
		return nil, pkgerrors.ErrCannotUseItem
	}

	original := clonePetSnapshot(p)
	returned := p.DistributedAttrPoints
	for _, entry := range distributedAptitudeLedger {
		if tracked {
			entry.set(p, entry.get(p)-allocations[entry.key])
		}
		p.Property[entry.key] = 0
	}
	p.AttrPoints += returned
	p.DistributedAttrPoints = 0
	p.RecalculateStats()

	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}

	remaining, err := consumePetRefinementItem(ctx, s.itemRepo, item)
	if err != nil {
		if rollbackErr := s.petRepo.Save(ctx, original); rollbackErr != nil && s.logger != nil {
			s.logger.Error("Failed to rollback divine beast attribute reset after item consumption error",
				zap.Int64("character_id", charID),
				zap.Int64("pet_id", petID),
				zap.Int64("item_id", itemID),
				zap.Error(rollbackErr))
		}
		return nil, err
	}

	if s.logger != nil {
		s.logger.Info("Divine beast attribute points reset",
			zap.Int64("character_id", charID),
			zap.Int64("pet_id", petID),
			zap.Int64("item_id", itemID),
			zap.Int("returned_points", returned))
	}

	return &DivineBeastAttributeResetResult{
		Pet: p, ReturnedPoints: returned, RemainingStack: remaining,
	}, nil
}

func distributedAptitudeAllocations(p *domainpet.Pet) (map[string]int, bool, error) {
	values := make(map[string]int, len(distributedAptitudeLedger))
	present := 0
	total := 0
	for _, entry := range distributedAptitudeLedger {
		_, exists := p.Property[entry.key]
		if exists {
			present++
		}
		amount := readDistributedLedgerValue(p.Property, entry.key)
		if amount < 0 || amount > entry.get(p) {
			return nil, false, pkgerrors.ErrInvalidInput
		}
		values[entry.key] = amount
		total += amount
	}
	if present == 0 {
		return values, false, nil
	}
	// Some existing game records count distributed points at a different
	// scale than the per-attribute aptitude ledger. The ledger is the
	// authoritative source for which Apt*Ex bonuses to remove; the stored
	// DistributedAttrPoints remains the authoritative amount to return.
	// Reject only impossible ledgers that exceed the stored distributed pool.
	if present != len(distributedAptitudeLedger) || total > p.DistributedAttrPoints {
		return nil, false, pkgerrors.ErrInvalidInput
	}
	return values, true, nil
}

func readDistributedLedgerValue(property map[string]interface{}, key string) int {
	if property == nil {
		return 0
	}
	switch value := property[key].(type) {
	case int:
		return value
	case int32:
		return int(value)
	case int64:
		return int(value)
	case float64:
		return int(value)
	case string:
		parsed, _ := strconv.Atoi(value)
		return parsed
	default:
		return 0
	}
}

func hasAnyExtraAptitude(p *domainpet.Pet) bool {
	return p.AptStrengthEx != 0 ||
		p.AptAgilityEx != 0 ||
		p.AptStaminaEx != 0 ||
		p.AptIntelligenceEx != 0 ||
		p.AptEnergyEx != 0
}
