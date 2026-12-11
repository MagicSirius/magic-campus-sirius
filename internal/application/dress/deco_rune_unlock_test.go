package dress

import (
	"encoding/json"
	"testing"
)

func TestDecoRuneUnlockProgression(t *testing.T) {
	thresholds := []int{5, 10, 15, 20, 25, 30, 40, 50}

	for level := 0; level <= 50; level++ {
		expected := 0

		for _, threshold := range thresholds {
			if level >= threshold {
				expected += 2
			}
		}

		actual := 0

		for slot := 0; slot < 16; slot++ {
			if decoRuneSlotUnlocked(level, slot) {
				actual++
			}
		}

		if actual != expected {
			t.Fatalf(
				"level %d: got %d, want %d",
				level, actual, expected,
			)
		}
	}

	if decoRuneSlotUnlocked(50, -1) ||
		decoRuneSlotUnlocked(50, 16) {
		t.Fatal("invalid slot accepted")
	}
}

func TestDecoRuneUnlockPreservesExistingRunes(t *testing.T) {
	hole := &HolePosition{
		ActiveFlag: `{"r":{},"s":{"1":1}}`,
	}

	hole.R[15] = 123

	if err := normalizeDecoRuneFlags(hole, 5); err != nil {
		t.Fatal(err)
	}

	var flags struct {
		R map[string]int `json:"r"`
		S map[string]int `json:"s"`
	}

	if err := json.Unmarshal(
		[]byte(hole.ActiveFlag), &flags,
	); err != nil {
		t.Fatal(err)
	}

	if len(flags.R) != 16 ||
		flags.R["0"] != 1 ||
		flags.R["1"] != 1 ||
		flags.R["2"] != 0 ||
		flags.R["15"] != 1 ||
		flags.S["1"] != 1 ||
		hole.R[15] != 123 {
		t.Fatalf("unexpected state: %+v", hole)
	}
}
