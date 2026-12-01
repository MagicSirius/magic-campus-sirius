package shop

import (
	"strings"
	"testing"
)

func TestFlashShopSlotUpdateUsesClientWireFormat(t *testing.T) {
	slot := map[string]interface{}{
		"id": 42, "amount": 25, "gold": int64(600), "gt": 0,
		"itemId": 9001, "money": int64(250), "pNum1": int64(60),
		"pNum2": int64(50), "pType1": 223, "pType2": 7,
		"point": int64(300), "position": 4, "priceAll": int64(1000),
		"quality": 0, "r": 1.0, "sale": 0, "sid": 7, "st": 3,
		"type": 29, "currentAmount": -1, "shopType": 2,
	}
	got := flashShopSlotUpdate(slot)
	for _, want := range []string{
		"42;", "obj.id='42'", "obj.itemId='9001'", "obj.type='29'",
		"obj.currentAmount='-1'", "obj.shopType='2'",
		"obj.gold='600'", "obj.pNum1='60'", "obj.point='300'",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("serialized slot missing %q: %s", want, got)
		}
	}
	if strings.HasPrefix(got, "obj.") || strings.Contains(got, " ") {
		t.Fatalf("unexpected Flash slot serialization: %s", got)
	}
}

func TestFlashShopSlotUpdatesSkipsNilSlots(t *testing.T) {
	got := flashShopSlotUpdates([]map[string]interface{}{nil, {"id": 1, "itemId": 2}})
	if len(got) != 1 || !strings.HasPrefix(got[0], "1;") {
		t.Fatalf("unexpected updates: %#v", got)
	}
}

func TestIsFullShopCatalogRequest(t *testing.T) {
	tests := []struct {
		name string
		args []interface{}
		want bool
	}{
		{name: "no arguments", args: nil, want: true},
		{name: "explicit Flash null argument", args: []interface{}{nil}, want: true},
		{name: "specific shop id", args: []interface{}{float64(67)}, want: false},
		{name: "unexpected extra argument", args: []interface{}{nil, float64(67)}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isFullShopCatalogRequest(tt.args); got != tt.want {
				t.Fatalf("isFullShopCatalogRequest(%#v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}
