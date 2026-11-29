package magicweapon

import (
	"testing"

	domainitem "mcgame-server/internal/domain/item"
)

func TestMagicWeaponEquippedChecksConvertZeroBasedSlotIndex(t *testing.T) {
	main := &domainitem.Item{SlotType: domainitem.SlotTypeEquipped, SlotIndex: SlotPositionMain - 1}
	if !IsEquipped(main) || !IsMainEquipped(main) || IsSubEquipped(main) {
		t.Fatalf("main magic weapon in zero-based slot %d was not recognized", main.SlotIndex)
	}

	sub := &domainitem.Item{SlotType: domainitem.SlotTypeEquipped, SlotIndex: SlotPositionSub1 - 1}
	if !IsEquipped(sub) || IsMainEquipped(sub) || !IsSubEquipped(sub) {
		t.Fatalf("sub magic weapon in zero-based slot %d was not recognized", sub.SlotIndex)
	}

	bag := &domainitem.Item{SlotType: domainitem.SlotTypeBag, SlotIndex: SlotPositionMain - 1}
	if IsEquipped(bag) || IsMainEquipped(bag) {
		t.Fatal("magic weapon in bag must not be treated as equipped")
	}
}
