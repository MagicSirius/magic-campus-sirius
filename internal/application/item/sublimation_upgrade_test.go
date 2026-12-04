package item

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestSublimationAttackPositionMapping(t *testing.T) {
	cases := []struct {
		position int
		pet bool
		attack bool
		valid bool
	}{
		{1, false, false, true}, {3, false, true, true}, {6, false, true, true},
		{10, false, false, true}, {12, false, false, true}, {13, false, false, false},
		{50, true, true, true}, {52, true, true, true}, {53, true, false, true},
		{56, true, true, true}, {57, true, false, true}, {58, true, false, false},
	}
	for _, tc := range cases {
		gotAttack, gotValid := sublimationAttackPosition(tc.position, tc.pet)
		if gotAttack != tc.attack || gotValid != tc.valid {
			t.Errorf("position=%d pet=%v got=(%v,%v), want=(%v,%v)", tc.position, tc.pet, gotAttack, gotValid, tc.attack, tc.valid)
		}
	}
}

func TestCharacterSublimationPlanUsesAttackAndDefenceCosts(t *testing.T) {
	row := &models.SublimationTemplate{
		ItemNum1: 2, ItemNum2: 3, Rate: 90, ElementNum: 0.001,
		Prop1: 4, Prop2: 5, Prop3: 1, Prop4: 11,
		PropNum1: 18, PropNum2: 14, PropNum3: 72, PropNum4: 8,
	}
	attack := SublimationUpgradePlan{}
	applyCharacterSublimationRow(&attack, row, true, 5)
	if attack.MaterialCount != 2 || attack.SuccessRate != 95 || attack.Prop1 != 4 || attack.Prop1Value != 18 || attack.Prop2 != 5 || attack.Prop2Value != 14 {
		t.Fatalf("unexpected attack plan: %+v", attack)
	}
	defence := SublimationUpgradePlan{}
	applyCharacterSublimationRow(&defence, row, false, 20)
	if defence.MaterialCount != 3 || defence.SuccessRate != 100 || defence.Prop1 != 1 || defence.Prop1Value != 72 || defence.Prop2 != 11 || defence.Prop2Value != 8 {
		t.Fatalf("unexpected defence plan: %+v", defence)
	}
}

func TestPetSublimationPlanUsesPetTable(t *testing.T) {
	row := &models.SublimationPetTemplate{
		ItemNum1: 3, ItemNum2: 4, Rate: 60, ElementNum: 0.002,
		Prop1: 4, Prop2: 5, Prop3: 1, Prop4: 11,
		PropNum1: 42, PropNum2: 33, PropNum3: 165, PropNum4: 15,
	}
	attack := SublimationUpgradePlan{}
	applyPetSublimationRow(&attack, row, true, 0)
	if attack.MaterialCount != 3 || attack.SuccessRate != 60 || attack.Prop1Value != 42 || attack.Prop2Value != 33 {
		t.Fatalf("unexpected pet attack plan: %+v", attack)
	}
	defence := SublimationUpgradePlan{}
	applyPetSublimationRow(&defence, row, false, 0)
	if defence.MaterialCount != 4 || defence.SuccessRate != 60 || defence.Prop1Value != 165 || defence.Prop2Value != 15 {
		t.Fatalf("unexpected pet defence plan: %+v", defence)
	}
}

func TestSublimationGoldCost(t *testing.T) {
 for _, tc := range []struct{ dust int; gold int64 }{{0,0},{1,2},{3,6},{125,250},{-1,0}} {
  plan := SublimationUpgradePlan{MaterialCount:tc.dust, SuccessRate:37}
  if got := plan.GoldCost(); got != tc.gold { t.Errorf("dust=%d gold=%d want=%d",tc.dust,got,tc.gold) }
  if plan.SuccessRate != 37 { t.Fatal("gold pricing changed success rate") }
 }
}
