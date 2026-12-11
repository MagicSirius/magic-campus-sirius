package dress

import (
	"encoding/json"
	"strconv"
)

var decoRuneUnlockLevels = [...]int{
	5, 10, 15, 20, 25, 30, 40, 50,
}

func decoRuneSlotUnlocked(level, slotIdx int) bool {
	if slotIdx < 0 || slotIdx >= 16 {
		return false
	}

	return level >= decoRuneUnlockLevels[slotIdx/2]
}

func normalizeDecoRuneFlags(hole *HolePosition, level int) error {
	flags, err := decodeDecoActivation(hole.ActiveFlag)
	if err != nil {
		return err
	}

	slots := make(map[string]int, 16)

	for i := 0; i < 16; i++ {
		slots[strconv.Itoa(i)] = 0

		// Preserve previously installed runes.
		if decoRuneSlotUnlocked(level, i) || hole.R[i] > 0 {
			slots[strconv.Itoa(i)] = 1
		}
	}

	raw, err := json.Marshal(slots)
	if err != nil {
		return err
	}

	flags["r"] = raw

	encoded, err := json.Marshal(flags)
	if err != nil {
		return err
	}

	hole.ActiveFlag = string(encoded)
	return nil
}
