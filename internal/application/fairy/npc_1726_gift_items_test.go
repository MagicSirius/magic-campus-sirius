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

func TestNPC1726FairySkillBooksHaveLearningMappings(t *testing.T) {
	skillBookIDs := []int{
		3579, 3580, 3581, 3582,
		3987, 3995, 3996, 3997, 3998,
		4000, 4001, 4003, 4004, 4005, 4006, 4007, 4008,
	}
	for _, itemID := range skillBookIDs {
		if skillID, ok := SkillItemToTblSkill[itemID]; !ok || skillID <= 0 {
			t.Errorf("fairy skill book item %d has no TBL_SKILL mapping", itemID)
		}
	}
	if ItemFairySkillUpItem != 3583 {
		t.Fatalf("fairy skill upgrade book = %d, want 3583", ItemFairySkillUpItem)
	}
}
