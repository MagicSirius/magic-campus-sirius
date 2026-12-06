// Open-sourced by BaoLT

package shop

import (
	"fmt"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

const globalShopDiscountPercent int64 = 40

// These are the catalog shops rendered by the Flash SystemShopPanel.
// Their reference prices are already the intended full prices and must not
// receive the Sirius-wide NPC-shop discount. The Hot/Discount/New/Limit
// lists are status-based views over these same shop slots.
var marketCatalogShopIDs = map[int]struct{}{
	35: {}, // Scrolls
	36: {}, // Jewels
	65: {}, // Treasures
	66: {}, // Materials
	67: {}, // Pets
	70: {}, // Points
	81: {}, // Books
	88: {}, // Fashion
	89: {}, // Flyers
}

func isMarketCatalogSlot(slot *models.ShopSlotTemplate) bool {
	if slot == nil {
		return false
	}
	_, ok := marketCatalogShopIDs[int(slot.Sid)]
	return ok
}

func applySlotCurrencyDiscount(slot *models.ShopSlotTemplate, base int64, currencyType int) int64 {
	if isMarketCatalogSlot(slot) {
		return base
	}
	return applyShopCurrencyDiscount(base, currencyType)
}

func applySlotSpecialCurrencyDiscount(slot *models.ShopSlotTemplate, base int64, currencyType int) int64 {
	if isMarketCatalogSlot(slot) {
		return base
	}
	return applyShopSpecialCurrencyDiscount(base, currencyType)
}

// applyGlobalShopDiscount applies the Sirius-wide 40% reduction to a positive
// price. Integer arithmetic is intentional: the displayed and charged values
// must be identical. A positive item never becomes free due to rounding.
func applyGlobalShopDiscount(base int64) int64 {
	if base <= 0 {
		return 0
	}
	discounted := (base/100)*60 + (base%100)*60/100
	if discounted < 1 {
		return 1
	}
	return discounted
}

// applyShopCurrencyDiscount applies the Sirius-wide discount to the five
// currencies covered by the Shop policy: the four base Shop currency
// selectors (1-4) and Bonus/Epoint (223). Other special currencies are
// intentionally not discounted.
func applyShopCurrencyDiscount(base int64, currencyType int) int64 {
	switch currencyType {
	case 1, 2, 3, 4, 223:
		return applyGlobalShopDiscount(base)
	default:
		return base
	}
}

func applyShopSpecialCurrencyDiscount(base int64, currencyType int) int64 {
	if currencyType == character.CurrencyExPoint {
		return applyGlobalShopDiscount(base)
	}
	return base
}

func calculateShopTotal(unitPrice int64, amount int) (int64, error) {
	if amount <= 0 {
		return 0, fmt.Errorf("purchase amount must be positive")
	}
	if unitPrice < 0 || (unitPrice > 0 && int64(amount) > int64(^uint64(0)>>1)/unitPrice) {
		return 0, fmt.Errorf("shop price overflow")
	}
	return unitPrice * int64(amount), nil
}

// shopSlotClientDTO emits the Flash client's camelCase slot fields. Prices
// shown in the client match the amount charged by the Shop purchase handlers.
func shopSlotClientDTO(slot *models.ShopSlotTemplate, shopType int) map[string]interface{} {
	baseGold := int64(slot.Gold)
	baseMoney := int64(slot.Money)
	basePoint := int64(slot.Point)
	pNum1 := int64(slot.PNum1)
	pNum2 := int64(slot.PNum2)
	return map[string]interface{}{
		"id":       slot.ID,
		"amount":   int(slot.Amount),
		// Static NPC shop slots do not have a per-player stock counter.
		// -1 is the Flash client sentinel for unlimited availability.
		"currentAmount": -1,
		"shopType":      shopType,
		"gold":     applySlotCurrencyDiscount(slot, baseGold, 4),
		"gt":       int(slot.Gt),
		"itemId":   int(slot.ItemID),
		"money":    applySlotCurrencyDiscount(slot, baseMoney, 2),
		"pNum1":    applySlotSpecialCurrencyDiscount(slot, pNum1, int(slot.PType1)),
		"pNum2":    applySlotSpecialCurrencyDiscount(slot, pNum2, int(slot.PType2)),
		"pType1":   int(slot.PType1),
		"pType2":   int(slot.PType2),
		"point":    applySlotCurrencyDiscount(slot, basePoint, character.CurrencyExPoint),
		"position": int(slot.Position),
		// priceAll remains the original reference/bulk-buy field. It is not
		// the per-item amount charged by BuyItem.
		"priceAll": baseGold,
		"quality":  int(slot.Quality),
		"r":        slot.R,
		"sale":     slot.Sale,
		"sid":      int(slot.Sid),
		"st":       int(slot.St),
		"type":     int(slot.Type),
	}
}
