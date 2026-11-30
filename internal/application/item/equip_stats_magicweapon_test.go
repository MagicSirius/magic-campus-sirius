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


func TestMagicWeaponBaseStatsApplyPersistedMainAttributes(t *testing.T) {
	equip := &domainitem.Item{
		TemplateID: 1349,
		Properties: map[string]interface{}{
			"mainProp1":    float64(1),
			"mainPropNum1": float64(2228),
			"mainProp2":    "11",
			"mainPropNum2": "92",
		},
	}
	tpl := &models.EquiptTemplateTemplate{ID: 1349, Kind: 8}
	bonuses := character.NewEquipmentStatBonuses()

	(*Service)(nil).aggregateMagicWeaponBaseStats(equip, tpl, &bonuses)

	if got := bonuses.Flat[character.PropMaxHP]; got != 2228 {
		t.Fatalf("magic weapon HP bonus = %d, want 2228", got)
	}
	if got := bonuses.Flat[character.PropSpeed]; got != 92 {
		t.Fatalf("magic weapon speed bonus = %d, want 92", got)
	}
}

func TestMagicWeaponSubRefinementStatsAreApplied(t *testing.T) {
	equip := &domainitem.Item{
		TemplateID: 2001,
		Properties: map[string]interface{}{
			"flag": `{"succ0":{"propType":4,"propVal":1200},"succ1":{"propType":5,"propVal":800.5}}`,
		},
	}
	tpl := &models.EquiptTemplateTemplate{ID: 2001, Kind: 8, Type: 801}
	bonuses := character.NewEquipmentStatBonuses()

	(*Service)(nil).aggregateMagicWeaponBaseStats(equip, tpl, &bonuses)

	if got := bonuses.Flat[character.PropAttack]; got != 1200 {
		t.Fatalf("sub magic weapon attack bonus = %d, want 1200", got)
	}
	if got := bonuses.Flat[character.PropMagicAttack]; got != 800 {
		t.Fatalf("sub magic weapon magic attack bonus = %d, want 800 (integer stat projection)", got)
	}
}

func TestMagicWeaponBaseStatsFallbackToTemplateWhenInstanceFieldsAreMissing(t *testing.T) {
	equip := &domainitem.Item{TemplateID: 1349, Properties: map[string]interface{}{}}
	tpl := &models.EquiptTemplateTemplate{
		ID: 1349, Kind: 8,
		MainProp1: 1, MainPropNum1: 2228,
		MainProp2: 11, MainPropNum2: 92,
	}
	bonuses := character.NewEquipmentStatBonuses()

	(*Service)(nil).aggregateMagicWeaponBaseStats(equip, tpl, &bonuses)

	if got := bonuses.Flat[character.PropMaxHP]; got != 2228 {
		t.Fatalf("template fallback HP bonus = %d, want 2228", got)
	}
	if got := bonuses.Flat[character.PropSpeed]; got != 92 {
		t.Fatalf("template fallback speed bonus = %d, want 92", got)
	}
}
