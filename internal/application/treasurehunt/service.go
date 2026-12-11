// Package treasurehunt owns persistence for the Secret Treasure Hunt activity.
package treasurehunt

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	domainfeature "mcgame-server/internal/domain/statfeature"
)

type featureStateRepository interface {
	ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error)
	UpsertCharacterFeatureState(context.Context, *domainfeature.CharacterFeatureState) error
}

type Service struct {
	repo      featureStateRepository
	mu        sync.Mutex
	charLocks map[int64]*sync.Mutex
}

func NewService(repo featureStateRepository) *Service {
	return &Service{repo: repo, charLocks: make(map[int64]*sync.Mutex)}
}

func (s *Service) lockForCharacter(charID int64) func() {
	s.mu.Lock()
	lock := s.charLocks[charID]
	if lock == nil {
		lock = &sync.Mutex{}
		s.charLocks[charID] = lock
	}
	s.mu.Unlock()
	lock.Lock()
	return lock.Unlock
}

func (s *Service) Load(ctx context.Context, charID int64) (*State, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("treasure hunt: persistence repository unavailable")
	}
	if charID <= 0 {
		return nil, fmt.Errorf("treasure hunt: invalid character id")
	}
	unlock := s.lockForCharacter(charID)
	defer unlock()
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("treasure hunt: load state: %w", err)
	}
	for _, item := range states {
		if item != nil && item.FeatureKey == domainfeature.FeatureSecretTreasureHunt {
			state, err := FromMap(item.State)
			if err != nil {
				return nil, err
			}
			return state, nil
		}
	}
	return NewState(), nil
}

func (s *Service) Save(ctx context.Context, charID int64, state *State) error {
	if s == nil || s.repo == nil {
		return fmt.Errorf("treasure hunt: persistence repository unavailable")
	}
	if charID <= 0 {
		return fmt.Errorf("treasure hunt: invalid character id")
	}
	if err := state.Validate(); err != nil {
		return err
	}
	unlock := s.lockForCharacter(charID)
	defer unlock()
	if err := s.repo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureSecretTreasureHunt,
		State:       state.ToMap(),
	}); err != nil {
		return fmt.Errorf("treasure hunt: save state: %w", err)
	}
	return nil
}

// SetAutoBuyPreference persists the player's per-die auto-purchase checkbox.
// It performs load/modify/upsert under one per-character service lock so two
// simultaneous checkbox changes cannot overwrite one another in this process.
func (s *Service) SetAutoBuyPreference(ctx context.Context, charID int64, dieType int, enabled bool) (*State, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("treasure hunt: persistence repository unavailable")
	}
	if charID <= 0 {
		return nil, fmt.Errorf("treasure hunt: invalid character id")
	}
	if dieType != 1 && dieType != 2 {
		return nil, fmt.Errorf("treasure hunt: invalid die type %d", dieType)
	}

	unlock := s.lockForCharacter(charID)
	defer unlock()

	if repo, ok := s.repo.(atomicStateRepository); ok {
		return repo.MutateTreasureHuntState(ctx, charID, func(state *State) error {
			key := "pt"
			if dieType == 2 {
				key = "xy"
			}
			state.Check[key] = enabled
			return nil
		})
	}

	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("treasure hunt: load state for preference update: %w", err)
	}

	state := NewState()
	for _, stored := range states {
		if stored != nil && stored.FeatureKey == domainfeature.FeatureSecretTreasureHunt {
			state, err = FromMap(stored.State)
			if err != nil {
				return nil, err
			}
			break
		}
	}
	if state.Check == nil {
		state.Check = map[string]bool{"pt": false, "xy": false}
	}
	key := "pt"
	if dieType == 2 {
		key = "xy"
	}
	state.Check[key] = enabled

	if err := state.Validate(); err != nil {
		return nil, err
	}
	if err := s.repo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureSecretTreasureHunt,
		State:       state.ToMap(),
	}); err != nil {
		return nil, fmt.Errorf("treasure hunt: save auto-buy preference: %w", err)
	}
	return state, nil
}

// LoadDaily holds the same character lock throughout read, reset and write.
func (s *Service) LoadDaily(ctx context.Context, charID int64, now time.Time) (*State, error) {
	if s == nil || s.repo == nil || charID <= 0 {
		return nil, fmt.Errorf("treasure hunt: invalid persistence request")
	}
	unlock := s.lockForCharacter(charID)
	defer unlock()
	if repo, ok := s.repo.(atomicStateRepository); ok {
		return repo.MutateTreasureHuntState(ctx, charID, func(state *State) error {
			return prepareDailyEdition(state, now)
		})
	}
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, err
	}
	state := NewState()
	for _, item := range states {
		if item != nil && item.FeatureKey == domainfeature.FeatureSecretTreasureHunt {
			state, err = FromMap(item.State)
			if err != nil {
				return nil, err
			}
			break
		}
	}
	previousEdition := state.BoardPeriodKey
	previous := state.DailyResetDate
	previousPenalty := state.PenaltyID
	if err := prepareDailyEdition(state, now); err != nil {
		return nil, err
	}
	if previous != state.DailyResetDate ||
		previousPenalty != state.PenaltyID ||
		previousEdition != state.BoardPeriodKey {
		if err := s.repo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
			CharacterID: charID, FeatureKey: domainfeature.FeatureSecretTreasureHunt, State: state.ToMap(),
		}); err != nil {
			return nil, err
		}
	}
	return state, nil
}

type atomicStateRepository interface {
	MutateTreasureHuntState(context.Context, int64, func(*State) error) (*State, error)
}

type dicePurchaseRepository interface {
	PurchaseTreasureHuntDice(context.Context, int64, int, int, func(context.Context, int64, int64) error) (*State, int64, error)
}

// PurchaseDice executes wallet debit, dice state update and Diamond EXP grant
// through one PostgreSQL transaction supplied by the persistence repository.
func (s *Service) PurchaseDice(ctx context.Context, charID int64, dieType, quantity int, grantDiamondExp func(context.Context, int64, int64) error) (*State, int64, error) {
	if s == nil || s.repo == nil || charID <= 0 || grantDiamondExp == nil {
		return nil, 0, fmt.Errorf("treasure hunt: purchase service unavailable")
	}
	repo, ok := s.repo.(dicePurchaseRepository)
	if !ok {
		return nil, 0, fmt.Errorf("treasure hunt: atomic purchase repository unavailable")
	}
	return repo.PurchaseTreasureHuntDice(ctx, charID, dieType, quantity, grantDiamondExp)
}

func prepareDailyEdition(state *State, now time.Time) error {
	if err := state.ApplyDailyReset(now); err != nil {
		return err
	}

	enabled := strings.EqualFold(
		strings.TrimSpace(os.Getenv(
			"SIRIUS_SECRET_TREASURE_HUNT_ENABLED",
		)), "true",
	)

	if !enabled {
		return nil
	}

	anchor := strings.TrimSpace(os.Getenv(
		"SIRIUS_SECRET_TREASURE_HUNT_ANCHOR",
	))

	if period, open := ActivePeriod(now, anchor); open {
		state.PrepareEdition(period)
	}

	return state.Validate()
}
