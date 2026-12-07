package postgres

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"go.uber.org/zap"
)

func setupSecretTreasureHuntClaimSchema(t *testing.T) (*Database, context.Context) {
	t.Helper()
	pool, ctx := openDisposablePostgres(t)
	setupItemSlotSchema(t, pool, ctx,
		"create table player.characters (id bigint primary key)",
		"insert into player.characters(id) values (99001)",
		`create table player.secret_treasure_hunt_periods (
			id bigint generated always as identity primary key,
			status text not null,
			finalized_at timestamptz
		)`,
		`create table player.secret_treasure_hunt_rankings (
			period_id bigint not null,
			ranking_type text not null,
			character_id bigint not null,
			rank_position integer not null,
			unique(period_id, ranking_type, character_id)
		)`,
		`create table player.secret_treasure_hunt_reward_claims (
			id bigint generated always as identity primary key,
			period_id bigint not null,
			ranking_type text not null,
			character_id bigint not null,
			rank_position integer not null,
			reward_item_id integer not null,
			status text not null,
			granted_at timestamptz,
			unique(period_id, ranking_type, character_id)
		)`,
		`create table player.test_reward_inventory (
			character_id bigint not null,
			item_id integer not null
		)`,
		"insert into player.secret_treasure_hunt_periods(status, finalized_at) values ('finalized', now())",
		"insert into player.secret_treasure_hunt_rankings(period_id, ranking_type, character_id, rank_position) values (1, 'score', 99001, 1), (1, 'speed', 99001, 4)",
	)
	return &Database{pool: pool, logger: zap.NewNop()}, ctx
}

func TestSecretTreasureHuntRewardClaim_RollsBackClaimWhenGrantFails(t *testing.T) {
	db, ctx := setupSecretTreasureHuntClaimSchema(t)
	repo := NewStatFeatureRepository(db)
	grantFailure := errors.New("simulated inventory insertion failure")

	result, err := repo.RedeemSecretTreasureHuntReward(ctx, 99001, "score",
		func(txCtx context.Context, characterID int64, packageID int) error {
			if _, execErr := exec(txCtx, db.pool,
				"insert into player.test_reward_inventory(character_id, item_id) values ($1, $2)",
				characterID, packageID,
			); execErr != nil {
				return execErr
			}
			return grantFailure
		},
	)
	if !errors.Is(err, grantFailure) {
		t.Fatalf("RedeemSecretTreasureHuntReward() error = %v, want grant failure", err)
	}
	if result != nil {
		t.Fatalf("failed redemption returned result %#v, want nil", result)
	}

	var claims, inventoryItems int
	if err := db.pool.QueryRow(ctx, "select count(*) from player.secret_treasure_hunt_reward_claims").Scan(&claims); err != nil {
		t.Fatalf("count claims after rollback: %v", err)
	}
	if err := db.pool.QueryRow(ctx, "select count(*) from player.test_reward_inventory").Scan(&inventoryItems); err != nil {
		t.Fatalf("count inventory after rollback: %v", err)
	}
	if claims != 0 || inventoryItems != 0 {
		t.Fatalf("failed grant left claims=%d inventory_items=%d; want both zero", claims, inventoryItems)
	}
}

func TestSecretTreasureHuntRewardClaim_IsIdempotentAndSerializesConcurrentClaims(t *testing.T) {
	db, ctx := setupSecretTreasureHuntClaimSchema(t)
	repo := NewStatFeatureRepository(db)
	var grantCalls atomic.Int32
	grant := func(txCtx context.Context, characterID int64, packageID int) error {
		grantCalls.Add(1)
		_, err := exec(txCtx, db.pool,
			"insert into player.test_reward_inventory(character_id, item_id) values ($1, $2)",
			characterID, packageID,
		)
		return err
	}

	first, err := repo.RedeemSecretTreasureHuntReward(ctx, 99001, "score", grant)
	if err != nil {
		t.Fatalf("first redemption: %v", err)
	}
	if first == nil || !first.Granted || first.AlreadyClaimed || first.Rank != 1 || first.PackageID != 5290 {
		t.Fatalf("first redemption result = %#v, want granted rank 1 package 5290", first)
	}

	repeated, err := repo.RedeemSecretTreasureHuntReward(ctx, 99001, "score", grant)
	if err != nil {
		t.Fatalf("repeated redemption: %v", err)
	}
	if repeated == nil || !repeated.AlreadyClaimed || repeated.Granted {
		t.Fatalf("repeated redemption result = %#v, want AlreadyClaimed", repeated)
	}
	if got := grantCalls.Load(); got != 1 {
		t.Fatalf("grant callback called %d times after repeated claim, want 1", got)
	}

	// Speed ranking is a separate entitlement and maps rank 4 to package 5297.
	speed, err := repo.RedeemSecretTreasureHuntReward(ctx, 99001, "speed", grant)
	if err != nil {
		t.Fatalf("speed redemption: %v", err)
	}
	if speed == nil || !speed.Granted || speed.Rank != 4 || speed.PackageID != 5297 {
		t.Fatalf("speed redemption result = %#v, want granted rank 4 package 5297", speed)
	}

	// A second independent database fixture is not needed for the concurrency
	// assertion: use another ranked character/period row under the same fixture.
	if _, err := db.pool.Exec(ctx, "insert into player.characters(id) values (99002)"); err != nil {
		t.Fatalf("insert concurrent test character: %v", err)
	}
	if _, err := db.pool.Exec(ctx, "insert into player.secret_treasure_hunt_rankings(period_id, ranking_type, character_id, rank_position) values (1, 'score', 99002, 2)"); err != nil {
		t.Fatalf("insert concurrent test rank: %v", err)
	}

	start := make(chan struct{})
	results := make(chan *SecretTreasureHuntRewardClaimResult, 2)
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			result, claimErr := repo.RedeemSecretTreasureHuntReward(ctx, 99002, "score", grant)
			if claimErr != nil {
				errs <- claimErr
				return
			}
			results <- result
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	close(errs)
	for claimErr := range errs {
		t.Fatalf("concurrent redemption returned error: %v", claimErr)
	}

	granted, alreadyClaimed := 0, 0
	for result := range results {
		if result == nil {
			t.Fatal("concurrent redemption returned nil result")
		}
		if result.Granted {
			granted++
		}
		if result.AlreadyClaimed {
			alreadyClaimed++
		}
	}
	if granted != 1 || alreadyClaimed != 1 {
		t.Fatalf("concurrent outcomes: granted=%d already_claimed=%d; want one each", granted, alreadyClaimed)
	}

	var claimCount, inventoryCount int
	if err := db.pool.QueryRow(ctx,
		"select count(*) from player.secret_treasure_hunt_reward_claims where character_id = 99002 and ranking_type = 'score'",
	).Scan(&claimCount); err != nil {
		t.Fatalf("count concurrent claims: %v", err)
	}
	if err := db.pool.QueryRow(ctx,
		"select count(*) from player.test_reward_inventory where character_id = 99002",
	).Scan(&inventoryCount); err != nil {
		t.Fatalf("count concurrent inventory rewards: %v", err)
	}
	if claimCount != 1 || inventoryCount != 1 {
		t.Fatalf("concurrent persisted state: claims=%d inventory=%d; want one each", claimCount, inventoryCount)
	}
}
