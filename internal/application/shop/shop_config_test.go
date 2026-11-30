package shop

import (
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

func TestShopSlotClientDTOShowsDiscountedPrices(t *testing.T) {
	slot := &models.ShopSlotTemplate{
		ID: 42, Gold: 1000, Money: 250, Point: 500,
		PType1: float64(character.CurrencyExPoint), PNum1: 100,
		PType2: float64(character.CurrencyArenaPoint), PNum2: 50,
		Sid: 7, ItemID: 9001, Type: 29,
	}
	dto := shopSlotClientDTO(slot)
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
	if dto["money"] != int64(250) {
		t.Fatalf("silver price changed: %v", dto["money"])
	}
	if dto["priceAll"] != int64(1000) {
		t.Fatalf("original reference price = %v, want 1000", dto["priceAll"])
	}
}
