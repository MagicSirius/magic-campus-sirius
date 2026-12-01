package gamedata

import (
	"encoding/json"
	"testing"

	"go.uber.org/zap"
)

func TestGetAllShopSlotsReturnsCompleteStableCatalog(t *testing.T) {
	cache := NewCache(zap.NewNop())
	records := []json.RawMessage{
		json.RawMessage(`{"id":3,"sid":2,"st":0,"position":2,"item_id":300,"type":29}`),
		json.RawMessage(`{"id":2,"sid":1,"st":1,"position":2,"item_id":200,"type":29}`),
		json.RawMessage(`{"id":1,"sid":1,"st":0,"position":1,"item_id":100,"type":29}`),
	}
	if err := cache.LoadTable("TBL_SHOP_SLOT", records); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}

	got := cache.GetAllShopSlots()
	if len(got) != 3 {
		t.Fatalf("GetAllShopSlots returned %d slots, want 3", len(got))
	}
	wantIDs := []int64{1, 2, 3}
	for i, want := range wantIDs {
		if got[i].ID != want {
			t.Fatalf("slot[%d].ID = %d, want %d", i, got[i].ID, want)
		}
	}
}
