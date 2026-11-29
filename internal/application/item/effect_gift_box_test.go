package item

import (
	"strconv"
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


func TestKnownPetGiftBagDescriptionsResolveExpectedOptions(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 903, Name: "Thỏ Baby"},
		{ID: 776, Name: "Momo"},
		{ID: 876, Name: "Nhím Xanh"},
		{ID: 2145, Name: "Đại Thánh Chí Tôn"},
		{ID: 721, Name: "Hoàng Tử Thiên Sứ"},
		{ID: 735, Name: "Kim Hổ"},
		{ID: 722, Name: "Công Chúa Ác Ma"},
		{ID: 1270, Name: "Kỳ Kỳ"},
		{ID: 1672, Name: "Hắc Nhân Mã"},
		{ID: 2246, Name: "Võ Sĩ Shiba"},
		{ID: 2249, Name: "Burin"},
		{ID: 1122, Name: "Ma Thạch Tượng"},
		{ID: 1120, Name: "Hỏa Cơ Giáp"},
		{ID: 824, Name: "Bạo Liệt Long"},
		{ID: 1000, Name: "Thợ Săn Eskimos"},
		{ID: 1115, Name: "Bàn Thạch Long"},
	}
	tests := []struct {
		id          int
		description string
		want        []int
	}{
		{2841, "Chứa 3 pet 1.9 gồm Thỏ Baby, Momo, Nhím Xanh. Có thể chọn nhận 1 trong 3", []int{903, 776, 876}},
		{2842, "Chứa 4 pet 1.5 gồm Thỏ Baby, Momo, Nhím Xanh, Đại Thánh Chí Tôn. Có thể chọn nhận 1 trong 4", []int{903, 776, 876, 2145}},
		{3691, "Chọn nhận 1 pet tím phẩm chất 1.9: Đại Thánh Chí Tôn, Momo, Hoàng Tử Thiên Sứ, Kim Hổ, Thỏ Baby, Nhím Xanh, Công Chúa Ác Ma, Kỳ Kỳ, Hắc Nhân Mã, Võ Sĩ Shiba, Burin", []int{2145, 776, 721, 735, 903, 876, 722, 1270, 1672, 2246, 2249}},
		{3847, "Chọn nhận 1 pet Thỏ Baby, Momo, Nhím Xanh, Kim Hổ, Công Chúa Ác Ma, Hoàng Tử Thiên Sứ, Kỳ Kỳ phẩm chất cam 2.5", []int{903, 776, 876, 735, 722, 721, 1270}},
		{4786, "Khi mở có thể chọn nhận 1 thần thú ảo hóa cam 2.5 sau: Ma Thạch Tượng, Hỏa Cơ Giáp, Bạo Liệt Long, Thợ Săn Eskimos, Bàn Thạch Long", []int{1122, 1120, 824, 1000, 1115}},
		{4817, "Chọn 1 trong 10 pet: Thỏ Baby, Momo, Nhím Xanh, Kim Hổ, Công Chúa Ác Ma, Hoàng Tử Thiên Sứ, Kỳ Kỳ, Hắc Nhân Mã, Đại Thánh Chí Tôn phẩm chất 1.4.", []int{903, 776, 876, 735, 722, 721, 1270, 1672, 2145}},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.id), func(t *testing.T) {
			got, err := matchGiftBoxCreatureNames(normalizePetSummonText(tt.description), creatures)
			if err != nil {
				t.Fatalf("matchGiftBoxCreatureNames() error = %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("matched %d creatures, want %d: %#v", len(got), len(tt.want), got)
			}
			for i, creature := range got {
				if int(creature.ID) != tt.want[i] {
					t.Fatalf("choice %d has ID %d, want %d", i, creature.ID, tt.want[i])
				}
			}
			if err := validateGiftBoxChoiceCount(tt.id, len(got)); tt.id == 4817 && err == nil {
				t.Fatalf("bag %d should remain blocked because its description claims 10 options", tt.id)
			} else if tt.id != 4817 && err != nil {
				t.Fatalf("bag %d unexpectedly rejected: %v", tt.id, err)
			}
		})
	}
}

func TestUnresolvedPetGiftBagDescriptionsDoNotInventOptions(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 2073, Name: "Thiên Ma Chiến Tướng"},
		{ID: 2075, Name: "Thái Cổ Cự Nhân"},
		{ID: 2076, Name: "Mãng Xà Thượng Cổ"},
		{ID: 1671, Name: "Nai Xanh"},
		{ID: 2074, Name: "Ma Nhãn"},
		{ID: 1088, Name: "Camy"},
		{ID: 728, Name: "Dê Con II"},
		{ID: 1151, Name: "Loni"},
		{ID: 1177, Name: "Pony"},
	}
	tests := []struct {
		id          int
		description string
		want        []int
	}{
		{5266, "Mở chọn nhận 1 trong 5 loại thuộc tính sau Lực (Thiên Ma Chiến Tướng), Nhẫn (Thái Cổ Cự Nhân), Trí (Mãng Xà Thượng Cổ), Xảo (Nai Xanh), Thần (Ma Nhãn)", []int{2073, 2075, 2076, 1671, 2074}},
		{5978, "Tự chọn 1 Camy / Dê Con II / Loni / Pony Cam", []int{1088, 728, 1151}},
		{6050, "Chứa 12 pet lam (tự chọn 1 loại) và 1 Nội Đơn Tinh Linh", nil},
	}
	for _, tt := range tests {
		got, err := matchGiftBoxCreatureNames(normalizePetSummonText(tt.description), creatures)
		if err != nil {
			t.Fatalf("bag %d matcher error = %v", tt.id, err)
		}
		if len(got) != len(tt.want) {
			t.Fatalf("bag %d matched %d creatures, want %d", tt.id, len(got), len(tt.want))
		}
		for i, creature := range got {
			if int(creature.ID) != tt.want[i] {
				t.Fatalf("bag %d choice %d has ID %d, want %d", tt.id, i, creature.ID, tt.want[i])
			}
		}
		err = validateGiftBoxChoiceCount(tt.id, len(got))
		if tt.id == 5266 && err != nil {
			t.Fatalf("bag %d should be complete after restoring creature 2074: %v", tt.id, err)
		}
		if tt.id != 5266 && err == nil {
			t.Fatalf("bag %d should remain blocked until missing options are recovered", tt.id)
		}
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
		2841: 3, 2842: 4, 3691: 11, 3847: 7, 4786: 5, 5266: 5,
		6081: 9, 6082: 9, 6083: 9, 6084: 9, 6085: 9,
		6086: 9, 6087: 9, 6088: 9, 6089: 9,
	}
	for id, count := range tests {
		if err := validateGiftBoxChoiceCount(id, count); err != nil {
			t.Errorf("bag %d unexpectedly rejected: %v", id, err)
		}
	}
}
