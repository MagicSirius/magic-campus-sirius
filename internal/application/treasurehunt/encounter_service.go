package treasurehunt

import (
	"context"
	"fmt"
)

func (s *Service) ResolveEncounterAtomic(
	ctx context.Context,
	charID int64,
	rollID string,
	battleID string,
	encounterType int,
	victory bool,
) (*State, error) {
	if charID <= 0 || rollID == "" || battleID == "" {
		return nil, fmt.Errorf("treasure hunt: invalid encounter identity")
	}

	if _, err := EncounterDifficulty(encounterType); err != nil {
		return nil, err
	}

	repo, ok := s.repo.(completionRepository)
	if !ok {
		return nil, fmt.Errorf("treasure hunt: encounter persistence unavailable")
	}

	return repo.MutateTreasureHuntCompletion(
		ctx, charID,
		func(_ context.Context, state *State) error {
			if state.PendingRoll == nil ||
				state.PendingRoll.ID != rollID ||
				state.PendingRoll.BattleID != battleID {
				return fmt.Errorf("treasure hunt: stale encounter")
			}

			event, err := state.CellEventID(
				state.PendingRoll.Destination,
			)
			if err != nil {
				return err
			}

			if event != encounterType {
				return fmt.Errorf("treasure hunt: encounter mismatch")
			}

			return state.ResolveEncounterResult(rollID, victory)
		},
	)
}

func (s *Service) BindEncounterBattleAtomic(
	ctx context.Context,
	charID int64,
	rollID string,
	battleID string,
	encounterType int,
) (*State, error) {
	if charID <= 0 || rollID == "" || battleID == "" {
		return nil, fmt.Errorf("treasure hunt: invalid battle identity")
	}

	if _, err := EncounterDifficulty(encounterType); err != nil {
		return nil, err
	}

	repo, ok := s.repo.(completionRepository)
	if !ok {
		return nil, fmt.Errorf("treasure hunt: persistence unavailable")
	}

	return repo.MutateTreasureHuntCompletion(
		ctx, charID,
		func(_ context.Context, state *State) error {
			r := state.PendingRoll

			if r == nil || r.ID != rollID ||
				r.Reward != nil ||
				!state.CanPlay ||
				state.PenaltyType != 0 {
				return fmt.Errorf("treasure hunt: invalid pending encounter")
			}

			event, err := state.CellEventID(r.Destination)
			if err != nil {
				return err
			}

			if event != encounterType {
				return fmt.Errorf("treasure hunt: encounter mismatch")
			}

			if r.BattleID != "" && r.BattleID != battleID {
				return fmt.Errorf("treasure hunt: battle already assigned")
			}

			r.BattleID = battleID

			return state.Validate()
		},
	)
}
