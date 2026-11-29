// Open-sourced by BaoLT

package activity

import (
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestGetNineBossRankByClientDoesNotFabricateEntries(t *testing.T) {
	handler := NewHandler(nil, zap.NewNop())
	result, err := handler.GetNineBossRankByClient(
		&rtmp.RPCContext{ConnID: 1, CharacterID: "42"},
		[]interface{}{int(100), int(90), int(80)},
	)
	if err != nil {
		t.Fatalf("GetNineBossRankByClient() error = %v", err)
	}

	response, ok := result.([]interface{})
	if !ok {
		t.Fatalf("response type = %T, want []interface{}", result)
	}
	if len(response) != 3 || response[0] != nil {
		t.Fatalf("response envelope = %#v, want [nil, local, cross]", response)
	}
	for i := 1; i < len(response); i++ {
		panel, ok := response[i].(map[string]interface{})
		if !ok {
			t.Fatalf("response[%d] type = %T, want map", i, response[i])
		}
		rankObj, ok := panel["rankObj"].(map[string]interface{})
		if !ok {
			t.Fatalf("response[%d].rankObj type = %T, want map", i, panel["rankObj"])
		}
		if len(rankObj) != 0 {
			t.Fatalf("response[%d] contains fabricated ranking entries: %#v", i, rankObj)
		}
	}
}

func TestGetGuildWarRankDoesNotFabricateGuilds(t *testing.T) {
	handler := NewHandler(nil, zap.NewNop())
	result, err := handler.GetGuildWarRank(
		&rtmp.RPCContext{ConnID: 2, CharacterID: "42"},
		nil,
	)
	if err != nil {
		t.Fatalf("GetGuildWarRank() error = %v", err)
	}

	response, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("response type = %T, want map[string]interface{}", result)
	}
	if len(response) != 0 {
		t.Fatalf("response contains fabricated guilds: %#v", response)
	}
}
