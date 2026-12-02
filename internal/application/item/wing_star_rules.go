package item

import "fmt"

const (
	WingStarMaterialTemplateID = 2906
	WingStarMaterialsPerAttempt = 5
	WingStarMaximumLevel = 10
)

// Official wing guide (4323) success chance indexed by current star level.
// A wing at +0 or +1 upgrades with 100%; +2 with 90%; ... +9 with 30%.
var wingStarSuccessChance = [...]int{100, 100, 90, 80, 70, 60, 50, 30, 30, 30}

// WingStarAttemptResult describes the deterministic state transition after
// the server has securely rolled the attempt. The caller remains responsible
// for validating/consuming five item-2906 materials and persisting the result
// atomically with the wing instance.
type WingStarAttemptResult struct {
	NextLevel int
	Chance    int
	Success   bool
}

// ResolveWingStarAttempt applies the official 4323 success/failure progression.
// On failure, the star level drops as specified by the guide:
// +2→+1, +3→+2, +4→+3, +5→+4, +6→+4, +7→+5, +8/+9→+0.
func ResolveWingStarAttempt(currentLevel int, roll int) (WingStarAttemptResult, error) {
	if currentLevel < 0 || currentLevel >= WingStarMaximumLevel {
		return WingStarAttemptResult{}, fmt.Errorf("wing star level must be between 0 and 9")
	}
	if roll < 0 || roll >= 100 {
		return WingStarAttemptResult{}, fmt.Errorf("wing star roll must be between 0 and 99")
	}

	chance := wingStarSuccessChance[currentLevel]
	if roll < chance {
		return WingStarAttemptResult{NextLevel: currentLevel + 1, Chance: chance, Success: true}, nil
	}

	next := currentLevel
	switch currentLevel {
	case 0, 1:
		next = currentLevel
	case 2:
		next = 1
	case 3:
		next = 2
	case 4:
		next = 3
	case 5:
		next = 4
	case 6:
		next = 4
	case 7:
		next = 5
	case 8, 9:
		next = 0
	}
	return WingStarAttemptResult{NextLevel: next, Chance: chance, Success: false}, nil
}
