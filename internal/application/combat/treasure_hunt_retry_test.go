package combat

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/zap"

	domaincombat "mcgame-server/internal/domain/combat"
)

func TestTreasureHuntBattlePersistenceRetry(t *testing.T) {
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

	attempts := 0

	service.SetTreasureHuntResultHandler(
		func(
			ctx context.Context,
			b *domaincombat.Battle,
			victory bool,
		) error {
			attempts++

			if !victory {
				t.Fatal("original victory changed")
			}

			if b.ID != battle.ID {
				t.Fatal("battle identity changed")
			}

			if attempts <= 2 {
				return errors.New(
					"simulated persistence failure",
				)
			}

			return nil
		},
	)

	for i := 0; i < 2; i++ {
		winner := domaincombat.SidePlayer

		if i == 1 {
			winner = domaincombat.SideEnemy
		}

		result := service.EndBattle(ctx, battle, winner)

		if result != nil {
			t.Fatal("failed persistence finalized battle")
		}

		if !battle.IsActive() {
			t.Fatal("battle became inactive prematurely")
		}

		if _, err := repo.GetByID(battle.ID); err != nil {
			t.Fatal("pending battle removed")
		}

		if len(logs.savedBattles) != 0 {
			t.Fatal("battle logged before persistence")
		}
	}

	result := service.EndBattle(
		ctx, battle, domaincombat.SideEnemy,
	)

	if result == nil {
		t.Fatal("battle did not recover")
	}

	if result.WinnerSide != domaincombat.SidePlayer {
		t.Fatal("original victory not preserved")
	}

	if result.ExpReward != 0 ||
		result.MoneyReward != 0 ||
		len(result.ItemRewards) != 0 {
		t.Fatal("unexpected standard rewards")
	}

	if battle.IsActive() {
		t.Fatal("completed battle remains active")
	}

	if _, err := repo.GetByID(battle.ID); err == nil {
		t.Fatal("completed battle was not removed")
	}

	for i := 0; i < 10; i++ {
		repeated := service.EndBattle(
			ctx, battle, domaincombat.SideEnemy,
		)

		if repeated != result {
			t.Fatal("final result changed")
		}
	}

	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}

	if len(logs.savedBattles) != 1 {
		t.Fatal("battle log duplicated")
	}
}
