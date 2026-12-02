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

// CalculateWingStarSuccessChance mirrors the chance displayed by the original
// Flash wing panel. The client indexes the next star level (currentStar+1),
// multiplies by the selected 1..5 star stones, then truncates integer division
// by five. The caller remains responsible for validating ownership/materials,
// consuming items, rolling the result, and persisting the new star level.
func CalculateWingStarSuccessChance(currentStar, stoneCount int) (int, error) {
	const maxWingStar = 10
	if currentStar < 0 || currentStar >= maxWingStar {
		return 0, fmt.Errorf("unsupported current wing star level %d", currentStar)
	}
	if stoneCount < 1 || stoneCount > 5 {
		return 0, fmt.Errorf("wing star stone count must be between 1 and 5")
	}

	// EQUIPT_STAR_SUCCESS from the original Flash GamePredef.as.
	successByNextLevel := [...]int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30}
	chance := successByNextLevel[currentStar+1] * stoneCount / 5
	if chance > 100 {
		chance = 100
	}
	return chance, nil
}
