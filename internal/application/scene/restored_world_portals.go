package scene

// The original scene item names match the opposite map names for these
// reciprocal pairs. Only apply to the expected source map and missing From.
func restoredWorldPortalDestination(gateID, mapID int) int {
	switch {
	case gateID == 3471 && mapID == 44:
		return 3472
	case gateID == 3472 && mapID == 21:
		return 3471
	case gateID == 1723 && mapID == 2001:
		return 1728
	case gateID == 1728 && mapID == 2002:
		return 1723
	default:
		return 0
	}
}
