package treasurehunt

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

// ReserveRollAtomic commits the daily allowance, die debit and pending roll
// together. It is intentionally not exposed to the client until resolution exists.
func (s *Service) ReserveRollAtomic(ctx context.Context, charID int64, kind string, selected int, now time.Time) (*State, error) {
	if s == nil || s.repo == nil || charID <= 0 {
		return nil, fmt.Errorf("treasure hunt: invalid roll request")
	}
	repo, ok := s.repo.(atomicStateRepository)
	if !ok {
		return nil, fmt.Errorf("treasure hunt: atomic roll repository unavailable")
	}
	return repo.MutateTreasureHuntState(ctx, charID, func(state *State) error {
		if err := prepareDailyEdition(state, now); err != nil {
			return err
		}
		roll, err := state.ReserveRoll(kind, selected)
		if err != nil {
			return err
		}

		anchor := strings.TrimSpace(
			os.Getenv("SIRIUS_SECRET_TREASURE_HUNT_ANCHOR"),
		)

		enabled := strings.EqualFold(
			strings.TrimSpace(os.Getenv(
				"SIRIUS_SECRET_TREASURE_HUNT_ENABLED",
			)), "true",
		)

		if enabled {
			period, open := ActivePeriod(now, anchor)
			if !open {
				return fmt.Errorf("treasure hunt: event period closed")
			}

			if state.BoardPeriodKey != period.Key {
				return fmt.Errorf("treasure hunt: previous edition unresolved")
			}

			state.PendingRoll.PeriodKey = period.Key
			state.PendingRoll.ReservedAt = now.UTC().Format(time.RFC3339Nano)

			if state.PendingRoll.ID != roll.ID {
				return fmt.Errorf("treasure hunt: inconsistent reserved roll")
			}
		}

		return nil
	})
}
