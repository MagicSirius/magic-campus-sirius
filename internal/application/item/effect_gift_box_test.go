package item

import (
	"math"
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestBuildGiftBoxChoices_RejectsPartialPonyCamName(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 1088, Name: "Camy"},
		{ID: 728, Name: "Dê Con II"},
		{ID: 1151, Name: "Loni"},
		{ID: 1177, Name: "Pony"},
	}
	choices, err := buildGiftBoxChoices("Tự chọn 1 Camy / Dê Con II / Loni/ Pony Cam", creatures, 0)
	if err == nil {
		t.Fatal("expected incomplete choice list to be rejected")
	}
	if len(choices) != 3 {
		t.Fatalf("resolved choices = %d, want 3 exact names", len(choices))
	}
	for _, choice := range choices {
		if choice.ID == 1177 {
			t.Fatal("Pony Cam must not be incorrectly matched to the base Pony template")
		}
	}
}

func TestBuildGiftBoxChoices_ResolvesNineVerified4817PetsAndPreservesQuality(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 903, Name: "Thỏ Baby"},
		{ID: 776, Name: "Momo"},
		{ID: 876, Name: "Nhím Xanh"},
		{ID: 735, Name: "Kim Hổ"},
		{ID: 722, Name: "Công Chúa Ác Ma"},
		{ID: 721, Name: "Hoàng Tử Thiên Sứ"},
		{ID: 1270, Name: "Kỳ Kỳ"},
		{ID: 1672, Name: "Hắc Nhân Mã"},
		{ID: 2145, Name: "Đại Thánh Chí Tôn"},
	}
	description := "Chọn 1 trong 10 pet: Thỏ Baby, Momo, Nhím Xanh, Kim Hổ, Công Chúa Ác Ma, Hoàng Tử Thiên Sứ, Kỳ Kỳ, Hắc Nhân Mã, Đại Thánh Chí Tôn phẩm chất 1.4."
	choices, err := buildGiftBoxChoices(description, creatures, parseDescriptionQuality(description))
	if err == nil {
		t.Fatal("expected incomplete source list to be rejected")
	}
	want := []int{903, 776, 876, 735, 722, 721, 1270, 1672, 2145}
	if len(choices) != len(want) {
		t.Fatalf("resolved choices = %d, want %d", len(choices), len(want))
	}
	for i, choice := range choices {
		if choice.ID != want[i] {
			t.Fatalf("choice[%d].ID = %d, want %d", i, choice.ID, want[i])
		}
		if math.Abs(choice.Quality-14) > 1e-9 {
			t.Fatalf("choice[%d].Quality = %.3f, want 14.0 Flash q", i, choice.Quality)
		}
	}
}

func TestBuildGiftBoxChoices_RejectsIncompleteTenPetBag(t *testing.T) {
	names := []string{"Thỏ Baby", "Momo", "Nhím Xanh", "Kim Hổ", "Công Chúa Ác Ma", "Hoàng Tử Thiên Sứ", "Kỳ Kỳ", "Hắc Nhân Mã", "Đại Thánh Chí Tôn"}
	creatures := make([]*models.CreatureTemplate, 0, len(names))
	for i, name := range names {
		creatures = append(creatures, &models.CreatureTemplate{ID: int64(i + 1), Name: name})
	}
	description := "Chọn 1 trong 10 pet: Thỏ Baby, Momo, Nhím Xanh, Kim Hổ, Công Chúa Ác Ma, Hoàng Tử Thiên Sứ, Kỳ Kỳ, Hắc Nhân Mã, Đại Thánh Chí Tôn phẩm chất 1.4."
	choices, err := buildGiftBoxChoices(description, creatures, parseDescriptionQuality(description))
	if err == nil {
		t.Fatal("expected bag with 9 recovered options against 10 declared to be rejected")
	}
	if len(choices) != 9 {
		t.Fatalf("resolved choices = %d, want 9 verified choices", len(choices))
	}
}

func TestBuildGiftBoxChoices_ResolvesAllFive5266PetOptions(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 2073, Name: "Thiên Ma Chiến Tướng"},
		{ID: 2075, Name: "Thái Cổ Cự Nhân"},
		{ID: 2076, Name: "Mãng Xà Thượng Cổ"},
		{ID: 1671, Name: "Nai Xanh"},
		{ID: 2074, Name: "Ma Nhãn"},
	}
	description := "Mở chọn nhận 1 trong 5 loại thuộc tính sau Lực (Thiên Ma Chiến Tướng), Nhẫn (Thái Cổ Cự Nhân), Trí (Mãng Xà Thượng Cổ), Xảo (Nai Xanh), Thần (Ma Nhãn)"
	choices, err := buildGiftBoxChoices(description, creatures, 0)
	if err != nil {
		t.Fatalf("buildGiftBoxChoices() error = %v", err)
	}
	want := []int{2073, 2075, 2076, 1671, 2074}
	if len(choices) != len(want) {
		t.Fatalf("resolved choices = %d, want %d", len(choices), len(want))
	}
	for i, choice := range choices {
		if choice.ID != want[i] {
			t.Fatalf("choice[%d].ID = %d, want %d", i, choice.ID, want[i])
		}
	}
}

func TestParseDescriptionQuality_PreservesHundredthsInFlashScale(t *testing.T) {
	if got := parseDescriptionQuality("pet phẩm chất 1.63"); math.Abs(got-16.3) > 1e-9 {
		t.Fatalf("parseDescriptionQuality() = %.4f, want 16.3 for Flash q", got)
	}
}

func TestBuildGiftBoxChoices_StripsBảoBảoSuffixWithoutMatchingEventMob(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 776, Name: "Momo", GrowBase: 0.8},
		{ID: 1085, Name: "Momo【Quái Vật Sự Kiện Quốc Khánh】", GrowBase: 1.0},
		{ID: 1419, Name: "Momo【Tiến Hóa】", GrowBase: 0.8},
	}
	description := "Chứa 1 pet Momo Bảo Bảo xanh lam phẩm chất 1.5"
	choices, err := buildGiftBoxChoices(description, creatures, parseDescriptionQuality(description))
	if err != nil {
		t.Fatalf("buildGiftBoxChoices() error = %v", err)
	}
	if len(choices) != 1 || choices[0].ID != 776 {
		t.Fatalf("choices = %#v, want only base pet Momo template 776", choices)
	}
}
