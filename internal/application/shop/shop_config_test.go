package shop

import (
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

func TestShopSlotClientDTOShowsDiscountedPrices(t *testing.T) {
	slot := &models.ShopSlotTemplate{
		ID: 42, Gold: 1000, Money: 250, Point: 500, PriceAll: 1250, Amount: 25,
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
		t.Fatalf("unrelated currency pNum2 = %v, want 50", dto["pNum2"])
	}
	if dto["money"] != int64(150) {
		t.Fatalf("silver price = %v, want discounted 150", dto["money"])
	}
	if dto["priceAll"] != int64(1250) {
		t.Fatalf("bulk/reference price = %v, want original 1250", dto["priceAll"])
	}
}
