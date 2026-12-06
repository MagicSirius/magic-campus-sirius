package treasurehunt

import (
	"context"
	"testing"
	"time"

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
	if other.AtGridNum != 1 || other.PTSZNum != 0 { t.Fatalf("state leaked between characters: %#v", other) }
}

func TestServiceRejectsInvalidStateWithoutWriting(t *testing.T) {
	repo := &memoryFeatureRepo{states: map[int64]map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(repo)
	err := svc.Save(context.Background(), 1001, &State{AtGridNum: 104})
	if err == nil { t.Fatal("expected validation error") }
	if len(repo.states) != 0 { t.Fatal("invalid state must not be persisted") }
}


func TestSetAutoBuyPreferencePreservesOtherState(t *testing.T) {
    repo := &memoryFeatureRepo{states: map[int64]map[string]*domainfeature.CharacterFeatureState{}}
    svc := NewService(repo)
    ctx := context.Background()
    initial := &State{
        AtGridNum: 29, PTSZNum: 3, XYSZNum: 2, AllSZBuyNum: 4,
        Check: map[string]bool{"pt": false, "xy": false},
        NullGridMapData: map[int]int{12: 8}, HaveGo: []int{2, 12},
    }
    if err := svc.Save(ctx, 7001, initial); err != nil { t.Fatal(err) }

    updated, err := svc.SetAutoBuyPreference(ctx, 7001, 2, true)
    if err != nil { t.Fatal(err) }
    if !updated.Check["xy"] || updated.Check["pt"] {
        t.Fatalf("unexpected checkbox state: %#v", updated.Check)
    }
    if updated.AtGridNum != 29 || updated.PTSZNum != 3 || updated.XYSZNum != 2 ||
        updated.AllSZBuyNum != 4 || updated.NullGridMapData[12] != 8 ||
        len(updated.HaveGo) != 2 || updated.HaveGo[1] != 12 {
        t.Fatalf("preference update damaged gameplay state: %#v", updated)
    }

    restored, err := svc.Load(ctx, 7001)
    if err != nil { t.Fatal(err) }
    if !restored.Check["xy"] || restored.AtGridNum != 29 {
        t.Fatalf("preference was not persisted: %#v", restored)
    }
}

func TestSetAutoBuyPreferenceRejectsInvalidDieType(t *testing.T) {
    repo := &memoryFeatureRepo{states: map[int64]map[string]*domainfeature.CharacterFeatureState{}}
    svc := NewService(repo)
    if _, err := svc.SetAutoBuyPreference(context.Background(), 7001, 3, true); err == nil {
        t.Fatal("expected invalid die type error")
    }
    if len(repo.states) != 0 { t.Fatal("invalid preference must not be persisted") }
}

func TestLoadDailyPreservesPurchasedDice(t *testing.T) {
	repo := &memoryFeatureRepo{states: map[int64]map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(repo)
	ctx := context.Background()
	now := time.Date(2026,12,6,18,0,0,0,time.UTC)
	initial, err := svc.LoadDaily(ctx, 1, now)
	if err != nil { t.Fatal(err) }
	next, _, err := PlanPurchase(initial, now, 1, 3, 60)
	if err != nil { t.Fatal(err) }
	if err := svc.Save(ctx, 1, next); err != nil { t.Fatal(err) }
	if _, err := svc.SetAutoBuyPreference(ctx, 1, 2, true); err != nil { t.Fatal(err) }
	got, err := svc.LoadDaily(ctx, 1, now)
	if err != nil { t.Fatal(err) }
	if got.PTSZNum != 28 || got.AllSZBuyNum != 3 || !got.Check["xy"] {
		t.Fatalf("refresh lost purchased dice or preferences: %#v", got)
	}
	got, err = svc.LoadDaily(ctx, 1, now.Add(24*time.Hour))
	if err != nil { t.Fatal(err) }
	if got.PTSZNum != 25 || got.XYSZNum != 2 || got.AllSZBuyNum != 0 || !got.Check["xy"] {
		t.Fatalf("rollover failed: %#v", got)
	}
}
