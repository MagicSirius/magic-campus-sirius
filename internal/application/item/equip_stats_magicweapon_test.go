package item

import (
	"testing"

	"mcgame-server/internal/domain/character"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func TestEquipmentStatMultiplierDoesNotRescaleMagicWeapon(t *testing.T) {
	equip := &domainitem.Item{
		TemplateID: 1349,
		StarLevel:  50, // Magic-weapon upgrade level, not ordinary equipment stars.
	}
	tpl := &models.EquiptTemplateTemplate{
		ID:   1349,
		Kind: 8,
	}
	if got := equipmentStatMultiplier(equip, tpl); got != 1 {
		t.Fatalf("magic weapon multiplier = %v, want 1 (TBL_ARTIFACT values are already final)", got)
	}
}

func TestEquipmentStatMultiplierKeepsOrdinaryEquipmentStarScaling(t *testing.T) {
	equip := &domainitem.Item{TemplateID: 770, StarLevel: 10}
	tpl := &models.EquiptTemplateTemplate{ID: 770, Kind: 3}
	if got, want := equipmentStatMultiplier(equip, tpl), 2.6; got != want {
		t.Fatalf("ordinary equipment multiplier = %v, want %v", got, want)
	}
}

func TestTranhHonNhacPhoLevel50StatsMapToHPAndSpeed(t *testing.T) {
	// TBL_EQUIPT_TEMPLATE 1349: mainProp1=HP (1), mainPropNum1=2228;
	// mainProp2=Speed (11), mainPropNum2=92 at artifact upgrade level 50.
	bonuses := character.NewEquipmentStatBonuses()
	addEquipmentPropBonus(&bonuses, 1, 2228)
	addEquipmentPropBonus(&bonuses, 11, 92)

	if got := bonuses.Flat[character.PropMaxHP]; got != 2228 {
		t.Fatalf("HP bonus = %d, want 2228", got)
	}
	if got := bonuses.Flat[character.PropSpeed]; got != 92 {
		t.Fatalf("speed bonus = %d, want 92", got)
	}
}
