package item

import (
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func TestWingBaseStatsUseCanonicalTemplateValues(t *testing.T) {
	// These instance values reproduce the stale attributes previously copied
	// into existing wing instances. The official blue-tier template values
	// must win, otherwise equipping an old wing would keep the wrong bonuses.
	equip := &domainitem.Item{
		TemplateID: 1676,
		Properties: map[string]interface{}{
			"mainProp1":    11,
			"mainPropNum1": 300,
			"mainProp2":    1,
			"mainPropNum2": 1100,
			"prop1":        6,
			"propNum1":     2300,
			"prop2":        7,
			"propNum2":     2300,
		},
	}
	tpl := &models.EquiptTemplateTemplate{
		ID: 1676, Kind: 13,
		MainProp1: 11, MainPropNum1: 450,
		MainProp2: 1, MainPropNum2: 1650,
		Prop1: 6, PropNum1: 3450,
		Prop2: 7, PropNum2: 3450,
	}
	bonuses := character.NewEquipmentStatBonuses()

	aggregateWingBaseStats(equip, tpl, &bonuses)

	if got := bonuses.Flat[character.PropSpeed]; got != 450 {
		t.Errorf("wing speed = %d, want 450", got)
	}
	if got := bonuses.Flat[character.PropMaxHP]; got != 1650 {
		t.Errorf("wing HP = %d, want 1650", got)
	}
	if got := bonuses.Flat[character.PropDefense]; got != 3450 {
		t.Errorf("wing physical defence = %d, want 3450", got)
	}
	if got := bonuses.Flat[character.PropMagicDefense]; got != 3450 {
		t.Errorf("wing magic defence = %d, want 3450", got)
	}
}

func TestWingBaseStatsKeepStarMultiplier(t *testing.T) {
	equip := &domainitem.Item{TemplateID: 1676, StarLevel: 1}
	tpl := &models.EquiptTemplateTemplate{
		ID: 1676, Kind: 13,
		MainProp1: 11, MainPropNum1: 450,
		MainProp2: 1, MainPropNum2: 1650,
		Prop1: 6, PropNum1: 3450,
		Prop2: 7, PropNum2: 3450,
	}
	bonuses := character.NewEquipmentStatBonuses()

	aggregateWingBaseStats(equip, tpl, &bonuses)

	if got := bonuses.Flat[character.PropSpeed]; got != 495 {
		t.Errorf("one-star wing speed = %d, want 495", got)
	}
	if got := bonuses.Flat[character.PropMaxHP]; got != 1815 {
		t.Errorf("one-star wing HP = %d, want 1815", got)
	}
}
