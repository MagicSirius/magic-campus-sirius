package gamedata

import (
	"encoding/json"
	"testing"

	"go.uber.org/zap"

	"mcgame-server/internal/gamedata/models"
)

func TestCacheLoadsPlayerAndPetSublimation(t *testing.T) {
	cache := NewCache(zap.NewNop())

	if err := cache.LoadTable(models.TableSublimation, []json.RawMessage{
		json.RawMessage(`{"id":1,"element_num":0.0004,"prop_num1":9,"rate":100}`),
	}); err != nil {
		t.Fatalf("LoadTable(TBL_SUBLIMATION): %v", err)
	}
	if err := cache.LoadTable(models.TableSublimationPet, []json.RawMessage{
		json.RawMessage(`{"id":1,"element_num":0.0005,"prop_num1":14,"rate":100}`),
	}); err != nil {
		t.Fatalf("LoadTable(TBL_SUBLIMATION_PET): %v", err)
	}

	player := cache.GetSublimation(1)
	if player == nil || player.ElementNum != 0.0004 || player.PropNum1 != 9 {
		t.Fatalf("player sublimation not preserved: %#v", player)
	}
	pet := cache.GetSublimationPet(1)
	if pet == nil || pet.ElementNum != 0.0005 || pet.PropNum1 != 14 {
		t.Fatalf("pet sublimation not preserved: %#v", pet)
	}
}
