package activity

import (
	"testing"

	apptreasurehunt "mcgame-server/internal/application/treasurehunt"
)

func TestSecretTreasureHuntEntryGateFailsClosedByDefault(t *testing.T) {
	t.Setenv("SIRIUS_SECRET_TREASURE_HUNT_TEST_MODE", "")
	payload := secretTreasureHuntEntryGatePayload()
	if len(payload) != 2 {
		t.Fatalf("entry gate has %d fields, want exactly openflag and group: %#v", len(payload), payload)
	}
	for _, key := range []string{"openflag", "group"} {
		value, ok := payload[key].(bool)
		if !ok || value {
			t.Fatalf("%s = %#v, want bool(false) by default", key, payload[key])
		}
	}
}

func TestSecretTreasureHuntEntryGateOpensOnlyInExplicitTestMode(t *testing.T) {
	t.Setenv("SIRIUS_SECRET_TREASURE_HUNT_TEST_MODE", "true")
	payload := secretTreasureHuntEntryGatePayload()
	for _, key := range []string{"openflag", "group"} {
		value, ok := payload[key].(bool)
		if !ok || !value {
			t.Fatalf("%s = %#v, want bool(true) in explicit panel test mode", key, payload[key])
		}
	}
}

func TestSecretTreasureHuntEntryGateRejectsOtherValues(t *testing.T) {
	for _, value := range []string{"1", "yes", "TRUE-ish", "false", ""} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("SIRIUS_SECRET_TREASURE_HUNT_TEST_MODE", value)
			payload := secretTreasureHuntEntryGatePayload()
			if payload["openflag"] != false || payload["group"] != false {
				t.Fatalf("unexpected open gate for value %q: %#v", value, payload)
			}
		})
	}
}

func TestSecretTreasureHuntPanelTestStatePreservesDailyDiceButDisablesMovement(t *testing.T) {
	state := apptreasurehunt.NewState()
	state.PTSZNum = 25
	state.XYSZNum = 2
	state.AllSZBuyNum = 9
	state.CanPlay = true
	state.Play = true

	got := secretTreasureHuntPanelTestState(state)
	if got.PTSZNum != 25 || got.XYSZNum != 2 || got.AllSZBuyNum != 9 {
		t.Fatalf("test state must preserve dice inventory: normal=%d special=%d purchased=%d", got.PTSZNum, got.XYSZNum, got.AllSZBuyNum)
	}
	if got.CanPlay || got.Play {
		t.Fatalf("test state must be non-playable: canPlay=%v play=%v", got.CanPlay, got.Play)
	}
}
