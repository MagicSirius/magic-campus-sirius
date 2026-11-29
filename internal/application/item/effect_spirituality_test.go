package item

import (
	"context"
	"fmt"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func TestSpiritualityCrystalEffectHandler_AppliesKnownCrystals(t *testing.T) {
	tests := []struct {
		templateID int
		amount int
	}{
		{templateID: 2336, amount: 400000},
		{templateID: 2992, amount: 20000},
		{templateID: 2993, amount: 50000},
		{templateID: 2994, amount: 100000},
	}
	h := &spiritualityCrystalEffectHandler{}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("template_%d", tt.templateID), func(t *testing.T) {
			char := &character.Character{ID: 1, Level: 100, Spirituality: "1000"}
			tpl := &models.ItemTemplateTemplate{ID: int64(tt.templateID), Type: 550}
			result, err := h.Apply(context.Background(), nil, char, &domainitem.Item{ID: 1}, tpl)
			if err != nil {
				t.Fatalf("Apply() error = %v", err)
			}
			if got, want := char.Spirituality, fmt.Sprintf("%d", 1000+tt.amount); got != want {
				t.Fatalf("spirituality balance = %s, want %s", got, want)
			}
			if len(result.GrantedCurrencies) != 1 || result.GrantedCurrencies[0].Delta != int64(tt.amount) {
				t.Fatalf("granted currencies = %#v, want delta %d", result.GrantedCurrencies, tt.amount)
			}
			if result.GrantedCurrencies[0].ClientKey != "spirituality" || !result.RefreshCharacterView || !result.ConsumeItem {
				t.Fatalf("unexpected result payload: %#v", result)
			}
		})
	}
}

func TestSpiritualityCrystalEffectHandler_AdvancedCrystalScalesByLevel(t *testing.T) {
	h := &spiritualityCrystalEffectHandler{}
	for _, tc := range []struct{ level, want int }{{50, 125000}, {100, 250000}, {160, 400000}, {200, 400000}} {
		char := &character.Character{ID: 1, Level: tc.level, Spirituality: "0"}
		tpl := &models.ItemTemplateTemplate{ID: advancedSpiritualityCrystalTemplateID, Type: 550}
		result, err := h.Apply(context.Background(), nil, char, &domainitem.Item{ID: 1}, tpl)
		if err != nil {
			t.Fatalf("level %d: Apply() error = %v", tc.level, err)
		}
		if got := result.GrantedCurrencies[0].Delta; got != int64(tc.want) {
			t.Fatalf("level %d: grant = %d, want %d", tc.level, got, tc.want)
		}
	}
}

func TestSpiritualityCrystalEffectHandler_RejectsOtherItems(t *testing.T) {
	h := &spiritualityCrystalEffectHandler{}
	if h.CanHandle(&models.ItemTemplateTemplate{ID: 9999, Type: 550}) {
		t.Fatal("unrelated type-550 item must not be handled as a spirituality crystal")
	}
	if h.CanHandle(&models.ItemTemplateTemplate{ID: 2336, Type: 500}) {
		t.Fatal("crystal ID with wrong item type must not be handled")
	}
}

func TestSpiritualityCrystalEffectHandler_LuxuryBagGrantsRandomPoints(t *testing.T) {
	h := &spiritualityCrystalEffectHandler{}
	for i := 0; i < 100; i++ {
		char := &character.Character{ID: 1, Level: 100, Spirituality: "0"}
		tpl := &models.ItemTemplateTemplate{ID: luxurySpiritualityBagTemplateID, Type: 550}
		result, err := h.Apply(context.Background(), nil, char, &domainitem.Item{ID: 1}, tpl)
		if err != nil {
			t.Fatalf("iteration %d: Apply() error = %v", i, err)
		}
		if len(result.GrantedCurrencies) != 1 {
			t.Fatalf("iteration %d: expected one currency grant, got %#v", i, result.GrantedCurrencies)
		}
		got := result.GrantedCurrencies[0].Delta
		if got < luxurySpiritualityBagMinPoints || got > luxurySpiritualityBagMaxPoints {
			t.Fatalf("iteration %d: rolled %d outside [%d,%d]", i, got, luxurySpiritualityBagMinPoints, luxurySpiritualityBagMaxPoints)
		}
		if char.Spirituality != fmt.Sprintf("%d", got) {
			t.Fatalf("iteration %d: persisted character balance %s, want %d", i, char.Spirituality, got)
		}
		if !result.ConsumeItem || !result.RefreshCharacterView || result.GrantedCurrencies[0].ClientKey != "spirituality" {
			t.Fatalf("iteration %d: unexpected effect result %#v", i, result)
		}
	}
}

func TestRandomSpiritualityBagPoints_InclusiveBounds(t *testing.T) {
	for i := 0; i < 100; i++ {
		got, err := randomSpiritualityBagPoints()
		if err != nil {
			t.Fatalf("randomSpiritualityBagPoints() error = %v", err)
		}
		if got < 30000000 || got > 200000000 {
			t.Fatalf("random roll %d outside inclusive bounds", got)
		}
	}
}
