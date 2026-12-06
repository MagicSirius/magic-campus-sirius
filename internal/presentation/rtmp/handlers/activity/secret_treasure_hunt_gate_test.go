package activity

import "testing"

func TestSecretTreasureHuntEntryGateMatchesFlashContractAndFailsClosed(t *testing.T) {
	payload := secretTreasureHuntEntryGatePayload()
	if len(payload) != 2 {
		t.Fatalf("entry gate has %d fields, want exactly openflag and group: %#v", len(payload), payload)
	}
	open, ok := payload["openflag"].(bool)
	if !ok || open {
		t.Fatalf("openflag = %#v, want bool(false) until schedule rules are verified", payload["openflag"])
	}
	group, ok := payload["group"].(bool)
	if !ok || group {
		t.Fatalf("group = %#v, want bool(false) until party rules are verified", payload["group"])
	}
}
