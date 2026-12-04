package item

import (
	"fmt"
	"math"
)

const WingPrefixSilverCost int64 = 50000

var wingPrefixOrderMultiplier = [...]float64{1, 1.03, 1.08, 1.15, 1.24, 1.34, 1.45, 1.57, 1.70, 1.84, 1.99}

// WingPrefixLimits returns unstarred attribute caps. Stars are applied by
// combat stat aggregation, not stored in the remodeled base values.
// Binding caps do not receive the wing order multiplier.
func WingPrefixLimits(displayColor, order int, base [4]int, bindBase int) ([4]int, int, error) {
	var result [4]int
	var quality float64
	switch displayColor {
	case 3:
		quality = 2.1
	case 4:
		quality = 3.5
	default:
		return result, 0, fmt.Errorf("invalid wing display color")
	}
	if order < 0 || order >= len(wingPrefixOrderMultiplier) || bindBase < 0 {
		return result, 0, fmt.Errorf("invalid wing order or binding base")
	}
	for i, value := range base {
		if value < 0 {
			return [4]int{}, 0, fmt.Errorf("invalid wing base attribute")
		}
		result[i] = int(math.Round(float64(value) * quality * wingPrefixOrderMultiplier[order]))
	}
	return result, int(math.Round(float64(bindBase) * quality)), nil
}
