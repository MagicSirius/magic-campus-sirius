package character

import (
	"mcgame-server/internal/domain/stats"
	"testing"
)

func TestRuneReductionDoesNotIncreasePenetration(t *testing.T) {
	base := Character{MaxHP: 1000}
	equipped := base

	equipped.RunePhysReduce = 2.5
	equipped.RuneMagicReduce = 3.5

	before := base.Effective()
	after := equipped.Effective()

	checks := []struct {
		id    stats.PropID
		delta int64
	}{
		{stats.PropPhysDmgCut, 25},
		{stats.PropMagDmgCut, 35},
		{stats.PropDefy, 0},
		{stats.PropMagDefy, 0},
	}

	for _, check := range checks {
		got := after.Get(check.id) - before.Get(check.id)
		if got != check.delta {
			t.Errorf("prop %d: got %d, want %d",
				check.id, got, check.delta)
		}
	}
}
