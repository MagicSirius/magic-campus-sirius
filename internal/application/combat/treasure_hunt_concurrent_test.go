package combat

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"go.uber.org/zap"

	domaincombat "mcgame-server/internal/domain/combat"
)

func TestTreasureHuntConcurrentFinalization(t *testing.T) {
	ctx := context.Background()
	repo := newTestBattleRepo()
	logs := &testBattleLogRepo{}

	service := NewService(
		repo,
		logs,
		nil,
		&testCharacterRepo{},
		nil,
		&testPetRepo{},
		zap.NewNop(),
	)

	battle := domaincombat.NewBattle(
		domaincombat.BattleTypePVE, 20,
	)

	battle.TreasureHuntCharacterID = 1
	battle.TreasureHuntRollID =
		"0123456789abcdef0123456789abcdef"
	battle.TreasureHuntEncounterType = 7
	battle.SuppressStandardRewards = true

	battle.AddParticipant(&domaincombat.Participant{
		ID:         "1",
		Side:       domaincombat.SidePlayer,
		EntityType: domaincombat.ParticipantTypeCharacter,
		EntityID:   1,
		IsAlive:    true,
	})

	battle.Start()

	if err := repo.Store(battle); err != nil {
		t.Fatal(err)
	}

	battle.PreserveTreasureHuntOutcome(
		domaincombat.SidePlayer,
	)

	var calls atomic.Int32

	service.SetTreasureHuntResultHandler(
		func(
			ctx context.Context,
			b *domaincombat.Battle,
			victory bool,
		) error {
			calls.Add(1)

			if !victory {
				t.Error("original victory changed")
			}

			return nil
		},
	)

	const workers = 32

	var wg sync.WaitGroup

	start := make(chan struct{})
	results := make(
		chan *domaincombat.BattleResult, workers,
	)

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			<-start

			winner := domaincombat.SidePlayer

			if i%2 == 0 {
				winner = domaincombat.SideEnemy
			}

			results <- service.EndBattle(
				ctx, battle, winner,
			)
		}(i)
	}

	close(start)
	wg.Wait()
	close(results)

	var original *domaincombat.BattleResult

	for result := range results {
		if result == nil {
			t.Fatal("missing battle result")
		}

		if result.WinnerSide != domaincombat.SidePlayer {
			t.Fatal("incorrect winner")
		}

		if original == nil {
			original = result
		} else if original != result {
			t.Fatal("different final results")
		}
	}

	if calls.Load() != 1 {
		t.Fatalf(
			"persistence calls = %d, want 1",
			calls.Load(),
		)
	}

	if len(logs.savedBattles) != 1 {
		t.Fatal("duplicate battle logs")
	}

	if battle.IsActive() {
		t.Fatal("battle remains active")
	}

	if _, err := repo.GetByID(battle.ID); err == nil {
		t.Fatal("completed battle was not removed")
	}
}
