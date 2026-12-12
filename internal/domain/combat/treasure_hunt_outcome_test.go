package combat

import "testing"

func TestTreasureHuntOutcomePreservation(t *testing.T) {
	for _, winner := range []Side{SidePlayer, SideEnemy} {
		battle := NewBattle(BattleTypePVE, 1)

		battle.TreasureHuntRollID =
			"0123456789abcdef0123456789abcdef"

		if _, pending := battle.PendingTreasureHuntOutcome(); pending {
			t.Fatal("unexpected pending outcome")
		}

		if got := battle.PreserveTreasureHuntOutcome(winner); got != winner {
			t.Fatal("original outcome was not preserved")
		}

		opposite := SideEnemy
		if winner == SideEnemy {
			opposite = SidePlayer
		}

		for i := 0; i < 10; i++ {
			got := battle.PreserveTreasureHuntOutcome(opposite)

			if got != winner {
				t.Fatal("original outcome changed during retry")
			}

			saved, pending := battle.PendingTreasureHuntOutcome()

			if !pending || saved != winner {
				t.Fatal("pending outcome was lost")
			}
		}

		battle.End(&BattleResult{
			WinnerSide: winner,
		})

		if _, pending := battle.PendingTreasureHuntOutcome(); pending {
			t.Fatal("completed battle remains pending")
		}
	}
}
