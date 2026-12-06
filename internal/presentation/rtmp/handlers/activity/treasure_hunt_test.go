package activity

import (
	"testing"

	apptreasurehunt "mcgame-server/internal/application/treasurehunt"
)

func TestSecretTreasureHuntLoadPayloadMatchesFlashCallback(t *testing.T) {
	state := &apptreasurehunt.State{
		AtGridNum: 12, PTSZNum: 3, XYSZNum: 2, AllSZBuyNum: 4,
		Check: map[string]bool{"pt": false, "xy": true},
		NullGridMapData: map[int]int{12: 8},
		HaveGo: []int{1, 2, 8},
		CanPlay: false, PenaltyType: 15, Play: true,
	}

	data, canPlay, autoPlay := secretTreasureHuntLoadPayload(state)
	if data["atGridNum"] != 12 || data["ptSZnum"] != 3 || data["xySZnum"] != 2 {
		t.Fatalf("unexpected Flash data payload: %#v", data)
	}
	if canPlay["flag"] != false || canPlay["type"] != 15 {
		t.Fatalf("unexpected can-play callback payload: %#v", canPlay)
	}
	if autoPlay["play"] != true {
		t.Fatalf("unexpected auto-play callback payload: %#v", autoPlay)
	}
	if data["haveGo"] == nil || data["nullGridMapData"] == nil || data["check"] == nil {
		t.Fatalf("Flash board state is incomplete: %#v", data)
	}
}

func TestSecretTreasureHuntLoadPayloadUsesSafeDefault(t *testing.T) {
	data, canPlay, autoPlay := secretTreasureHuntLoadPayload(nil)
	if data["atGridNum"] != 1 || data["ptSZnum"] != 0 || data["xySZnum"] != 0 {
		t.Fatalf("unexpected initial state: %#v", data)
	}
	if canPlay["flag"] != true || autoPlay["play"] != false {
		t.Fatalf("unexpected initial activity flags: canPlay=%#v autoPlay=%#v", canPlay, autoPlay)
	}
	check, ok := data["check"].(map[string]interface{})
	if !ok || check["pt"] != false || check["xy"] != false {
		t.Fatalf("first dice purchases must require confirmation: %#v", data["check"])
	}
}
