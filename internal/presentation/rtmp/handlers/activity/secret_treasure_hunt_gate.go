package activity

import (
	"os"
	"strings"
)

// secretTreasureHuntEntryGatePayload keeps the event closed by default.
// A temporary panel-only test can be enabled with
// SIRIUS_SECRET_TREASURE_HUNT_TEST_MODE=true. This opens the Flash panel gate
// for integration/visual inspection only; gameplay RPCs remain independently
// unavailable until their authoritative implementations are complete.
func secretTreasureHuntEntryGatePayload() map[string]interface{} {
	testMode := strings.EqualFold(strings.TrimSpace(os.Getenv("SIRIUS_SECRET_TREASURE_HUNT_TEST_MODE")), "true")
	return map[string]interface{}{
		"openflag": testMode,
		"group":    testMode,
	}
}
