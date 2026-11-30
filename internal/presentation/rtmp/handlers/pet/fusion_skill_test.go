package pet

import "testing"

func TestPetSkillSlotFromClientIndex(t *testing.T) {
	for clientIndex := 0; clientIndex < 15; clientIndex++ {
		got, err := petSkillSlotFromClientIndex(clientIndex)
		if err != nil {
			t.Fatalf("index %d: unexpected error: %v", clientIndex, err)
		}
		if want := clientIndex + 1; got != want {
			t.Fatalf("index %d mapped to slot %d, want %d", clientIndex, got, want)
		}
	}
	for _, invalid := range []int{-1, 15, 99} {
		if _, err := petSkillSlotFromClientIndex(invalid); err == nil {
			t.Fatalf("index %d: expected validation error", invalid)
		}
	}
}
