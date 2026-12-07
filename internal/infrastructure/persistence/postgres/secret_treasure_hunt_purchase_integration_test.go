package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"


	"go.uber.org/zap"
)

func setupSecretTreasureHuntPurchaseSchema(t *testing.T) (*Database, context.Context) {
	t.Helper()
	pool, ctx := openDisposablePostgres(t)
	setupItemSlotSchema(t, pool, ctx,
		"create table player.characters (id bigint primary key)",
		"insert into player.characters(id) values (99101), (99102)",
		`create table player.character_wallet (
			character_id bigint primary key references player.characters(id),
			gold bigint not null check (gold >= 0)
		)`,
		"insert into player.character_wallet(character_id, gold) values (99101, 1000), (99102, 10000)",
		`create table player.character_stat_features (
			character_id bigint not null references player.characters(id),
			feature_key text not null,
			state jsonb not null default '{}'::jsonb,
			updated_at timestamptz not null default now(),
			primary key(character_id, feature_key)
		)`,
		`create table player.test_pm_exp (
			character_id bigint primary key references player.characters(id),
			amount bigint not null default 0
		)`,
	)
	return &Database{pool: pool, logger: zap.NewNop()}, ctx
}

func addTestPMExp(txCtx context.Context, db *Database, characterID, amount int64) error {
	_, err := exec(txCtx, db.pool, `
		insert into player.test_pm_exp(character_id, amount) values ($1, $2)
		on conflict(character_id) do update set amount = player.test_pm_exp.amount + excluded.amount
	`, characterID, amount)
	return err
}

func TestSecretTreasureHuntPurchase_RollsBackWalletDiceAndPMExpTogether(t *testing.T) {
	db, ctx := setupSecretTreasureHuntPurchaseSchema(t)
	repo := NewStatFeatureRepository(db)
	grantFailure := errors.New("simulated Diamond EXP persistence failure")

	_, _, err := repo.PurchaseTreasureHuntDice(ctx, 99101, 1, 2, func(txCtx context.Context, characterID, amount int64) error {
		if err := addTestPMExp(txCtx, db, characterID, amount); err != nil {
			return err
		}
		return grantFailure
	})
	if !errors.Is(err, grantFailure) {
		t.Fatalf("PurchaseTreasureHuntDice() error = %v, want grant failure", err)
	}

	var gold int64
	if err := db.pool.QueryRow(ctx, "select gold from player.character_wallet where character_id = 99101").Scan(&gold); err != nil {
		t.Fatalf("read wallet after rollback: %v", err)
	}
	if gold != 1000 {
		t.Fatalf("wallet gold after rollback = %d, want 1000", gold)
	}

	var featureRows, pmExpRows int
	if err := db.pool.QueryRow(ctx, "select count(*) from player.character_stat_features where character_id = 99101 and feature_key = $1", treasurehuntFeatureKey()).Scan(&featureRows); err != nil {
		t.Fatalf("count feature state after rollback: %v", err)
	}
	if err := db.pool.QueryRow(ctx, "select count(*) from player.test_pm_exp where character_id = 99101").Scan(&pmExpRows); err != nil {
		t.Fatalf("count PM EXP after rollback: %v", err)
	}
	if featureRows != 0 || pmExpRows != 0 {
		t.Fatalf("rollback left feature rows=%d PM EXP rows=%d; want both zero", featureRows, pmExpRows)
	}
}

func TestSecretTreasureHuntPurchase_ConcurrentRequestsRespectSharedDailyCap(t *testing.T) {
	db, ctx := setupSecretTreasureHuntPurchaseSchema(t)
	repo := NewStatFeatureRepository(db)

	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _, err := repo.PurchaseTreasureHuntDice(ctx, 99102, 1, 30, func(txCtx context.Context, characterID, amount int64) error {
				return addTestPMExp(txCtx, db, characterID, amount)
			})
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)

	succeeded, rejected := 0, 0
	for err := range errs {
		if err == nil {
			succeeded++
		} else {
			rejected++
		}
	}
	if succeeded != 1 || rejected != 1 {
		t.Fatalf("concurrent purchase outcomes: succeeded=%d rejected=%d; want one each", succeeded, rejected)
	}

	var gold, pmExp int64
	if err := db.pool.QueryRow(ctx, "select gold from player.character_wallet where character_id = 99102").Scan(&gold); err != nil {
		t.Fatalf("read wallet after concurrent purchases: %v", err)
	}
	if err := db.pool.QueryRow(ctx, "select amount from player.test_pm_exp where character_id = 99102").Scan(&pmExp); err != nil {
		t.Fatalf("read PM EXP after concurrent purchases: %v", err)
	}
	var raw []byte
	if err := db.pool.QueryRow(ctx, "select state from player.character_stat_features where character_id = 99102 and feature_key = $1", treasurehuntFeatureKey()).Scan(&raw); err != nil {
		t.Fatalf("read dice state after concurrent purchases: %v", err)
	}
	var state map[string]interface{}
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatalf("decode dice state: %v", err)
	}
	if gold != 9400 || pmExp != 600 || int(state["ptSZnum"].(float64)) != 55 || int(state["allSZBuyNum"].(float64)) != 30 {
		t.Fatalf("concurrent final state: gold=%d PMEXP=%d dice=%v; want gold=9400 PMEXP=600 normal_dice=55 purchases=30", gold, pmExp, state)
	}
}

func treasurehuntFeatureKey() string {
	return "secret_treasure_hunt"
}
