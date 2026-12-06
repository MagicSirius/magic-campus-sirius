// Package treasurehunt owns persistence for the Secret Treasure Hunt activity.
package treasurehunt

import (
	"context"
	"fmt"
	"sync"

	domainfeature "mcgame-server/internal/domain/statfeature"
)

type featureStateRepository interface {
	ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error)
	UpsertCharacterFeatureState(context.Context, *domainfeature.CharacterFeatureState) error
}

type Service struct {
	repo featureStateRepository
	mu sync.Mutex
	charLocks map[int64]*sync.Mutex
}

func NewService(repo featureStateRepository) *Service {
	return &Service{repo: repo, charLocks: make(map[int64]*sync.Mutex)}
}

func (s *Service) lockForCharacter(charID int64) func() {
	s.mu.Lock()
	lock := s.charLocks[charID]
	if lock == nil { lock = &sync.Mutex{}; s.charLocks[charID] = lock }
	s.mu.Unlock()
	lock.Lock()
	return lock.Unlock
}

func (s *Service) Load(ctx context.Context, charID int64) (*State, error) {
	if s == nil || s.repo == nil { return nil, fmt.Errorf("treasure hunt: persistence repository unavailable") }
	if charID <= 0 { return nil, fmt.Errorf("treasure hunt: invalid character id") }
	unlock := s.lockForCharacter(charID); defer unlock()
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil { return nil, fmt.Errorf("treasure hunt: load state: %w", err) }
	for _, item := range states {
		if item != nil && item.FeatureKey == domainfeature.FeatureSecretTreasureHunt {
			state, err := FromMap(item.State)
			if err != nil { return nil, err }
			return state, nil
		}
	}
	return NewState(), nil
}

func (s *Service) Save(ctx context.Context, charID int64, state *State) error {
	if s == nil || s.repo == nil { return fmt.Errorf("treasure hunt: persistence repository unavailable") }
	if charID <= 0 { return fmt.Errorf("treasure hunt: invalid character id") }
	if err := state.Validate(); err != nil { return err }
	unlock := s.lockForCharacter(charID); defer unlock()
	if err := s.repo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey: domainfeature.FeatureSecretTreasureHunt,
		State: state.ToMap(),
	}); err != nil { return fmt.Errorf("treasure hunt: save state: %w", err) }
	return nil
}
