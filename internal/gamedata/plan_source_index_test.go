package gamedata

import (
	"encoding/json"
	"testing"

	"go.uber.org/zap"
	"mcgame-server/internal/gamedata/models"
)

func TestCacheIndexesPlansByOriginalSource(t *testing.T) {
	cache := NewCache(zap.NewNop())
	err := cache.LoadTable(models.TablePlan, []json.RawMessage{
		json.RawMessage(`{"id":1,"st":"3-161","t":3,"ti":29,"ii":1303,"n":1,"r":1}`),
		json.RawMessage(`{"id":2,"st":"3-161","t":3,"ti":29,"ii":1302,"n":2,"r":0.3}`),
		json.RawMessage(`{"id":3,"st":"3-162","t":3,"ti":29,"ii":1303,"n":1,"r":1}`),
	})
	if err != nil {
		t.Fatalf("LoadTable(TBL_PLAN): %v", err)
	}

	got := cache.PlansBySource("3-161")
	if len(got) != 2 {
		t.Fatalf("PlansBySource(3-161) returned %d rows, want 2", len(got))
	}
	if got[0].ID != 1 || got[1].ID != 2 {
		t.Fatalf("source plan order/content not preserved: %#v", got)
	}
	if got := cache.PlansBySource("3-999"); len(got) != 0 {
		t.Fatalf("unknown source returned %d rows, want 0", len(got))
	}
}
