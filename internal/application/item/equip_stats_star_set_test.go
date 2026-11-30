package item

import (
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

func standardStarSetEquipment(starLevel int) []*domainitem.Item {
	equipment := make([]*domainitem.Item, 0, starSetRequiredPieces)
	for slot := starSetFirstSlot; slot <= starSetLastSlot; slot++ {
		equipment = append(equipment, &domainitem.Item{
			ID: int64(slot + 1), ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeEquipped, SlotIndex: slot, StarLevel: starLevel,
		})
	}
	return equipment
}

func TestAggregateEquipmentStarSetBonuses(t *testing.T) {
	tests := []struct {
		name string
		starLevel int
		wantHP int
		wantAttack int
		wantMagicAttack int
	}{
		{name: "below eight stars", starLevel: 7},
		{name: "eight stars", starLevel: 8, wantHP: 10, wantAttack: 5, wantMagicAttack: 5},
		{name: "nine stars", starLevel: 9, wantHP: 20, wantAttack: 10, wantMagicAttack: 10},
		{name: "ten stars", starLevel: 10, wantHP: 30, wantAttack: 15, wantMagicAttack: 15},
		{name: "above ten stars keeps top tier", starLevel: 11, wantHP: 30, wantAttack: 15, wantMagicAttack: 15},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bonuses := character.NewEquipmentStatBonuses()
			aggregateEquipmentStarSetBonuses(standardStarSetEquipment(tc.starLevel), &bonuses)
			if got := bonuses.Percent[character.PropMaxHP]; got != tc.wantHP {
				t.Fatalf("HP percent = %d, want %d", got, tc.wantHP)
			}
			if got := bonuses.Percent[character.PropAttack]; got != tc.wantAttack {
				t.Fatalf("physical attack percent = %d, want %d", got, tc.wantAttack)
			}
			if got := bonuses.Percent[character.PropMagicAttack]; got != tc.wantMagicAttack {
				t.Fatalf("magic attack percent = %d, want %d", got, tc.wantMagicAttack)
			}
		})
	}
}

func TestAggregateEquipmentStarSetBonusesRequiresAllTwelveSlots(t *testing.T) {
	equipment := standardStarSetEquipment(10)
	equipment = equipment[:len(equipment)-1]
	bonuses := character.NewEquipmentStatBonuses()
	aggregateEquipmentStarSetBonuses(equipment, &bonuses)
	if len(bonuses.Percent) != 0 {
		t.Fatalf("partial set unexpectedly granted bonuses: %#v", bonuses.Percent)
	}
}

func TestAggregateEquipmentStarSetBonusesUsesLowestPieceAndIgnoresSpecialSlots(t *testing.T) {
	equipment := standardStarSetEquipment(10)
	equipment[4].StarLevel = 8
	equipment = append(equipment, &domainitem.Item{
		ID: 99, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped,
		SlotIndex: 14, StarLevel: 10, // magic-weapon/special equipment slot
	})
	bonuses := character.NewEquipmentStatBonuses()
	aggregateEquipmentStarSetBonuses(equipment, &bonuses)
	if got := bonuses.Percent[character.PropMaxHP]; got != 10 {
		t.Fatalf("HP percent = %d, want tier 8 (10)", got)
	}
	if got := bonuses.Percent[character.PropAttack]; got != 5 {
		t.Fatalf("physical attack percent = %d, want tier 8 (5)", got)
	}
	if got := bonuses.Percent[character.PropMagicAttack]; got != 5 {
		t.Fatalf("magic attack percent = %d, want tier 8 (5)", got)
	}
}

func TestAggregateEquipmentStarSetBonusesDoesNotDoubleCountDuplicateSlot(t *testing.T) {
	equipment := standardStarSetEquipment(10)
	duplicate := *equipment[0]
	duplicate.ID = 100
	equipment = append(equipment, &duplicate)
	bonuses := character.NewEquipmentStatBonuses()
	aggregateEquipmentStarSetBonuses(equipment, &bonuses)
	if len(bonuses.Percent) != 0 {
		t.Fatalf("duplicate slot unexpectedly granted bonuses: %#v", bonuses.Percent)
	}
}

func TestEquipmentStarSetTypeMatchesVisiblePanelTier(t *testing.T) {
	tests := []struct {
		name string
		starLevel int
		want int
	}{
		{name: "incomplete tier", starLevel: 7, want: 0},
		{name: "visible eight star panel", starLevel: 8, want: 8},
		{name: "visible nine star panel", starLevel: 9, want: 9},
		{name: "visible ten star panel", starLevel: 10, want: 10},
		{name: "higher stars use ten tier", starLevel: 11, want: 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := equipmentStarSetType(standardStarSetEquipment(tc.starLevel)); got != tc.want {
				t.Fatalf("equipmentStarSetType() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestEquipmentStarSetTypeHidesPanelWhenSetIsIncompleteOrMixedBelowTier(t *testing.T) {
	equipment := standardStarSetEquipment(10)
	equipment[3].StarLevel = 7
	if got := equipmentStarSetType(equipment); got != 0 {
		t.Fatalf("mixed set tier = %d, want hidden tier 0", got)
	}

	equipment = standardStarSetEquipment(10)
	equipment = equipment[:len(equipment)-1]
	if got := equipmentStarSetType(equipment); got != 0 {
		t.Fatalf("incomplete set tier = %d, want hidden tier 0", got)
	}
}
