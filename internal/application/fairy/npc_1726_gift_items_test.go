package fairy

import "testing"

func TestFairyGiftItemToTidMatchesNPC1726Shop(t *testing.T) {
	want := map[int]int{
		3394: 2,
		3395: 3,
		3396: 4,
		3397: 5,
		3398: 6,
		3609: 7,
		4030: 11,
	}
	if len(FairyGiftItemToTid) != len(want) {
		t.Fatalf("gift bag mappings = %d, want %d", len(FairyGiftItemToTid), len(want))
	}
	for itemID, tid := range want {
		if got := FairyGiftItemToTid[itemID]; got != tid {
			t.Errorf("item %d maps to fairy template %d, want %d", itemID, got, tid)
		}
	}
}
