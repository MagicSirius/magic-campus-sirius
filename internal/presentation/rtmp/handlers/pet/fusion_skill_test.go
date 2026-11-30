package pet

import "testing"

func TestValidatePetSkillClientSlotPreservesFlashOneBasedIndices(t *testing.T) {
	for slot := 1; slot <= 15; slot++ {
		got, err := validatePetSkillClientSlot(slot)
		if err != nil {
			t.Fatalf("slot %d: unexpected error: %v", slot, err)
		}
		if got != slot {
			t.Fatalf("slot %d mapped to %d; want unchanged 1-based slot", slot, got)
		}
	}
}

func TestValidatePetSkillClientSlotRejectsOutOfRange(t *testing.T) {
	for _, slot := range []int{-1, 0, 16, 99} {
		if _, err := validatePetSkillClientSlot(slot); err == nil {
			t.Errorf("slot %d should be rejected", slot)
		}
	}
}
