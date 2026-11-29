package item

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestParseDescriptionQualityPreservesDecimals(t *testing.T) {
	tests := []struct {
		description string
		want        float64
	}{
		{"Phẩm chất 1.63", 1.63},
		{"phẩm chất 1,66", 1.66},
		{"pham chat 1.87", 1.87},
		{"Phẩm chất 1.9", 1.9},
		{"Chứa 3 pet 1.9 gồm Thỏ Baby", 1.9},
		{"phẩm chất cam 2.5", 2.5},
		{"thần thú ảo hóa cam 2.5 sau", 2.5},
	}
	for _, tt := range tests {
		if got := parseDescriptionQuality(tt.description); got != tt.want {
			t.Errorf("parseDescriptionQuality(%q) = %.2f, want %.2f", tt.description, got, tt.want)
		}
	}
}

func TestMatchGiftBoxCreatureNamesUsesWholeNamesAndLongestOverlap(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 1512, Name: " Công Chúa Ác Ma"},
		{ID: 1513, Name: "Ác Ma"},
		{ID: 722, Name: "Công Chúa Ác Ma"},
		{ID: 776, Name: "Momo"},
	}
	text := normalizePetSummonText("Có thể chọn nhận pet Công Chúa Ác Ma, Momo")
	got, err := matchGiftBoxCreatureNames(text, creatures)
	if err != nil {
		t.Fatalf("matchGiftBoxCreatureNames() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d matches, want 2 (full name and Momo)", len(got))
	}
	if got[0].ID != 722 || got[1].ID != 776 {
		t.Fatalf("matched IDs = [%d %d], want [722 776]", got[0].ID, got[1].ID)
	}
}

func TestMatchGiftBoxCreatureNamesKeepsAdjacentCommaSeparatedOptions(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 903, Name: "Thỏ Baby"},
		{ID: 776, Name: "Momo"},
		{ID: 876, Name: "Nhím Xanh"},
	}
	text := normalizePetSummonText("Thỏ Baby, Momo, Nhím Xanh")
	got, err := matchGiftBoxCreatureNames(text, creatures)
	if err != nil {
		t.Fatalf("matchGiftBoxCreatureNames() error = %v", err)
	}
	if len(got) != 3 || got[0].ID != 903 || got[1].ID != 776 || got[2].ID != 876 {
		t.Fatalf("matched IDs = %#v, want [903 776 876]", got)
	}
}

func TestMatchGiftBoxCreatureNamesHandlesLineBreaksAndDiacritics(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 903, Name: "Thỏ Baby"},
		{ID: 876, Name: "Nhím Xanh"},
	}
	text := normalizePetSummonText("Chọn nhận Thỏ\nBaby hoặc Nhím\nXanh")
	got, err := matchGiftBoxCreatureNames(text, creatures)
	if err != nil {
		t.Fatalf("matchGiftBoxCreatureNames() error = %v", err)
	}
	if len(got) != 2 || got[0].ID != 903 || got[1].ID != 876 {
		t.Fatalf("matched IDs = %#v, want [903 876]", got)
	}
}

func TestMatchGiftBoxCreatureNamesDoesNotTreatVariantAsBaseCreature(t *testing.T) {
	creatures := []*models.CreatureTemplate{{ID: 1177, Name: "Pony"}}
	text := normalizePetSummonText("Tự chọn 1 Camy / Dê Con II / Loni / Pony Cam")
	got, err := matchGiftBoxCreatureNames(text, creatures)
	if err != nil {
		t.Fatalf("matchGiftBoxCreatureNames() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("matched variant as base creature: %#v", got)
	}
}

func TestKnownIncompleteGiftBagsFailClosed(t *testing.T) {
	tests := []struct {
		id     int
		actual int
	}{
		{4817, 9},
		{5266, 4},
		{5978, 3},
		{6050, 0},
	}
	for _, tt := range tests {
		if err := validateGiftBoxChoiceCount(tt.id, tt.actual); err == nil {
			t.Errorf("validateGiftBoxChoiceCount(%d, %d) unexpectedly succeeded", tt.id, tt.actual)
		}
	}
}

func TestKnownCompleteGiftBagChoiceCounts(t *testing.T) {
	tests := map[int]int{
		2841: 3, 2842: 4, 3691: 11, 3847: 7, 4786: 5,
		6081: 9, 6082: 9, 6083: 9, 6084: 9, 6085: 9,
		6086: 9, 6087: 9, 6088: 9, 6089: 9,
	}
	for id, count := range tests {
		if err := validateGiftBoxChoiceCount(id, count); err != nil {
			t.Errorf("bag %d unexpectedly rejected: %v", id, err)
		}
	}
}
