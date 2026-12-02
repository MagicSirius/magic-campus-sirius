package item

import (
	"context"
	"math"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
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


func TestVerifiedPetGiftBoxesExposeEveryExpectedChoice(t *testing.T) {
	want := map[int][]int{
		1178: {455}, 1310: {91}, 1326: {19, 20}, 1398: {447},
		1529: {487}, 1532: {488}, 1625: {87}, 1877: {486},
		2019: {71}, 2084: {721}, 2085: {722}, 2262: {776},
		2516: {876}, 2789: {903}, 2815: {953}, 3254: {1088},
		3312: {1151}, 3402: {1177}, 3624: {1270}, 4190: {1672},
		4840: {728}, 5233: {2071}, 5937: {2145}, 6132: {2221},
	}
	if len(verifiedPetGiftChoices) != len(want) {
		t.Fatalf("verified pet gift mappings = %d, want %d", len(verifiedPetGiftChoices), len(want))
	}
	handler := &giftBoxEffectHandler{}
	for itemID, templateIDs := range want {
		tpl := &models.ItemTemplateTemplate{ID: int64(itemID), Type: 550, UseType: 1}
		if !handler.CanHandle(tpl) {
			t.Errorf("gift item %d is not handled", itemID)
		}
		choices, ok := verifiedPetGiftBoxChoices(itemID)
		if !ok || len(choices) != len(templateIDs) {
			t.Errorf("item %d choices = %#v, want %v", itemID, choices, templateIDs)
			continue
		}
		for i, choice := range choices {
			if choice.TableType != 12 || choice.ID != templateIDs[i] || choice.StackNum != 1 || choice.Quality != 15 {
				t.Errorf("item %d choice[%d] = %#v, want creature %d with q=15", itemID, i, choice, templateIDs[i])
			}
		}
	}
}

func TestVerifiedPetGiftBoxApplyBuildsChoiceUIForValentinesPack(t *testing.T) {
	handler := &giftBoxEffectHandler{}
	result, err := handler.Apply(context.Background(), nil, &domainchar.Character{ID: 1}, nil,
		&models.ItemTemplateTemplate{ID: 1326, Type: 550, UseType: 1})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if result.GiftBox == nil || result.ConsumeItem || result.GiftBox.GetNum != 1 {
		t.Fatalf("Apply() result = %#v, want one-of-two choice UI without consuming before selection", result)
	}
	if len(result.GiftBox.Choices) != 2 || result.GiftBox.Choices[0].ID != 19 || result.GiftBox.Choices[1].ID != 20 {
		t.Fatalf("choices = %#v, want pet templates [19 20]", result.GiftBox.Choices)
	}
}


func TestBeginnerWingGiftPackUsesRandomAwardFlowNotSelectableGiftBox(t *testing.T) {
	handler := &giftBoxEffectHandler{}
	tpl := &models.ItemTemplateTemplate{
		ID: 2829, Type: 550, UseType: 1,
		Name: "Túi Quà Cánh Sơ Cấp",
		Description: "Ngẫu nhiên nhận được 1 trong 3 loại cánh (Thiên Sứ, Ác Ma hoặc Bích Không)",
	}
	if handler.CanHandle(tpl) {
		t.Fatal("beginner wing gift pack must use the random TBL_ITEM_AWARD flow, not the selectable gift-box UI")
	}
}

func TestGiftBoxHandlerRecognizesPortuguesePetChoiceDescription(t *testing.T) {
	handler := &giftBoxEffectHandler{}
	tpl := &models.ItemTemplateTemplate{
		ID: 7991, Type: 550, UseType: 1,
		Name: "Pacote de Escolha de Mascote",
		Description: "Permite escolher 1 entre 2 mascotes: Princesa Momo, Coelhinho Baby. Qualidade 1,5.",
	}
	if !handler.CanHandle(tpl) {
		t.Fatal("Portuguese pet choice package must be routed to the gift-box handler")
	}
	if got := expectedGiftBoxChoiceCount(tpl.Description); got != 2 {
		t.Fatalf("expected choice count = %d, want 2", got)
	}
	creatures := []*models.CreatureTemplate{
		{ID: 776, Name: "Princesa Momo", GrowBase: 0.8},
		{ID: 903, Name: "Coelhinho Baby", GrowBase: 0.8},
	}
	choices, err := buildGiftBoxChoices(tpl.Description, creatures, parseDescriptionQuality(tpl.Description))
	if err != nil {
		t.Fatalf("buildGiftBoxChoices() error = %v", err)
	}
	if len(choices) != 2 || choices[0].ID != 776 || choices[1].ID != 903 {
		t.Fatalf("choices = %#v, want creature templates [776 903]", choices)
	}
	if math.Abs(choices[0].Quality-15) > 1e-9 {
		t.Fatalf("choice quality = %.2f, want Flash q=15", choices[0].Quality)
	}
}

func TestGiftBoxHandlerDoesNotCapturePortugueseRandomPetPackage(t *testing.T) {
	handler := &giftBoxEffectHandler{}
	tpl := &models.ItemTemplateTemplate{
		ID: 7992, Type: 550, UseType: 1,
		Name: "Pacote Aleatório de Mascotes",
		Description: "Receba aleatoriamente 1 mascote.",
	}
	if handler.CanHandle(tpl) {
		t.Fatal("random pet package must not be routed to the selectable gift-box handler")
	}
}
