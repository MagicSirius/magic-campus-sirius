package activity

import (
	"testing"

	apptreasurehunt "mcgame-server/internal/application/treasurehunt"
)

func TestSecretTreasureHuntInitialPayloadMatchesFlashCallback(t *testing.T) {
	state := apptreasurehunt.NewState()
	data, canPlay, autoPlay := secretTreasureHuntInitialPayload(state)

	if data["atGridNum"] != 1 {
		t.Fatalf("start cell = %v, want 1", data["atGridNum"])
	}
	check, ok := data["check"].(map[string]interface{})
	if !ok || check["pt"] != false || check["xy"] != false {
		t.Fatalf("unexpected check flags: %#v", data["check"])
	}
	if canPlay["flag"] != true || canPlay["type"] != 0 {
		t.Fatalf("unexpected canPlay payload: %#v", canPlay)
	}
	if autoPlay["play"] != false {
		t.Fatalf("unexpected autoPlay payload: %#v", autoPlay)
	}
	if _, ok := data["nullGridMapData"].(map[string]interface{}); !ok {
		t.Fatalf("nullGridMapData must be a map: %#v", data["nullGridMapData"])
	}
	if _, ok := data["haveGo"].([]interface{}); !ok {
		t.Fatalf("haveGo must be an array: %#v", data["haveGo"])
	}
}
