package postgres

import (
	"fmt"
	"mcgame-server/internal/application/treasurehunt"
	"sync"
	"testing"
)

func TestTreasureHuntEncounterResultPersistence(t *testing.T) {
	db, ctx := setupSecretTreasureHuntPurchaseSchema(t)

	_, err := db.pool.Exec(ctx, `
        create table if not exists
        player.secret_treasure_hunt_encounter_results (
            battle_id uuid primary key,
            roll_id text not null unique,
            character_id bigint not null
                references player.characters(id),
            encounter_type integer not null
                check (encounter_type between 7 and 10),
            victory boolean not null,
            recorded_at timestamptz not null default now(),
            processed_at timestamptz
        )
    `)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewStatFeatureRepository(db)

	const charID int64 = 99101
	const rollID = "0123456789abcdef0123456789abcdef"
	const battleID = "11111111-1111-4111-8111-111111111111"

	var wg sync.WaitGroup
	results := make(chan error, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			results <- repo.RecordTreasureHuntEncounterResult(
				ctx, charID, rollID, battleID, 7, true,
			)
		}()
	}

	wg.Wait()
	close(results)

	for err := range results {
		if err != nil {
			t.Fatal(err)
		}
	}

	var count int

	err = db.pool.QueryRow(ctx, `
        select count(*)
        from player.secret_treasure_hunt_encounter_results
        where roll_id = $1
    `, rollID).Scan(&count)

	if err != nil || count != 1 {
		t.Fatalf("duplicate result: count=%d err=%v", count, err)
	}

	if err := repo.RecordTreasureHuntEncounterResult(
		ctx, charID, rollID, battleID, 7, false,
	); err == nil {
		t.Fatal("contradictory result accepted")
	}

	if err := repo.RecordTreasureHuntEncounterResult(
		ctx, charID, rollID,
		"22222222-2222-4222-8222-222222222222",
		7, true,
	); err == nil {
		t.Fatal("foreign battle accepted")
	}

	if err := repo.RecordTreasureHuntEncounterResult(
		ctx, charID, rollID, battleID, 8, true,
	); err == nil {
		t.Fatal("incorrect encounter type accepted")
	}

	var victory bool

	err = db.pool.QueryRow(ctx, `
        select victory
        from player.secret_treasure_hunt_encounter_results
        where battle_id = $1::uuid
    `, battleID).Scan(&victory)

	if err != nil || !victory {
		t.Fatal("original result was modified")
	}
}

func TestTreasureHuntEncounterProcessing(t *testing.T) {
	for _, victory := range []bool{true, false} {
		t.Run(fmt.Sprintf("victory_%t", victory), func(t *testing.T) {
			db, ctx := setupSecretTreasureHuntPurchaseSchema(t)

			_, err := db.pool.Exec(ctx, `
                create table if not exists
                player.secret_treasure_hunt_encounter_results (
                    battle_id uuid primary key,
                    roll_id text not null unique,
                    character_id bigint not null
                        references player.characters(id),
                    encounter_type integer not null,
                    victory boolean not null,
                    recorded_at timestamptz not null default now(),
                    processed_at timestamptz
                )
            `)
			if err != nil {
				t.Fatal(err)
			}

			repo := NewStatFeatureRepository(db)
			svc := treasurehunt.NewService(repo)

			const charID int64 = 99101
			const battleID = "33333333-3333-4333-8333-333333333333"

			state, err := repo.MutateTreasureHuntState(
				ctx, charID,
				func(s *treasurehunt.State) error {
					s.AtGridNum = 1
					s.XYSZNum = 2
					s.NullGridMapData[2] = 7
					_, err := s.ReserveRoll("xy", 1)
					return err
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			rollID := state.PendingRoll.ID

			_, err = svc.BindEncounterBattleAtomic(
				ctx, charID, rollID, battleID, 7,
			)
			if err != nil {
				t.Fatal(err)
			}

			err = repo.RecordTreasureHuntEncounterResult(
				ctx, charID, rollID, battleID, 7, victory,
			)
			if err != nil {
				t.Fatal(err)
			}

			if err := repo.RecoverTreasureHuntEncounterResults(ctx); err != nil {
				t.Fatal(err)
			}

			if err := repo.RecoverTreasureHuntEncounterResults(ctx); err != nil {
				t.Fatal(err)
			}

			for i := 0; i < 3; i++ {
				if err := repo.ProcessTreasureHuntEncounterResult(
					ctx, charID, battleID,
				); err != nil {
					t.Fatal(err)
				}
			}

			state, err = repo.MutateTreasureHuntState(
				ctx, charID,
				func(s *treasurehunt.State) error {
					return nil
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			if state.AtGridNum != 2 ||
				state.PendingRoll != nil ||
				state.XYSZNum != 1 ||
				state.CanPlay != victory {
				t.Fatalf("incorrect settlement: %+v", state)
			}

			if !victory && state.PenaltyType != 1 {
				t.Fatal("defeat penalty missing")
			}

			var processed bool

			err = db.pool.QueryRow(ctx, `
                select processed_at is not null
                from player.secret_treasure_hunt_encounter_results
                where battle_id = $1::uuid
            `, battleID).Scan(&processed)

			if err != nil || !processed {
				t.Fatal("result not marked as processed")
			}
		})
	}
}
