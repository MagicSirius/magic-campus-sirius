package treasurehunt

import (
	"context"
	"testing"
)

func TestEncounterBattleIdentity(t *testing.T) {
	for _, victory := range []bool{true, false} {
		ctx := context.Background()

		state := NewState()
		state.XYSZNum = 2
		state.NullGridMapData[2] = 7

		roll, err := state.ReserveRoll("xy", 1)
		if err != nil {
			t.Fatal(err)
		}

		repo := &chestTestRepo{state: state}
		svc := NewService(repo)

		battleID := "sth-battle-test-001"

		if _, err := svc.ResolveEncounterAtomic(
			ctx, 1, roll.ID, battleID, 7, victory,
		); err == nil {
			t.Fatal("unbound battle accepted")
		}

		if _, err := svc.BindEncounterBattleAtomic(
			ctx, 1, roll.ID, battleID, 8,
		); err == nil {
			t.Fatal("wrong encounter type accepted")
		}

		if _, err := svc.BindEncounterBattleAtomic(
			ctx, 1, roll.ID, battleID, 7,
		); err != nil {
			t.Fatal(err)
		}

		restored, err := FromMap(repo.state.ToMap())
		if err != nil {
			t.Fatal(err)
		}

		if restored.PendingRoll == nil ||
			restored.PendingRoll.BattleID != battleID {
			t.Fatal("battle identity lost")
		}

		if _, err := svc.BindEncounterBattleAtomic(
			ctx, 1, roll.ID, "another-battle", 7,
		); err == nil {
			t.Fatal("battle replacement accepted")
		}

		if _, err := svc.ResolveEncounterAtomic(
			ctx, 1, roll.ID, "wrong-battle", 7, victory,
		); err == nil {
			t.Fatal("foreign battle result accepted")
		}

		repo.failCommit = true

		if _, err := svc.ResolveEncounterAtomic(
			ctx, 1, roll.ID, battleID, 7, victory,
		); err == nil {
			t.Fatal("failed transaction accepted")
		}

		if repo.state.PendingRoll == nil {
			t.Fatal("pending encounter lost")
		}

		repo.failCommit = false

		result, err := svc.ResolveEncounterAtomic(
			ctx, 1, roll.ID, battleID, 7, victory,
		)
		if err != nil {
			t.Fatal(err)
		}

		if result.AtGridNum != 2 ||
			result.PendingRoll != nil ||
			result.CanPlay != victory ||
			result.XYSZNum != 1 {
			t.Fatal("incorrect battle settlement")
		}

		if !victory && result.PenaltyType != 1 {
			t.Fatal("missing defeat penalty")
		}

		if _, err := svc.ResolveEncounterAtomic(
			ctx, 1, roll.ID, battleID, 7, victory,
		); err == nil {
			t.Fatal("duplicate battle result accepted")
		}
	}
}
