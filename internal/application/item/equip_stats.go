// Open-sourced by BaoLT

// Equipment stat aggregation: collects flat and percentage bonuses
// from all equipped items including inlaid gems.
//
// Gem prop_type mapping (item_template.prop_type for type=503):
//
//	1 = Lực (Strength)      → PropStrength (20)
//	2 = Xảo (Agility)       → PropAgility (21)
//	3 = Mệnh (Stamina/HP)   → PropMaxHP (1)
//	4 = Trí (Intelligence)  → PropIntelligence (22)
//	5 = Thần (Spirit)       → PropSpirit (23)
package item

import (
	"context"
	"strconv"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	domainmw "mcgame-server/internal/domain/magicweapon"

	"go.uber.org/zap"
)

func (s *Service) AggregateEquipmentStats(ctx context.Context, charID int64) character.EquipmentStatBonuses {
	bonuses := character.NewEquipmentStatBonuses()

	if s == nil {
		return bonuses
	}

	if s.itemRepo != nil {
		equipment, err := s.GetEquipment(ctx, charID)
		if err != nil {
			s.logger.Warn("AggregateEquipmentStats: failed to get equipment",
				zap.Int64("character_id", charID),
				zap.Error(err))
		} else if len(equipment) > 0 {
			activeList := s.BuildEquipActiveList(ctx, charID)
			for _, eq := range equipment {
			s.aggregateEquipBaseStats(eq, &bonuses)
			s.aggregateGemStats(eq, &bonuses)
			s.aggregateSublimationStats(eq, &bonuses)
			s.aggregateActiveSetStats(eq, activeList, &bonuses)
			}
			s.aggregateMakerSetStats(ctx, charID, &bonuses)
			aggregateEquipmentStarSetBonuses(equipment, &bonuses)
		}
	}

	if s.charBonusProvider != nil {
		extra := s.charBonusProvider.AggregateCharacterStatBonuses(ctx, charID)
		mergeEquipmentStatBonuses(&bonuses, extra)
	}

	for _, provider := range s.extraBonusProviders {
		if provider == nil {
			continue
		}
		extra := provider.AggregateCharacterStatBonuses(ctx, charID)
		mergeEquipmentStatBonuses(&bonuses, extra)
	}

	return bonuses
}

func mergeEquipmentStatBonuses(dst *character.EquipmentStatBonuses, src character.EquipmentStatBonuses) {
	if dst == nil {
		return
	}
	for propType, value := range src.Flat {
		dst.AddFlat(propType, value)
	}
	for propType, value := range src.Percent {
		dst.AddPercent(propType, value)
	}
	for propType, value := range src.Float {
		dst.AddFloat(propType, value)
	}
	for rawPropID, value := range src.FinalAdds {
		dst.AddFinal(rawPropID, value)
	}
}

var equipStarMultipliers = [11]float64{1, 1.1, 1.21, 1.33, 1.46, 1.61, 1.77, 1.94, 2.14, 2.36, 2.6}

func equipStarMultiplier(starLevel int) float64 {
	if starLevel <= 0 {
		return 1
	}
	if starLevel >= len(equipStarMultipliers) {
		return equipStarMultipliers[len(equipStarMultipliers)-1]
	}
	return equipStarMultipliers[starLevel]
}

// equipmentStatMultiplier returns the generic star multiplier for ordinary
// equipment. Magic weapons (kind 8) persist their already-upgraded stat values
// from TBL_ARTIFACT in mainPropNum1/mainPropNum2, so applying the generic
// star multiplier again would double-scale their attributes.
func equipmentStatMultiplier(eq *domainitem.Item, tpl *models.EquiptTemplateTemplate) float64 {
	if eq == nil {
		return 1
	}
	if tpl != nil && int(tpl.Kind) == domainmw.ItemKind {
		return 1
	}
	return equipStarMultiplier(eq.StarLevel)
}

func (s *Service) aggregateEquipBaseStats(eq *domainitem.Item, bonuses *character.EquipmentStatBonuses) {
	tpl := s.GetEquipmentTemplate(eq.TemplateID)
	if tpl != nil && int(tpl.Kind) == domainmw.ItemKind {
		s.aggregateMagicWeaponBaseStats(eq, tpl, bonuses)
		return
	}
	if tpl != nil && int(tpl.Kind) == 13 && hasLegacySpecialWingBaseStats(eq) {
		// Only replace the known stale values on the three special blue wings.
		// Other wing instances may contain legitimately rerolled attributes.
		aggregateWingBaseStats(eq, tpl, bonuses)
		return
	}
	starMult := equipmentStatMultiplier(eq, tpl)

	mainProp1 := equipPropertyInt(eq.Properties, "mainProp1")
	mainPropNum1 := equipPropertyInt(eq.Properties, "mainPropNum1")
	if mainProp1 <= 0 && tpl != nil {
		mainProp1 = int(tpl.MainProp1)
		mainPropNum1 = int(tpl.MainPropNum1)
	}
	addEquipmentPropBonus(bonuses, mainProp1, int(float64(mainPropNum1)*starMult))

	bindNum1 := equipPropertyInt(eq.Properties, "bindMainPropNum1")
	if bindNum1 > 0 && mainProp1 > 0 {
		addEquipmentPropBonus(bonuses, mainProp1, bindNum1)
	}

	mainProp2 := equipPropertyInt(eq.Properties, "mainProp2")
	mainPropNum2 := equipPropertyInt(eq.Properties, "mainPropNum2")
	if mainProp2 <= 0 && tpl != nil {
		mainProp2 = int(tpl.MainProp2)
		mainPropNum2 = int(tpl.MainPropNum2)
	}
	addEquipmentPropBonus(bonuses, mainProp2, int(float64(mainPropNum2)*starMult))

	bindNum2 := equipPropertyInt(eq.Properties, "bindMainPropNum2")
	if bindNum2 > 0 && mainProp2 > 0 {
		addEquipmentPropBonus(bonuses, mainProp2, bindNum2)
	}

	prop1 := equipPropertyInt(eq.Properties, "prop1")
	propNum1 := equipPropertyInt(eq.Properties, "propNum1")
	if prop1 <= 0 && tpl != nil {
		prop1 = int(tpl.Prop1)
		propNum1 = int(tpl.PropNum1)
	}
	addEquipmentPropBonus(bonuses, prop1, propNum1)

	prop2 := equipPropertyInt(eq.Properties, "prop2")
	propNum2 := equipPropertyInt(eq.Properties, "propNum2")
	if prop2 <= 0 && tpl != nil {
		prop2 = int(tpl.Prop2)
		propNum2 = int(tpl.PropNum2)
	}
	addEquipmentPropBonus(bonuses, prop2, propNum2)
}

func hasLegacySpecialWingBaseStats(eq *domainitem.Item) bool {
	if eq == nil || (eq.TemplateID != 1676 && eq.TemplateID != 1677 && eq.TemplateID != 1678) {
		return false
	}
	return equipPropertyInt(eq.Properties, "mainProp1") == 11 &&
		equipPropertyInt(eq.Properties, "mainPropNum1") == 300 &&
		equipPropertyInt(eq.Properties, "mainProp2") == 1 &&
		equipPropertyInt(eq.Properties, "mainPropNum2") == 1100 &&
		equipPropertyInt(eq.Properties, "prop1") == 6 &&
		equipPropertyInt(eq.Properties, "propNum1") == 2300 &&
		equipPropertyInt(eq.Properties, "prop2") == 7 &&
		equipPropertyInt(eq.Properties, "propNum2") == 2300
}

// aggregateWingBaseStats always reads the four base attributes from the wing
// template. This repairs existing equipped wings whose instance properties
// were copied from outdated templates, while retaining star and bind bonuses.
func aggregateWingBaseStats(eq *domainitem.Item, tpl *models.EquiptTemplateTemplate, bonuses *character.EquipmentStatBonuses) {
	if eq == nil || tpl == nil || bonuses == nil {
		return
	}
	starMult := equipStarMultiplier(eq.StarLevel)
	addEquipmentPropBonus(bonuses, int(tpl.MainProp1), int(float64(tpl.MainPropNum1)*starMult))
	addEquipmentPropBonus(bonuses, int(tpl.MainProp2), int(float64(tpl.MainPropNum2)*starMult))
	addEquipmentPropBonus(bonuses, int(tpl.Prop1), int(float64(tpl.PropNum1)*starMult))
	addEquipmentPropBonus(bonuses, int(tpl.Prop2), int(float64(tpl.PropNum2)*starMult))

	if bindNum := equipPropertyInt(eq.Properties, "bindMainPropNum1"); bindNum > 0 {
		addEquipmentPropBonus(bonuses, int(tpl.MainProp1), bindNum)
	}
	if bindNum := equipPropertyInt(eq.Properties, "bindMainPropNum2"); bindNum > 0 {
		addEquipmentPropBonus(bonuses, int(tpl.MainProp2), bindNum)
	}
}

// aggregateMagicWeaponBaseStats applies the dedicated Divine Artifact stat fields.
 // Magic weapons persist upgraded values as JSON numbers (and older records may
 // contain numeric strings); use the domain accessors so every supported encoding
 // is interpreted consistently. Sub-weapon refinement rolls are stored in flag.
func (s *Service) aggregateMagicWeaponBaseStats(eq *domainitem.Item, tpl *models.EquiptTemplateTemplate, bonuses *character.EquipmentStatBonuses) {
	if eq == nil || tpl == nil || bonuses == nil {
		return
	}

	mainProp1 := domainmw.PropInt(eq, domainmw.PropKeyMainProp1)
	mainPropNum1 := domainmw.PropFloat(eq, domainmw.PropKeyMainPropNum1)
	if mainProp1 <= 0 {
		mainProp1 = int(tpl.MainProp1)
	}
	if mainPropNum1 == 0 {
		mainPropNum1 = tpl.MainPropNum1
	}
	addEquipmentPropBonusFloat(bonuses, mainProp1, mainPropNum1)

	mainProp2 := domainmw.PropInt(eq, domainmw.PropKeyMainProp2)
	mainPropNum2 := domainmw.PropFloat(eq, domainmw.PropKeyMainPropNum2)
	if mainProp2 <= 0 {
		mainProp2 = int(tpl.MainProp2)
	}
	if mainPropNum2 == 0 {
		mainPropNum2 = tpl.MainPropNum2
	}
	addEquipmentPropBonusFloat(bonuses, mainProp2, mainPropNum2)

	prop1 := domainmw.PropInt(eq, domainmw.PropKeyProp1)
	propNum1 := domainmw.PropFloat(eq, domainmw.PropKeyPropNum1)
	if prop1 <= 0 {
		prop1 = int(tpl.Prop1)
	}
	if propNum1 == 0 {
		propNum1 = tpl.PropNum1
	}
	addEquipmentPropBonusFloat(bonuses, prop1, propNum1)

	prop2 := domainmw.PropInt(eq, domainmw.PropKeyProp2)
	propNum2 := domainmw.PropFloat(eq, domainmw.PropKeyPropNum2)
	if prop2 <= 0 {
		prop2 = int(tpl.Prop2)
	}
	if propNum2 == 0 {
		propNum2 = tpl.PropNum2
	}
	addEquipmentPropBonusFloat(bonuses, prop2, propNum2)

	addEquipmentPropBonusFloat(bonuses, mainProp1, domainmw.PropFloat(eq, domainmw.PropKeyBindMainPNum1))
	addEquipmentPropBonusFloat(bonuses, mainProp2, domainmw.PropFloat(eq, domainmw.PropKeyBindMainPNum2))

	if int(tpl.Type) != domainmw.ItemTypeSub {
		return
	}
	flag := domainmw.ParseSubFlag(domainmw.PropString(eq, domainmw.PropKeyFlag))
	for index := 0; index < 3; index++ {
		slot := flag.Get(index)
		if slot == nil {
			continue
		}
		addEquipmentPropBonusFloat(bonuses, slot.PropType, slot.PropVal)
	}
}

// aggregateSublimationStats applies the two level-based bonuses stored in
// the equipment instance flag. The selected pair mirrors GamePredef.EQUIP_FUNCTYPE
// in the original Flash client: attack slots use prop1/2; defence slots use prop3/4.
func (s *Service) aggregateSublimationStats(eq *domainitem.Item, bonuses *character.EquipmentStatBonuses) {
	if eq == nil || bonuses == nil || s.gameDataRec == nil {
		return
	}
	state := domainitem.ReadSublimationState(eq.Properties)
	if state.Level <= 0 || state.Level > 50 {
		return
	}
	template := s.GetEquipmentTemplate(eq.TemplateID)
	if template == nil || int(template.Kind) == domainmw.ItemKind {
		return
	}
	start := playerSublimationPropStart(int(template.Position))
	if start == 0 {
		return
	}
	row := s.gameDataRec.GetSublimation(state.Level)
	if row == nil {
		return
	}
	props := []float64{row.Prop1, row.Prop2, row.Prop3, row.Prop4}
	values := []float64{row.PropNum1, row.PropNum2, row.PropNum3, row.PropNum4}
	for index := start - 1; index < start+1; index++ {
		addEquipmentPropBonusFloat(bonuses, int(props[index]), values[index])
	}
}

func playerSublimationPropStart(position int) int {
	switch position {
	case 3, 6, 7, 8, 9, 11:
		return 1
	case 1, 2, 4, 5, 10, 12:
		return 3
	default:
		return 0
	}
}

func addEquipmentPropBonusFloat(bonuses *character.EquipmentStatBonuses, rawProp int, value float64) {
	if bonuses == nil || rawProp <= 0 || value == 0 {
		return
	}
	statProp := character.EquipmentPropToStat(rawProp)
	if statProp == 0 {
		return
	}
	if character.EquipmentPropUsesPercent(rawProp) {
		bonuses.AddPercent(statProp, int(value))
		return
	}
	if character.UsesFloatBonus(statProp) {
		bonuses.AddFloat(statProp, value)
		return
	}
	bonuses.AddFlat(statProp, int(value))
}

func (s *Service) aggregateGemStats(eq *domainitem.Item, bonuses *character.EquipmentStatBonuses) {
	if eq.Properties == nil || s.gameDataRec == nil {
		return
	}
	for slot := 1; slot <= MaxHoles; slot++ {
		gemTplID := GetHoleGemTemplateID(eq.Properties, slot)
		if gemTplID <= 0 {
			continue
		}
		gemTpl := s.gameDataRec.GetItem(gemTplID)
		if gemTpl == nil {
			continue
		}
		statProp := gemPropToStat(int(gemTpl.PropType))
		if statProp <= 0 {
			continue
		}
		bonuses.AddFlat(statProp, int(gemTpl.ProplNum))
	}
}

func (s *Service) aggregateActiveSetStats(eq *domainitem.Item, activeList map[string]interface{}, bonuses *character.EquipmentStatBonuses) {
	tpl := s.GetEquipmentTemplate(eq.TemplateID)

	sid := strconv.Itoa(eq.CalculateSID())
	active, _ := activeList[sid].(bool)
	if !active {
		return
	}

	activeProp := equipPropertyInt(eq.Properties, "activeProp")
	activePropNum := equipPropertyInt(eq.Properties, "activePropNum")
	if activeProp <= 0 && tpl != nil {
		activeProp = int(tpl.ActivePropType)
	}
	if activePropNum <= 0 && tpl != nil {
		activePropNum = int(tpl.ActivePropNum)
	}
	if activeProp <= 0 || activePropNum <= 0 {
		return
	}

	character.ApplyActivePropBonus(bonuses, activeProp, activePropNum)
}

func (s *Service) aggregateMakerSetStats(ctx context.Context, charID int64, bonuses *character.EquipmentStatBonuses) {
	makerSet := s.CalculateMakerSet(ctx, charID)
	if !makerSet.Active || makerSet.QualityType <= 0 {
		return
	}
	hpPct, atkPct, mAtkPct := character.MakerSetBonuses(makerSet.QualityType)
	bonuses.AddPercent(character.PropMaxHP, hpPct)
	bonuses.AddPercent(character.PropAttack, atkPct)
	bonuses.AddPercent(character.PropMagicAttack, mAtkPct)
}

func gemPropToStat(gemProp int) int {
	switch gemProp {
	case 1:
		return character.PropStrength
	case 2:
		return character.PropAgility
	case 3:
		return character.PropMaxHP
	case 4:
		return character.PropIntelligence
	case 5:
		return character.PropSpirit
	default:
		return 0
	}
}

func addEquipmentPropBonus(bonuses *character.EquipmentStatBonuses, rawProp, value int) {
	if bonuses == nil || rawProp <= 0 || value == 0 {
		return
	}

	statProp := character.EquipmentPropToStat(rawProp)
	if statProp == 0 {
		return
	}

	if character.EquipmentPropUsesPercent(rawProp) {
		bonuses.AddPercent(statProp, value)
		return
	}

	if character.UsesFloatBonus(statProp) {
		bonuses.AddFloat(statProp, float64(value))
		return
	}

	bonuses.AddFlat(statProp, value)
}


// aggregateEquipmentStarSetBonuses applies the character-wide star-set bonus.
// The set consists of the 12 standard character equipment positions (slots 0–11);
// special slots such as flyers, magic weapons, feathers, dress and wings do not
// count toward this set. A tier is active only when every standard slot is
// occupied by an equipment item at or above that star level.
const (
	starSetRequiredPieces = 12
	starSetFirstSlot      = 0
	starSetLastSlot       = 11
)

func equipmentStarSetType(equipment []*domainitem.Item) int {
	starBySlot := make(map[int]int, starSetRequiredPieces)
	for _, eq := range equipment {
		if eq == nil || eq.SlotType != domainitem.SlotTypeEquipped || !eq.IsEquipment() {
			continue
		}
		if eq.SlotIndex < starSetFirstSlot || eq.SlotIndex > starSetLastSlot {
			continue
		}
		if _, exists := starBySlot[eq.SlotIndex]; exists {
			return 0
		}
		starBySlot[eq.SlotIndex] = eq.StarLevel
	}
	if len(starBySlot) != starSetRequiredPieces {
		return 0
	}

	minStarLevel := 10
	for slot := starSetFirstSlot; slot <= starSetLastSlot; slot++ {
		starLevel, exists := starBySlot[slot]
		if !exists {
			return 0
		}
		if starLevel < minStarLevel {
			minStarLevel = starLevel
		}
	}
	switch {
	case minStarLevel >= 10:
		return 10
	case minStarLevel >= 9:
		return 9
	case minStarLevel >= 8:
		return 8
	default:
		return 0
	}
}

// ApplyCharacterStarSetState fills the legacy client field consumed by
// CharactorInfoPanel.starActiveInfo. The Flash client already renders the
// "Estrelas" panel when starType is 8, 9 or 10.
func (s *Service) ApplyCharacterStarSetState(ctx context.Context, char *character.Character) {
	if char == nil {
		return
	}
	char.StarType = 0
	if s == nil || s.itemRepo == nil {
		return
	}
	equipment, err := s.GetEquipment(ctx, char.ID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to calculate character star set state",
				zap.Int64("character_id", char.ID), zap.Error(err))
		}
		return
	}
	char.StarType = equipmentStarSetType(equipment)
}

func aggregateEquipmentStarSetBonuses(equipment []*domainitem.Item, bonuses *character.EquipmentStatBonuses) {
	if bonuses == nil {
		return
	}
	var hpPct, attackPct, magicAttackPct int
	switch equipmentStarSetType(equipment) {
	case 10:
		hpPct, attackPct, magicAttackPct = 30, 15, 15
	case 9:
		hpPct, attackPct, magicAttackPct = 20, 10, 10
	case 8:
		hpPct, attackPct, magicAttackPct = 10, 5, 5
	default:
		return
	}
	bonuses.AddPercent(character.PropMaxHP, hpPct)
	bonuses.AddPercent(character.PropAttack, attackPct)
	bonuses.AddPercent(character.PropMagicAttack, magicAttackPct)
}
