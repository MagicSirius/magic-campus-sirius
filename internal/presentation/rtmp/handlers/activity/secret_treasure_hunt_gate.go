package activity

import (
	"os"
	"strings"

	apptreasurehunt "mcgame-server/internal/application/treasurehunt"
)

// secretTreasureHuntTestModeEnabled is an explicit, opt-in panel inspection
// switch. It is disabled unless the exact value "true" is configured.
func secretTreasureHuntTestModeEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("SIRIUS_SECRET_TREASURE_HUNT_TEST_MODE")), "true")
}

// secretTreasureHuntEntryGatePayload keeps the event closed by default.
// Test mode opens only the Flash panel gate; gameplay remains disabled.
func secretTreasureHuntEntryGatePayload() map[string]interface{} {
	testMode := secretTreasureHuntTestModeEnabled()
	return map[string]interface{}{
		"openflag": testMode,
		"group":    testMode,
	}
}

// secretTreasureHuntPanelTestState preserves the real daily dice inventory
// but keeps movement disabled while board-resolution RPCs are still unavailable.
 // This is a response-only restriction; it does not persist CanPlay=false.
func secretTreasureHuntPanelTestState(state *apptreasurehunt.State) *apptreasurehunt.State {
	if state == nil {
		state = apptreasurehunt.NewState()
	}
	state.CanPlay = false
	state.Play = false
	return state
}
