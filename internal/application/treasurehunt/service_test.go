package treasurehunt

import (
	"context"
	"testing"

	domainfeature "mcgame-server/internal/domain/statfeature"
)

type memoryFeatureRepo struct { states map[int64]map[string]*domainfeature.CharacterFeatureState }

func (r *memoryFeatureRepo) ListCharacterFeatureStates(_ context.Context, id int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := []*domainfeature.CharacterFeatureState{}
	for _, state := range r.states[id] { out = append(out, state) }
	return out, nil
}
func (r *memoryFeatureRepo) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	if r.states[state.CharacterID] == nil { r.states[state.CharacterID] = map[string]*domainfeature.CharacterFeatureState{} }
	r.states[state.CharacterID][state.FeatureKey] = state
	return nil
}

func TestServicePersistsStatePerCharacter(t *testing.T) {
	repo := &memoryFeatureRepo{states: map[int64]map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(repo)
	ctx := context.Background()
	state := &State{AtGridNum: 22, PTSZNum: 5, XYSZNum: 1, AllSZBuyNum: 2,
		Check: map[string]bool{"pt": true}, NullGridMapData: map[int]int{22: 8}}
	if err := svc.Save(ctx, 1001, state); err != nil { t.Fatal(err) }
	got, err := svc.Load(ctx, 1001)
	if err != nil { t.Fatal(err) }
	if got.AtGridNum != 22 || got.PTSZNum != 5 || got.NullGridMapData[22] != 8 { t.Fatalf("unexpected restored state: %#v", got) }
	other, err := svc.Load(ctx, 1002)
	if err != nil { t.Fatal(err) }
	if other.AtGridNum != 1 || other.PTSZNum != 0 || !other.CanPlay || other.Check["pt"] || other.Check["xy"] { t.Fatalf("state leaked between characters: %#v", other) }
}

func TestServiceRejectsInvalidStateWithoutWriting(t *testing.T) {
	repo := &memoryFeatureRepo{states: map[int64]map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(repo)
	err := svc.Save(context.Background(), 1001, &State{AtGridNum: 104})
	if err == nil { t.Fatal("expected validation error") }
	if len(repo.states) != 0 { t.Fatal("invalid state must not be persisted") }
}
