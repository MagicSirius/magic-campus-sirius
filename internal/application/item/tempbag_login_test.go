// Open-sourced by BaoLT

package item

import (
	"testing"
	"encoding/json"

	"mcgame-server/internal/gamedata"
	"go.uber.org/zap"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

func TestBuildTBagPayload_SeparatesNormalAndMxAndIgnoresOtherBags(t *testing.T) {
	char := &domainchar.Character{TempBagSlots: 2, MxTempBagSlots: 1}
	items := []*domainitem.Item{
		{ID: 1, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeTempBag, SlotIndex: 1, TemplateID: 7, StackCount: 3},
		{ID: 2, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeTempBag, SlotIndex: 101, TemplateID: 5676, StackCount: 145},
		{ID: 3, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 5, TemplateID: 99, StackCount: 1},
	}

	out := (&Service{}).BuildTBagPayload(char, items)

	if out["curNum"] != 1 {
		t.Fatalf("curNum = %v, want 1 (one normal temp item, slot < 100)", out["curNum"])
	}
	if out["tempbagNum"] != 2 {
		t.Fatalf("tempbagNum = %v, want 2 (TempBagSlots)", out["tempbagNum"])
	}

	tempList, ok := out["tempList"].(map[string]interface{})
	if !ok {
		t.Fatalf("tempList = %v, want map", out["tempList"])
	}
	if len(tempList) != 1 {
		t.Fatalf("tempList entries = %d, want 1 (only normal temp items)", len(tempList))
	}
	if _, has := tempList["1"]; !has {
		t.Fatalf("tempList missing normal slot 1")
	}
	if _, has := tempList["101"]; has {
		t.Fatalf("normal tempList contains MX slot 101")
	}
	if _, has := tempList["5"]; has {
		t.Fatalf("tempList contains slot 5, but SlotTypeBag items must be excluded")
	}

	mx, ok := out["mx"].(map[string]interface{})
	if !ok {
		t.Fatalf("mx = %v, want map", out["mx"])
	}
	if mx["curNum"] != 1 {
		t.Fatalf("mx.curNum = %v, want 1 (one temp item with slot >= 100)", mx["curNum"])
	}
	mxList, ok := mx["tempList"].(map[string]interface{})
	if !ok {
		t.Fatalf("mx.tempList = %T, want map", mx["tempList"])
	}
	if len(mxList) != 1 {
		t.Fatalf("mx.tempList entries = %d, want 1", len(mxList))
	}
	if _, has := mxList["1"]; !has {
		t.Fatalf("mx.tempList missing first MX slot (database index 101 maps to client index 1)")
	}
}

func TestBuildTBagPayload_UsesEquippedUtilityBagCapacity(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	if err := manager.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":2834,"type":517,"propl_num":20}`),
	}); err != nil {
		t.Fatalf("LoadTable() error = %v", err)
	}
	service := &Service{gameDataRec: manager}
	char := &domainchar.Character{TempBagSlots: 1}
	items := []*domainitem.Item{
		{ID: 10, TemplateID: 2834, SlotType: domainitem.SlotTypeTempBag, SlotIndex: 80, StackCount: 1},
		{ID: 11, TemplateID: 900, SlotType: domainitem.SlotTypeTempBag, SlotIndex: 1, StackCount: 4},
	}

	payload := service.BuildTBagPayload(char, items)
	if got := payload["tempSlotNum"]; got != 20 {
		t.Fatalf("tempSlotNum = %v, want 20 from the equipped 20-slot utility bag", got)
	}
	if got := payload["curNum"]; got != 1 {
		t.Fatalf("curNum = %v, want 1 (container itself is not content)", got)
	}
	bags, ok := payload["tempBag"].(map[string]interface{})
	if !ok {
		t.Fatalf("tempBag = %T, want map", payload["tempBag"])
	}
	bag, ok := bags["1"].(map[string]interface{})
	if !ok || bag["tid"] != 2834 {
		t.Fatalf("tempBag[1] = %#v, want container template 2834", bags["1"])
	}
}
