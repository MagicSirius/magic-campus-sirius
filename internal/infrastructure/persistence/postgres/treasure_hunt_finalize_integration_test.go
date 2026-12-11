package postgres

import (
	"context"
	"testing"
	"time"
)

func TestTreasureHuntRankingFinalization(t *testing.T) {
	db, ctx := setupSecretTreasureHuntPurchaseSchema(t)

	_, err := db.pool.Exec(ctx, `
        alter table player.characters
        add column if not exists name text;

        create table player.secret_treasure_hunt_periods (
            id bigint generated always as identity primary key,
            period_key text unique not null,
            starts_at timestamptz not null,
            ends_at timestamptz not null,
            status text not null,
            finalized_at timestamptz
        );

        create table player.secret_treasure_hunt_runs (
            id bigint generated always as identity primary key,
            period_id bigint not null,
            character_id bigint not null,
            started_at timestamptz not null,
            completed_at timestamptz,
            elapsed_seconds integer,
            score bigint,
            status text not null
        );

        create table player.secret_treasure_hunt_movements (
            roll_id text primary key,
            period_id bigint not null,
            character_id bigint not null,
            run_id bigint not null,
            score integer not null,
            settled_at timestamptz not null
        );

        create table player.secret_treasure_hunt_rankings (
            period_id bigint not null,
            ranking_type text not null,
            rank_position integer not null,
            character_id bigint not null,
            character_name text not null,
            score bigint,
            time_seconds integer,
            source_run_id bigint not null,
            unique(period_id, ranking_type, rank_position),
            unique(period_id, ranking_type, character_id)
        );

        insert into player.secret_treasure_hunt_periods
            (period_key, starts_at, ends_at, status)
        values (
            'sth-2026-12-07',
            '2026-12-07T03:00:00Z',
            '2026-12-14T03:00:00Z',
            'open'
        );
    `)

	if err != nil {
		t.Fatal(err)
	}

	for i := 1; i <= 12; i++ {
		charID := int64(99100 + i)

		_, err := db.pool.Exec(ctx, `
            insert into player.characters(id, name)
            values ($1::bigint, 'Player-' || ($1::bigint)::text)
            on conflict (id) do update
            set name = excluded.name
        `, charID)

		if err != nil {
			t.Fatal(err)
		}

		var runID int64

		err = db.pool.QueryRow(ctx, `
            insert into player.secret_treasure_hunt_runs
                (period_id, character_id, started_at,
                 completed_at, elapsed_seconds, score, status)
            values (
                1, $1,
                '2026-12-10T10:00:00Z',
                '2026-12-10T10:00:00Z'::timestamptz
                    + $2::integer * interval '1 second',
                $2::integer, $3::bigint, 'completed'
            )
            returning id
        `, charID, 100+i, i*10).Scan(&runID)

		if err != nil {
			t.Fatal(err)
		}

		_, err = db.pool.Exec(ctx, `
            insert into player.secret_treasure_hunt_movements
                (roll_id, period_id, character_id,
                 run_id, score, settled_at)
            values (
                ($1::bigint)::text, 1, $2::bigint, $3::bigint, $4::integer,
                '2026-12-10T10:00:00Z'
            )
        `, runID, charID, runID, i*10)

		if err != nil {
			t.Fatal(err)
		}
	}

	repo := NewStatFeatureRepository(db)

	early := time.Date(
		2026, 12, 13, 0, 0, 0, 0, time.UTC,
	)

	if err := repo.FinalizeTreasureHuntPeriod(
		ctx, "sth-2026-12-07", early,
	); err == nil {
		t.Fatal("premature finalization accepted")
	}

	now := time.Date(
		2026, 12, 14, 3, 0, 0, 0, time.UTC,
	)

	for i := 0; i < 2; i++ {
		if err := repo.FinalizeExpiredTreasureHuntPeriods(ctx, now); err != nil {
			t.Fatal(err)
		}
	}

	for _, kind := range []string{"score", "speed"} {
		var count int

		err := db.pool.QueryRow(ctx, `
            select count(*)
            from player.secret_treasure_hunt_rankings
            where ranking_type = $1
        `, kind).Scan(&count)

		if err != nil || count != 10 {
			t.Fatalf(
				"invalid ranking %s: count=%d err=%v",
				kind, count, err,
			)
		}
	}

	var winner int64
	var score int64

	err = db.pool.QueryRow(ctx, `
        select character_id, score
        from player.secret_treasure_hunt_rankings
        where ranking_type = 'score'
          and rank_position = 1
    `).Scan(&winner, &score)

	if err != nil || winner != 99112 || score != 120 {
		t.Fatalf("invalid score winner: %d %d %v",
			winner, score, err)
	}

	var elapsed int

	err = db.pool.QueryRow(ctx, `
        select character_id, time_seconds
        from player.secret_treasure_hunt_rankings
        where ranking_type = 'speed'
          and rank_position = 1
    `).Scan(&winner, &elapsed)

	if err != nil || winner != 99101 || elapsed != 101 {
		t.Fatalf("invalid speed winner: %d %d %v",
			winner, elapsed, err)
	}

	sink := &sthAchievementTestSink{
		ranks:    make(map[int64]int),
		finishes: make(map[int64]int),
	}

	for i := 0; i < 2; i++ {
		if err := repo.ReconcileTreasureHuntAchievements(ctx, sink); err != nil {
			t.Fatal(err)
		}
	}

	if len(sink.ranks) != 10 {
		t.Fatalf("expected 10 ranked characters, got %d", len(sink.ranks))
	}

	if sink.ranks[99112] != 1 || sink.ranks[99103] != 10 {
		t.Fatalf("incorrect score rankings: %v", sink.ranks)
	}

	if len(sink.finishes) != 12 {
		t.Fatalf("expected 12 completed characters, got %d", len(sink.finishes))
	}

	if sink.finishes[99101] != 101 || sink.finishes[99112] != 112 {
		t.Fatalf("incorrect finish times: %v", sink.finishes)
	}

	t.Log("Achievement reconciliation validated")

	t.Log("Both rankings validated: top 10 and idempotency")
}

type sthAchievementTestSink struct {
	ranks    map[int64]int
	finishes map[int64]int
}

func (s *sthAchievementTestSink) OnSecretTreasureHuntScoreRanked(
	ctx context.Context, charID int64, rank int,
) error {
	s.ranks[charID] = rank
	return nil
}

func (s *sthAchievementTestSink) OnSecretTreasureHuntFinished(
	ctx context.Context, charID int64, elapsed int,
) error {
	s.finishes[charID] = elapsed
	return nil
}
