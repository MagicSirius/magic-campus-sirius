package postgres

import (
	"context"
	"errors"
	"testing"

	"mcgame-server/internal/application/treasurehunt"
)

func TestTreasureHuntMovementScoreAtomic(t *testing.T) {
	db, ctx := setupSecretTreasureHuntPurchaseSchema(t)

	_, err := db.pool.Exec(ctx, `
        create table player.secret_treasure_hunt_periods (
            id bigint generated always as identity primary key,
            period_key text not null unique,
            starts_at timestamptz not null,
            ends_at timestamptz not null,
            status text not null
        );

        
create table player.secret_treasure_hunt_runs (
    id bigint generated always as identity primary key,
    period_id bigint not null references
        player.secret_treasure_hunt_periods(id),
    character_id bigint not null,
    started_at timestamptz not null,
    completed_at timestamptz,
    elapsed_seconds integer,
    score bigint,
    status text not null
);

create unique index sth_runs_one_active_character_idx
on player.secret_treasure_hunt_runs(period_id, character_id)
where status = 'started';

create table player.secret_treasure_hunt_movements (
 settled_at timestamptz not null default now(),
            roll_id text primary key,
run_id bigint not null references
    player.secret_treasure_hunt_runs(id),

            period_id bigint not null references
                player.secret_treasure_hunt_periods(id),
            character_id bigint not null,
            origin integer not null,
            destination integer not null,
            steps integer not null,
            score integer not null
        );
    `)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewStatFeatureRepository(db)
	svc := treasurehunt.NewService(repo)

	initial, err := repo.MutateTreasureHuntState(
		ctx, 99101,
		func(s *treasurehunt.State) error {
			s.AtGridNum = 7
			s.XYSZNum = 2

			_, err := s.ReserveRoll("xy", 1)
			if err != nil {
				return err
			}

			s.PendingRoll.PeriodKey = "sth-2026-12-07"
			s.PendingRoll.ReservedAt = "2026-12-11T05:00:00Z"

			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	roll := initial.PendingRoll
	if roll == nil || roll.Reward == nil {
		t.Fatal("missing chest roll")
	}

	if roll.RunID <= 0 {
		t.Fatal("missing persisted run id")
	}

	failure := errors.New("simulated reward failure")

	_, err = svc.ClaimChestAtomic(
		ctx, 99101, roll.ID,
		func(context.Context, int64, treasurehunt.ChestReward) error {
			return failure
		},
	)

	if !errors.Is(err, failure) {
		t.Fatalf("expected rollback: %v", err)
	}

	var count int
	var score int

	check := func(wantCount, wantScore int) {
		t.Helper()

		err := db.pool.QueryRow(ctx, `
            select count(*), coalesce(sum(score), 0)
            from player.secret_treasure_hunt_movements
        `).Scan(&count, &score)

		if err != nil {
			t.Fatal(err)
		}

		if count != wantCount || score != wantScore {
			t.Fatalf(
				"count=%d score=%d; expected %d/%d",
				count, score, wantCount, wantScore,
			)
		}
	}

	check(0, 0)

	grant := func(
		context.Context,
		int64,
		treasurehunt.ChestReward,
	) error {
		return nil
	}

	_, err = svc.ClaimChestAtomic(
		ctx, 99101, roll.ID, grant,
	)
	if err != nil {
		t.Fatal(err)
	}

	check(1, 1)

	var runScore int64

	if err := db.pool.QueryRow(ctx, `
    select score
    from player.secret_treasure_hunt_runs
    where id = $1
`, roll.RunID).Scan(&runScore); err != nil {
		t.Fatal(err)
	}

	if runScore != 1 {
		t.Fatalf("invalid run score: %d", runScore)
	}

	_, err = svc.ClaimChestAtomic(
		ctx, 99101, roll.ID, grant,
	)
	if err == nil {
		t.Fatal("duplicate movement accepted")
	}

	check(1, 1)

	t.Log("Movement score persisted without duplication")

	// Reserve another movement in the same active run.
	next, err := repo.MutateTreasureHuntState(
		ctx, 99101,
		func(s *treasurehunt.State) error {
			s.AtGridNum = 102
			s.XYSZNum = 1

			_, err := s.ReserveRoll("xy", 1)
			if err != nil {
				return err
			}

			s.PendingRoll.PeriodKey = "sth-2026-12-07"
			s.PendingRoll.ReservedAt = "2026-12-11T05:01:00Z"

			return nil
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if next.PendingRoll == nil ||
		next.PendingRoll.RunID != roll.RunID {
		t.Fatal("active run was not recovered")
	}

	finishID := next.PendingRoll.ID

	// Reload persisted state before finishing.
	restored, err := repo.MutateTreasureHuntState(
		ctx, 99101,
		func(s *treasurehunt.State) error {
			return nil
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if restored.PendingRoll == nil ||
		restored.PendingRoll.RunID != roll.RunID ||
		restored.PendingRoll.ID != finishID {
		t.Fatal("run identity lost after reload")
	}

	finished, err := repo.MutateTreasureHuntCompletion(
		ctx, 99101,
		func(_ context.Context, s *treasurehunt.State) error {
			return s.ResolveFinishRoll(finishID)
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if finished.AtGridNum != treasurehunt.BoardCellCount ||
		finished.CompletionID != finishID {
		t.Fatal("invalid completion state")
	}

	var status string
	var elapsed int
	var totalScore int64

	err = db.pool.QueryRow(ctx, `
        select status, elapsed_seconds, score
        from player.secret_treasure_hunt_runs
        where id = $1
    `, roll.RunID).Scan(
		&status, &elapsed, &totalScore,
	)

	if err != nil {
		t.Fatal(err)
	}

	if status != "completed" ||
		elapsed <= 0 ||
		totalScore != 2 {
		t.Fatalf(
			"invalid completion: %s %d %d",
			status, elapsed, totalScore,
		)
	}

	check(2, 2)

	// Repeated completion must not duplicate score.
	_, err = repo.MutateTreasureHuntCompletion(
		ctx, 99101,
		func(_ context.Context, s *treasurehunt.State) error {
			return s.ResolveFinishRoll(finishID)
		},
	)

	if err == nil {
		t.Fatal("duplicate completion accepted")
	}

	check(2, 2)

	t.Log("Run recovery, completion and timer validated")

}
