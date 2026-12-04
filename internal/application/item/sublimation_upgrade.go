package item

import (
	"math"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

const SublimationMaterialTemplateID = 4841

type SublimationUpgradePlan struct {
	CurrentLevel    int
	NextLevel       int
	MaterialID      int
	MaterialCount   int
	SuccessRate     float64
	ElementBonus    float64
	Prop1           int
	Prop1Value      float64
	Prop2           int
	Prop2Value      float64
	AttackEquipment bool
}

// BuildSublimationUpgradePlan mirrors the Flash client's level preview.
// A level N equipment consumes the material count from row N+1; the client
// chooses itemNum1 for attack equipment and itemNum2 for defence equipment.
func BuildSublimationUpgradePlan(data *gamedata.Manager, template *models.EquiptTemplateTemplate, currentLevel, chanceBonus int, pet bool) (SublimationUpgradePlan, bool) {
	if data == nil || template == nil || currentLevel < 0 || currentLevel >= 50 {
		return SublimationUpgradePlan{}, false
	}
	attack, ok := sublimationAttackPosition(int(template.Position), pet)
	if !ok {
		return SublimationUpgradePlan{}, false
	}

	nextLevel := currentLevel + 1
	plan := SublimationUpgradePlan{
		CurrentLevel: currentLevel,
		NextLevel: nextLevel,
		MaterialID: SublimationMaterialTemplateID,
		AttackEquipment: attack,
	}
	if pet {
		row := data.GetSublimationPet(nextLevel)
		if row == nil {
			return SublimationUpgradePlan{}, false
		}
		applyPetSublimationRow(&plan, row, attack, chanceBonus)
	} else {
		row := data.GetSublimation(nextLevel)
		if row == nil {
			return SublimationUpgradePlan{}, false
		}
		applyCharacterSublimationRow(&plan, row, attack, chanceBonus)
	}
	if plan.MaterialCount <= 0 || plan.SuccessRate < 0 {
		return SublimationUpgradePlan{}, false
	}
	return plan, true
}

func sublimationAttackPosition(position int, pet bool) (bool, bool) {
	if pet {
		switch position {
		case 50, 51, 52, 56:
			return true, true
		case 53, 54, 55, 57:
			return false, true
		default:
			return false, false
		}
	}
	switch position {
	case 3, 6, 7, 8, 9, 11:
		return true, true
	case 1, 2, 4, 5, 10, 12:
		return false, true
	default:
		return false, false
	}
}

func applyCharacterSublimationRow(plan *SublimationUpgradePlan, row *models.SublimationTemplate, attack bool, chanceBonus int) {
	if plan == nil || row == nil { return }
	start := 3
	plan.MaterialCount = int(row.ItemNum2)
	if attack {
		start = 1
		plan.MaterialCount = int(row.ItemNum1)
	}
	plan.SuccessRate = math.Min(100, row.Rate+float64(max(0, chanceBonus)))
	plan.ElementBonus = row.ElementNum
	if start == 1 {
		plan.Prop1, plan.Prop1Value = int(row.Prop1), row.PropNum1
		plan.Prop2, plan.Prop2Value = int(row.Prop2), row.PropNum2
	} else {
		plan.Prop1, plan.Prop1Value = int(row.Prop3), row.PropNum3
		plan.Prop2, plan.Prop2Value = int(row.Prop4), row.PropNum4
	}
}

func applyPetSublimationRow(plan *SublimationUpgradePlan, row *models.SublimationPetTemplate, attack bool, chanceBonus int) {
	if plan == nil || row == nil { return }
	start := 3
	plan.MaterialCount = int(row.ItemNum2)
	if attack {
		start = 1
		plan.MaterialCount = int(row.ItemNum1)
	}
	plan.SuccessRate = math.Min(100, row.Rate+float64(max(0, chanceBonus)))
	plan.ElementBonus = row.ElementNum
	if start == 1 {
		plan.Prop1, plan.Prop1Value = int(row.Prop1), row.PropNum1
		plan.Prop2, plan.Prop2Value = int(row.Prop2), row.PropNum2
	} else {
		plan.Prop1, plan.Prop1Value = int(row.Prop3), row.PropNum3
		plan.Prop2, plan.Prop2Value = int(row.Prop4), row.PropNum4
	}
}

// SublimationGoldPerMaterial is the gold replacement price for one Infinite Dust.
const SublimationGoldPerMaterial int64 = 2

// GoldCost returns the alternative full gold price without changing the upgrade odds.
func (p SublimationUpgradePlan) GoldCost() int64 {
 if p.MaterialCount <= 0 || uint64(p.MaterialCount) > uint64(math.MaxInt64/SublimationGoldPerMaterial) { return 0 }
 return int64(p.MaterialCount) * SublimationGoldPerMaterial
}
