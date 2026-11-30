// Open-sourced by BaoLT

package shop

import "fmt"

const globalShopDiscountPercent int64 = 40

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

// applyShopCurrencyDiscount discounts only the currencies covered by the
// Sirius policy: bound gold (3), gold (4), and Shop bonus / Epoint (223).
// Silver and all unrelated event currencies retain their original prices.
func applyShopCurrencyDiscount(base int64, currencyType int) int64 {
	switch currencyType {
	case 3, 4, 223:
		return applyGlobalShopDiscount(base)
	default:
		return base
	}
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
