package combat

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	domaincombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

func TestGamedataSkillAdapterLoadsBuffPercentProperties(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...map[string]interface{}) {
		t.Helper()
		payloads := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			raw, err := json.Marshal(row)
			if err != nil {
				t.Fatalf("marshal %s: %v", table, err)
			}
			payloads = append(payloads, raw)
		}
		if err := manager.GetCache().LoadTable(table, payloads); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	load(models.TableSkill, map[string]interface{}{
		"id": 55501, "name": "Skill with percent buff", "type": 1,
		"target_type": 1, "buff_id": 9001, "buff_rate": 100, "buff_round": 3,
		"level": 1, "req_class": "|1|",
	})
	load(models.TableBuff, map[string]interface{}{
		"id": 9001, "state": 0, "target_type": 2, "percent_flag": 1,
		"prop1": 4, "prop_num1": -20,
		"prop2": 6, "prop_num2": 15,
		"prop3": 11, "prop_num3": 10,
	})

	info := NewGamedataSkillAdapter(manager).GetSkillInfo(55501)
	if info == nil {
		t.Fatal("GetSkillInfo() = nil")
	}
	if info.BuffID != 9001 || info.BuffRate != 1 || info.BuffDuration != 3 {
		t.Fatalf("buff metadata = id:%d rate:%v duration:%d", info.BuffID, info.BuffRate, info.BuffDuration)
	}
	if info.BuffTargetType != 2 {
		t.Fatalf("buff target type = %d, want 2 (self)", info.BuffTargetType)
	}
	if len(info.BuffProperties) != 3 {
		t.Fatalf("buff properties = %d, want 3", len(info.BuffProperties))
	}
	if info.BuffProperties[0] != (domaincombat.BuffStatModifier{PropID: 4, Value: -20, Percent: true}) {
		t.Fatalf("attack modifier = %+v", info.BuffProperties[0])
	}
	if info.BuffProperties[1] != (domaincombat.BuffStatModifier{PropID: 6, Value: 15, Percent: true}) {
		t.Fatalf("defense modifier = %+v", info.BuffProperties[1])
	}
}
