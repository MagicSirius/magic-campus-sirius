// Open-sourced by BaoLT

// Pet stat feature aggregation applies equipped talent and stone state, plus the
// owning character's Divine Beast Soul tree and activated forms, to the pet stat sheet.
package statfeature

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

type petRefreshContextKey struct{}

type petRefreshState struct {
	mu          sync.Mutex
	characterID int64
	states      []*domainfeature.CharacterFeatureState
	loaded      bool
}

func (s *Service) WithPetRefreshState(ctx context.Context, characterID int64) context.Context {
	return context.WithValue(ctx, petRefreshContextKey{}, &petRefreshState{
		characterID: characterID,
	})
}

func (s *Service) loadPetOwnerStates(ctx context.Context, characterID int64) ([]*domainfeature.CharacterFeatureState, error) {
	cached, ok := ctx.Value(petRefreshContextKey{}).(*petRefreshState)
	if !ok || cached.characterID != characterID {
		return s.repo.ListCharacterFeatureStates(ctx, characterID)
	}

	cached.mu.Lock()
	defer cached.mu.Unlock()

	if cached.loaded {
		return cached.states, nil
	}

	states, err := s.repo.ListCharacterFeatureStates(ctx, characterID)
	if err == nil {
		cached.states = states
		cached.loaded = true
	}
	return states, err
}

func (s *Service) AggregatePetBonuses(ctx context.Context, petID, characterID int64) (domainpet.EquipmentStatBonuses, domainpet.SkillStatBonuses) {
	equipmentBonuses := domainpet.NewEquipmentStatBonuses()
	skillBonuses := domainpet.NewSkillStatBonuses()

	if s == nil || s.repo == nil || s.gameDataManager == nil {
		return equipmentBonuses, skillBonuses
	}

	featureStates, err := s.loadPetState(ctx, petID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to aggregate pet stat feature bonuses",
				zap.Int64("pet_id", petID),
				zap.Error(err))
		}
		return equipmentBonuses, skillBonuses
	}

	s.applyPetTalentBonuses(&skillBonuses, featureStates[domainfeature.FeaturePetTalent])
	s.applyPetStoneBonuses(&skillBonuses, featureStates[domainfeature.FeaturePetStone])

	if characterID > 0 {
		characterStates, err := s.loadPetOwnerStates(ctx, characterID)
		if err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to load character PRS state for pet bonuses",
					zap.Int64("character_id", characterID),
					zap.Int64("pet_id", petID),
					zap.Error(err))
			}
		} else {
			states := buildCharacterStateMap(characterStates)
			s.applyPRSPetBonuses(&equipmentBonuses, states[domainfeature.FeaturePRS])
			s.applyPetDecoRuneBonuses(&equipmentBonuses, states[domainfeature.FeatureDecoHole])
		}
	}

	return equipmentBonuses, skillBonuses
}

func (s *Service) applyPRSPetBonuses(bonuses *domainpet.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}

	if tid, ok := intValue(state["tid"]); ok && tid > 0 {
		if current := s.gameDataManager.GetPrsTree(tid); current != nil {
			templates := s.gameDataManager.GetAllPrsTrees()
			sort.Slice(templates, func(i, j int) bool {
				if templates[i].Level == templates[j].Level {
					return templates[i].ID < templates[j].ID
				}
				return templates[i].Level < templates[j].Level
			})
			for _, template := range templates {
				if template != nil && template.Level <= current.Level {
					applyPRSPropertySlots(bonuses,
						[]float64{template.PT1, template.PT2, template.PT3, template.PT4, template.PT5, template.PT6, template.PT7, template.PT8},
						[]float64{template.PN1, template.PN2, template.PN3, template.PN4, template.PN5, template.PN6, template.PN7, template.PN8})
				}
			}
		}
	}

	activated := make(map[int]struct{})
	if actArr, ok := state["actArr"].(map[string]interface{}); ok {
		for _, rawID := range actArr {
			if id, ok := intValue(rawID); ok && id > 0 {
				activated[id] = struct{}{}
			}
		}
	}
	if actLimitObj, ok := state["actLimitObj"].(map[string]interface{}); ok {
		nowMs := time.Now().UnixMilli()
		for rawID, rawExpiry := range actLimitObj {
			id, idErr := strconvAtoi(rawID)
			expiry, expiryOK := intValue(rawExpiry)
			if idErr == nil && id > 0 && expiryOK && int64(expiry) > nowMs {
				activated[id] = struct{}{}
			}
		}
	}
	for showID := range activated {
		if template := s.gameDataManager.GetPrsShow(showID); template != nil {
			applyPRSPropertySlots(bonuses,
				[]float64{template.PT1, template.PT2, template.PT3, template.PT4, template.PT5, template.PT6, template.PT7, template.PT8},
				[]float64{template.PN1, template.PN2, template.PN3, template.PN4, template.PN5, template.PN6, template.PN7, template.PN8})
		}
	}
}

func applyPRSPropertySlots(bonuses *domainpet.EquipmentStatBonuses, propIDs, values []float64) {
	if bonuses == nil {
		return
	}
	for i, rawPropID := range propIDs {
		propID := int(rawPropID)
		if propID <= 0 || i >= len(values) || values[i] == 0 {
			continue
		}
		value := values[i]
		switch propID {
		case 1, 4, 5, 6, 7, 11, 13, 34:
			bonuses.AddFlat(propID, int(value))
		case 59:
			bonuses.AddFinal("reduceHurt1", value/100)
		case 60:
			bonuses.AddFinal("reduceHurt2", value/100)
		case 62:
			bonuses.AddFinal("enhPhyHurt", value/100)
		case 63:
			bonuses.AddFinal("enhMagicHurt", value/100)
		case 14, 31, 61:
			bonuses.AddFloat(propID, value)
		}
	}
}

func (s *Service) applyPetTalentBonuses(bonuses *domainpet.SkillStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	for _, id := range extractEquippedTemplateIDs(state) {
		template := s.gameDataManager.GetPetTalent(id)
		if template == nil {
			continue
		}
		applyPetSkillBonus(bonuses, int(template.PropType), template.PropVal)
	}
}

func (s *Service) applyPetStoneBonuses(bonuses *domainpet.SkillStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	for _, id := range extractEquippedTemplateIDs(state) {
		template := s.gameDataManager.GetPetStone(id)
		if template == nil {
			continue
		}
		applyPetSkillBonus(bonuses, int(template.PropType), template.PropNum)
	}
}

func extractEquippedTemplateIDs(state map[string]interface{}) []int {
	if len(state) == 0 {
		return nil
	}

	dedup := make(map[int]struct{})
	addID := func(id int) {
		if id > 0 {
			dedup[id] = struct{}{}
		}
	}

	wanted := map[string]struct{}{
		"id":          {},
		"tid":         {},
		"templateId":  {},
		"template_id": {},
		"stoneId":     {},
		"stone_id":    {},
		"talentId":    {},
		"talent_id":   {},
	}

	for _, key := range []string{"slots", "pan", "equipped", "selected"} {
		for _, id := range collectNamedIDs(state[key], wanted) {
			addID(id)
		}
		for _, id := range collectMapValueIDs(state[key]) {
			addID(id)
		}
	}

	for _, key := range []string{"ids", "stoneIds", "stone_ids", "talentIds", "talent_ids"} {
		for _, id := range collectNamedIDs(map[string]interface{}{key: state[key]}, map[string]struct{}{key: struct{}{}}) {
			addID(id)
		}
	}

	for _, key := range []string{"id", "tid", "templateId", "template_id"} {
		if id, ok := intValue(state[key]); ok {
			addID(id)
		}
	}

	result := make([]int, 0, len(dedup))
	for id := range dedup {
		result = append(result, id)
	}

	return result
}

func applyPetSkillBonus(bonuses *domainpet.SkillStatBonuses, propID int, rawValue float64) {
	if bonuses == nil || propID <= 0 || rawValue == 0 {
		return
	}

	value := normalizeRawPropValue(propID, rawValue)
	switch propID {
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 25, 34:
		bonuses.AddDirect(propID, value)
	}
}

// applyPetDecoRuneBonuses aggregates equipped pet runes.
func (s *Service) applyPetDecoRuneBonuses(bonuses *domainpet.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || s.gameDataManager == nil {
		return
	}

	positions := stateValueAsMap(state, "positions")

	for pos := 1; pos <= 4; pos++ {
		row, ok := positions[fmt.Sprint(pos)].(map[string]interface{})
		if !ok {
			continue
		}

		seenRuneTypes := make(map[int]bool)
		for slot := 2; slot <= 16; slot += 2 {
			id, ok := intValue(row[fmt.Sprintf("r%d", slot)])
			if !ok || id <= 0 {
				continue
			}

			tpl := s.gameDataManager.GetDecoRune(id)
			if tpl == nil || tpl.Kind != 2 || tpl.Level < 1 || tpl.Level > 20 {
				continue
			}
			runeType := int(tpl.Type)
			switch runeType {
			case 1, 4, 5, 6, 7, 11:
				if tpl.Per != 0 {
					continue
				}
			}
			if seenRuneTypes[runeType] {
				continue
			}
			seenRuneTypes[runeType] = true

			if tpl.Per == 0 {
				switch int(tpl.Type) {
				case 1, 4, 5, 6, 7, 11:
					bonuses.AddFlat(int(tpl.Type), int(tpl.PropNum))
				}
			} else if tpl.Per == 1 {
				value := float64(tpl.PropNum)
				switch int(tpl.Type) {

				case 8:
					bonuses.AddFinal("runeHit", value/10000)
				case 9:
					bonuses.AddFinal("runeDodge", value/10000)
				case 13:
					bonuses.AddFinal("runeCritical", value/10000)
				case 14, 31, 61:
					bonuses.AddFloat(int(tpl.Type), value/10000)

				case 32:
					bonuses.AddFinal("runeDebuffHit", value/10000)
				case 58:
					bonuses.AddFinal("runeDebuffResist", value/10000)
				case 34:
					bonuses.AddFinal("runeDeathImmune", value/100)
				case 59:
					bonuses.AddFinal("reduceHurt1", value/100)
				case 60:
					bonuses.AddFinal("reduceHurt2", value/100)
				case 62:
					bonuses.AddFinal("enhPhyHurt", value/100)
				case 63:
					bonuses.AddFinal("enhMagicHurt", value/100)
				}
			}
		}
	}
}
