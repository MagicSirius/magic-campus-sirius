package shop

import (
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

func TestShopSlotClientDTOShowsDiscountedPrices(t *testing.T) {
	slot := &models.ShopSlotTemplate{
		ID: 42, Gold: 1000, Money: 250, Point: 500, Amount: 25,
		PType1: float64(character.CurrencyExPoint), PNum1: 100,
		PType2: float64(character.CurrencyArenaPoint), PNum2: 50,
		Sid: 7, ItemID: 9001, Type: 29,
	}
	dto := shopSlotClientDTO(slot, 2)
	if dto["itemId"] != 9001 || dto["type"] != 29 {
		t.Fatalf("item identity fields = itemId:%v type:%v, want 9001/29", dto["itemId"], dto["type"])
	}
	if dto["shopType"] != 2 {
		t.Fatalf("shopType = %v, want parent shop type 2", dto["shopType"])
	}
	if dto["currentAmount"] != -1 {
		t.Fatalf("currentAmount = %v, want -1 (unlimited static shop stock)", dto["currentAmount"])
	}
	if dto["amount"] != 25 {
		t.Fatalf("amount = %v, want configured max-purchase field 25", dto["amount"])
	}
	if dto["gold"] != int64(600) {
		t.Fatalf("gold = %v, want 600", dto["gold"])
	}
	if dto["point"] != int64(300) {
		t.Fatalf("point = %v, want 300", dto["point"])
	}
	if dto["pNum1"] != int64(60) {
		t.Fatalf("pNum1 = %v, want 60", dto["pNum1"])
	}
	if dto["pNum2"] != int64(50) {
		t.Fatalf("battle point pNum2 = %v, want 50", dto["pNum2"])
	}
	if dto["money"] != int64(150) {
		t.Fatalf("silver price = %v, want discounted 150", dto["money"])
	}
	if dto["priceAll"] != int64(1000) {
		t.Fatalf("bulk/reference price = %v, want original 1000", dto["priceAll"])
	}
}


func TestMarketCatalogPricesRemainIntegral(t *testing.T) {
	slot := &models.ShopSlotTemplate{
		ID: 99, Sid: 65, Gold: 350, Money: 245, Point: 44,
		PType1: float64(character.CurrencyExPoint), PNum1: 202,
		PType2: float64(character.CurrencyArenaPoint), PNum2: 14,
	}
	dto := shopSlotClientDTO(slot, 1)
	for field, want := range map[string]int64{
		"gold": 350, "money": 245, "point": 44, "pNum1": 202, "pNum2": 14,
	} {
		if got, ok := dto[field].(int64); !ok || got != want {
			t.Errorf("%s = %v, want integral price %d", field, dto[field], want)
		}
	}
	if got := applySlotCurrencyDiscount(slot, 350, 4); got != 350 {
		t.Errorf("market purchase price = %d, want 350", got)
	}
}

func TestMarketCatalogScopeDoesNotDisableNPCDiscount(t *testing.T) {
	market := &models.ShopSlotTemplate{Sid: 88}
	npc := &models.ShopSlotTemplate{Sid: 7}
	if got := applySlotCurrencyDiscount(market, 1000, 4); got != 1000 {
		t.Errorf("market price = %d, want 1000", got)
	}
	if got := applySlotCurrencyDiscount(npc, 1000, 4); got != 600 {
		t.Errorf("NPC price = %d, want 600", got)
	}
}


func TestBulkPurchaseUsesIntegralMarketPointPrice(t *testing.T) {
	market := &models.ShopSlotTemplate{Sid: 70, Point: 350}
	npc := &models.ShopSlotTemplate{Sid: 7, Point: 350}
	if got := applySlotCurrencyDiscount(market, int64(market.Point), character.CurrencyExPoint); got != 350 {
		t.Errorf("market point price = %d, want 350", got)
	}
	if got := applySlotCurrencyDiscount(npc, int64(npc.Point), character.CurrencyExPoint); got != 210 {
		t.Errorf("NPC point price = %d, want 210", got)
	}
}
