package activity

import (
	"context"
	"testing"

	"mcgame-server/internal/application/treasurehunt"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	"go.uber.org/zap"
)

type treasureHuntTestRepo struct {
	states map[int64]*domainfeature.CharacterFeatureState
}

func (r *treasureHuntTestRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	if state := r.states[charID]; state != nil {
		return []*domainfeature.CharacterFeatureState{state}, nil
	}
	return nil, nil
}

func (r *treasureHuntTestRepo) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = make(map[int64]*domainfeature.CharacterFeatureState)
	}
	r.states[state.CharacterID] = state
	return nil
}

func TestGetSecretTreasureHuntDataLoadsCharacterState(t *testing.T) {
	repo := &treasureHuntTestRepo{states: map[int64]*domainfeature.CharacterFeatureState{}}
	svc := treasurehunt.NewService(repo)
	handler := &Handler{treasureHuntSvc: svc, logger: zap.NewNop()}

	_, err := handler.GetSecretTreasureHuntData(&rtmp.RPCContext{CharacterID: "123"}, nil)
	if err != nil {
		t.Fatalf("GetSecretTreasureHuntData returned error: %v", err)
	}
}

func TestGetSecretTreasureHuntDataRejectsMissingCharacter(t *testing.T) {
	repo := &treasureHuntTestRepo{states: map[int64]*domainfeature.CharacterFeatureState{}}
	handler := &Handler{treasureHuntSvc: treasurehunt.NewService(repo), logger: zap.NewNop()}

	if _, err := handler.GetSecretTreasureHuntData(&rtmp.RPCContext{}, nil); err == nil {
		t.Fatal("expected unauthenticated request to be rejected")
	}
}
