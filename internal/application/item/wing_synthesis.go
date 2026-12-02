package item

import "fmt"

const (
	wingSynthesisSecondaryCount = 4
	wingSynthesisMaxQuality     = 4 // Flash WING_MAX_COLOR_LEVEL is an exclusive upper bound.
	wingSynthesisDifferentModelPenalty = 5
)

// CalculateWingSynthesisChance mirrors the original Flash client's displayed
// normal-synthesis chance. The main wing and all four secondary wings must
// have the same quality. Each secondary wing with a different template ID
// reduces the base chance by five percentage points.
//
// This function only calculates/validates the chance. It deliberately does
// not roll randomness, consume items, or persist equipment.
func CalculateWingSynthesisChance(mainTemplateID, mainQuality int, secondaryTemplateIDs, secondaryQualities []int) (int, error) {
	if mainTemplateID <= 0 {
		return 0, fmt.Errorf("invalid main wing template")
	}
	if mainQuality < 0 || mainQuality >= wingSynthesisMaxQuality {
		return 0, fmt.Errorf("unsupported wing quality %d", mainQuality)
	}
	if len(secondaryTemplateIDs) != wingSynthesisSecondaryCount || len(secondaryQualities) != wingSynthesisSecondaryCount {
		return 0, fmt.Errorf("normal wing synthesis requires exactly four secondary wings")
	}

	chanceByQuality := [...]int{100, 80, 50, 30}
	chance := chanceByQuality[mainQuality]
	for i := 0; i < wingSynthesisSecondaryCount; i++ {
		if secondaryTemplateIDs[i] <= 0 {
			return 0, fmt.Errorf("invalid secondary wing template at position %d", i+1)
		}
		if secondaryQualities[i] != mainQuality {
			return 0, fmt.Errorf("all synthesis wings must have the same quality")
		}
		if secondaryTemplateIDs[i] != mainTemplateID {
			chance -= wingSynthesisDifferentModelPenalty
		}
	}
	if chance < 0 {
		chance = 0
	}
	return chance, nil
}
