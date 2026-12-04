package item

import "fmt"

const WingPrefixMaterialTemplateID = 2937

// WingPrefixMaterialCount uses the Flash display color, not the generic
// equipment quality index or the database color code.
func WingPrefixMaterialCount(displayColor int) (int, error) {
	switch displayColor {
	case 3:
		return 5, nil
	case 4:
		return 15, nil
	default:
		return 0, fmt.Errorf("wing remodeling requires purple or orange quality")
	}
}
