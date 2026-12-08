package statfeature

import (
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainwsp "mcgame-server/internal/domain/warsprite"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestApplyWarSpriteBonus_UsesFlashPackedPairsAndScaling(t *testing.T) {
	service := NewService(&testRepository{}, zap.NewNop())
	manager := gamedata.NewManager(nil, zap.NewNop())
	rows := []map[string]interface{}{
		{
			"id": 1101, "kind": 1,
			"p_t1": 1, "p_n1": 150,
			"p_t2": 4, "p_n2": 38,
			"p_t3": 5, "p_n3": 999,
			"p_t4": 11, "p_n4": 15,
			"p_t5": 13, "p_n5": 25000,
			"p_t6": 59, "p_n6": 200,
			"p_t7": 0, "p_n7": 0,
			"p_t8": 0, "p_n8": 0,
		},
		{
			"id": 2101, "kind": 2,
			"p_n1": 40000, "p_n2": 40000,
			"p_n3": 7777, "p_n4": 10000,
			"p_n5": 0, "p_n6": 0,
		},
	}
	payloads := make([]json.RawMessage, 0, len(rows))
	for _, row := range rows {
		raw, err := json.Marshal(row)
		if err != nil { t.Fatal(err) }
		payloads = append(payloads, raw)
	}
	if err := manager.GetCache().LoadTable(models.TableWarSprite, payloads); err != nil {
		t.Fatalf("load WarSprite data: %v", err)
	}
	service.SetGameDataManager(manager)

	state := domainwsp.Default().Encode()
	state["wObj"] = map[string]interface{}{"1": 1101}
	state["bObj"] = map[string]interface{}{"1": 2101}
	bonuses := domainchar.NewEquipmentStatBonuses()
	service.applyWarSpriteBonus(&bonuses, state)

	if got, want := bonuses.Flat[domainchar.PropMaxHP], 750; got != want {
		t.Errorf("HP bonus = %d, want %d", got, want)
	}
	if got, want := bonuses.Flat[domainchar.PropAttack], 190; got != want {
		t.Errorf("attack bonus = %d, want %d", got, want)
	}
	if got, want := bonuses.Flat[domainchar.PropSpeed], 75; got != want {
		t.Errorf("speed bonus = %d, want %d", got, want)
	}
	if got, want := bonuses.Float[domainchar.PropCritical], 2.5; got != want {
		t.Errorf("critical bonus = %v, want %v", got, want)
	}
	if _, exists := bonuses.Flat[domainchar.PropMagicAttack]; exists {
		t.Errorf("packed marker pT=5 leaked into magic attack: %#v", bonuses.Flat)
	}
	if got, want := bonuses.Float[domainchar.PropFinalPhysReduce], 2; got != want {
		t.Errorf("final physical damage reduction = %v, want %v", got, want)
	}
}
