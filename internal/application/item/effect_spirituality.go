// Open-sourced by BaoLT
package item

import (
	"context"
	crand "crypto/rand"
	"fmt"
	"math/big"
	"strconv"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

// spiritualityCrystalAmounts contains the original fixed-value cultivation
// crystals. Template 2480 is the advanced, level-scaled crystal.
var spiritualityCrystalAmounts = map[int]int{
	2336: 400000, // Kết Tinh Thần Tu
	2992: 20000,  // Kết Tinh Thần Tu A
	2993: 50000,  // Kết Tinh Thần Tu B
	2994: 100000, // Kết Tinh Thần Tu C
}

const (
	advancedSpiritualityCrystalTemplateID = 2480
	luxurySpiritualityBagTemplateID = 5903
	luxurySpiritualityBagMinPoints = 30000000
	luxurySpiritualityBagMaxPoints = 200000000
)

type spiritualityCrystalEffectHandler struct{}

func (h *spiritualityCrystalEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil || int(tpl.Type) != 550 {
		return false
	}
	if _, ok := spiritualityCrystalAmounts[int(tpl.ID)]; ok {
		return true
	}
	return int(tpl.ID) == advancedSpiritualityCrystalTemplateID || int(tpl.ID) == luxurySpiritualityBagTemplateID
}

func (h *spiritualityCrystalEffectHandler) Apply(_ context.Context, _ *UseContext, char *character.Character,
	_ *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if char == nil || !h.CanHandle(tpl) {
		return nil, pkgerrors.ErrCannotUseItem
	}

	amount, ok := spiritualityCrystalAmounts[int(tpl.ID)]
	if !ok && int(tpl.ID) == advancedSpiritualityCrystalTemplateID {
		// Sirius level scaling for the advanced crystal: 2,500 cultivation
		// points per character level (125,000 at Lv50 through 400,000 at Lv160).
		level := char.Level
		if level < 50 {
			level = 50
		}
		if level > 160 {
			level = 160
		}
		amount = level * 2500
	}
	if int(tpl.ID) == luxurySpiritualityBagTemplateID {
		var err error
		amount, err = randomSpiritualityBagPoints()
		if err != nil {
			return nil, fmt.Errorf("roll luxury spirituality bag %d: %w", tpl.ID, err)
		}
	}
	if amount <= 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}
	if err := char.AddCurrency(character.CurrencySpirituality, amount); err != nil {
		return nil, fmt.Errorf("grant spirituality from item %d: %w", tpl.ID, err)
	}

	descriptor, ok := character.GameCurrencyDescriptor(character.CurrencySpirituality)
	if !ok {
		return nil, fmt.Errorf("spirituality currency descriptor is missing")
	}
	result := NewEffectResult()
	result.RefreshCharacterView = true
	result.GrantedCurrencies = append(result.GrantedCurrencies, GrantedCurrencyResult{
		ClientKey: descriptor.ClientKey,
		Delta:     int64(amount),
		Total:     spiritualityTotal(char),
		Label:     descriptor.Label,
	})
	result.Message = fmt.Sprintf("Você recebeu %d pontos de cultivo espiritual.", amount)
	return result, nil
}

func spiritualityTotal(char *character.Character) float64 {
	total, err := strconv.ParseInt(char.Spirituality, 10, 64)
	if err != nil {
		return 0
	}
	return float64(total)
}


// randomSpiritualityBagPoints returns an inclusive cryptographically secure
// roll between 30,000,000 and 200,000,000 spirituality points.
func randomSpiritualityBagPoints() (int, error) {
	span := big.NewInt(int64(luxurySpiritualityBagMaxPoints - luxurySpiritualityBagMinPoints + 1))
	value, err := crand.Int(crand.Reader, span)
	if err != nil {
		return 0, err
	}
	return luxurySpiritualityBagMinPoints + int(value.Int64()), nil
}
