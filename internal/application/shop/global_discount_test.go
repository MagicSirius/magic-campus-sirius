package shop

import "testing"

func TestApplyGlobalShopDiscount(t *testing.T) {
	cases := []struct {
		base int64
		want int64
	}{
		{0, 0},
		{1, 1},
		{9, 5},
		{10, 6},
		{50, 30},
		{100, 60},
		{250, 150},
		{500, 300},
		{1000, 600},
		{10000, 6000},
	}
	for _, tc := range cases {
		if got := applyGlobalShopDiscount(tc.base); got != tc.want {
			t.Errorf("applyGlobalShopDiscount(%d) = %d, want %d", tc.base, got, tc.want)
		}
	}
}

func TestApplyShopCurrencyDiscountCoversAllFiveSiriusCurrencies(t *testing.T) {
	for _, currency := range []int{1, 2, 3, 4, 223} {
		if got := applyShopCurrencyDiscount(1000, currency); got != 600 {
			t.Errorf("currency %d: got %d, want 600", currency, got)
		}
	}
	for _, currency := range []int{0, 7, 61, 64, 999} {
		if got := applyShopCurrencyDiscount(1000, currency); got != 1000 {
			t.Errorf("unconfigured currency %d unexpectedly discounted: got %d", currency, got)
		}
	}
}

func TestCalculateShopTotalValidatesQuantityAndOverflow(t *testing.T) {
	if _, err := calculateShopTotal(10, 0); err == nil {
		t.Fatal("zero quantity must be rejected")
	}
	if _, err := calculateShopTotal(10, -1); err == nil {
		t.Fatal("negative quantity must be rejected")
	}
	if _, err := calculateShopTotal(2, int(^uint(0)>>1)); err == nil {
		t.Fatal("overflowing total must be rejected")
	}
	got, err := calculateShopTotal(60, 3)
	if err != nil || got != 180 {
		t.Fatalf("calculateShopTotal = %d, %v; want 180, nil", got, err)
	}
}

func TestApplyShopSpecialCurrencyDiscountOnlyDiscountsBonus(t *testing.T) {
	if got := applyShopSpecialCurrencyDiscount(1000, 223); got != 600 {
		t.Errorf("Bonus/Epoint price = %d, want 600", got)
	}
	for _, currency := range []int{1, 2, 3, 7, 19, 65, 224} {
		if got := applyShopSpecialCurrencyDiscount(1000, currency); got != 1000 {
			t.Errorf("special currency %d unexpectedly discounted: got %d", currency, got)
		}
	}
}
