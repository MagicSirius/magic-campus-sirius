// Open-sourced by BaoLT

package explorermedal

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type medalStateRepo struct {
	state *domainfeature.CharacterFeatureState
}

func (r *medalStateRepo) ListCharacterFeatureStates(_ context.Context, _ int64) ([]*domainfeature.CharacterFeatureState, error) {
	if r.state == nil {
		return nil, nil
	}
	return []*domainfeature.CharacterFeatureState{r.state}, nil
}

func (r *medalStateRepo) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	r.state = state
	return nil
}

func medalServiceForTest(t *testing.T, repo *medalStateRepo) *Service {
	t.Helper()
	manager := gamedata.NewManager(nil, zap.NewNop())
	if err := manager.GetCache().LoadTable(models.TableExplorerMedal, []json.RawMessage{
		json.RawMessage(`{"id":1,"cost":975,"cost_gold":975,"prop_type1":1,"prop_num1":1200}`),
		json.RawMessage(`{"id":2,"cost":1500,"cost_gold":1500,"prop_type1":1,"prop_num1":1440}`),
	}); err != nil {
		t.Fatalf("load medal fixtures: %v", err)
	}
	return NewService(repo, manager)
}

func TestLevelUpByGoldBypassesEMPThresholdAndPreservesScore(t *testing.T) {
	repo := &medalStateRepo{state: &domainfeature.CharacterFeatureState{
		CharacterID: 7,
		FeatureKey:  domainfeature.FeatureExplorerMedal,
		State:       map[string]interface{}{"info": "1|0"},
	}}
	service := medalServiceForTest(t, repo)

	result, err := service.LevelUpByGold(context.Background(), 7)
	if err != nil {
		t.Fatalf("LevelUpByGold() error = %v", err)
	}
	if result.Level != 2 {
		t.Fatalf("level = %d, want 2", result.Level)
	}
	if result.Score != 0 {
		t.Fatalf("score = %d, want 0 (gold path must not consume or invent EMP)", result.Score)
	}
	if result.PropMap["1"] != float64(2640) {
		t.Fatalf("cumulative HP bonus = %v, want 2640", result.PropMap["1"])
	}
	level, score := parseInfoField(repo.state.State)
	if level != 2 || score != 0 {
		t.Fatalf("persisted state = %d|%d, want 2|0", level, score)
	}
}

func TestLevelUpStillRequiresEMPThreshold(t *testing.T) {
	repo := &medalStateRepo{state: &domainfeature.CharacterFeatureState{
		CharacterID: 7,
		FeatureKey:  domainfeature.FeatureExplorerMedal,
		State:       map[string]interface{}{"info": "1|0"},
	}}
	service := medalServiceForTest(t, repo)

	if _, err := service.LevelUp(context.Background(), 7); !errors.Is(err, ErrInsufficientScore) {
		t.Fatalf("LevelUp() error = %v, want ErrInsufficientScore", err)
	}
	level, score := parseInfoField(repo.state.State)
	if level != 1 || score != 0 {
		t.Fatalf("state changed after rejected score upgrade: %d|%d", level, score)
	}
}
