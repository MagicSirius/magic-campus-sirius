package postgres

import (
	"context"
	"errors"
	"testing"

	"mcgame-server/internal/domain/statfeature"
	"go.uber.org/zap"
)

func TestWarSpriteFeatureState_PostgresAtomicWallet(t *testing.T) {
	pool, ctx := openDisposablePostgres(t)
	setupItemSlotSchema(t, pool, ctx,
		"create table player.characters (id bigint primary key, gold bigint not null, war_sprite bigint not null, battle_sprite bigint not null)",
		"insert into player.characters values (9401, 5000, 1000, 100)",
		"create table player.wsp_test_state (cid bigint primary key, feature text not null, state jsonb not null)",
		"create function player.upsert_character_feature_state(bigint, text, jsonb) returns boolean language sql as 'insert into player.wsp_test_state values ($1, $2, $3) on conflict (cid) do update set state = excluded.state returning true'",
	)
	db := &Database{pool: pool, logger: zap.NewNop()}
	repo := &StatFeatureRepository{db: db}
	failure := errors.New("simulated downstream failure")
	for _, tc := range []struct {
		name, debit string
		gold, war, battle int
	}{
		{"gold", "gold = gold - 350", 4650, 1000, 100},
		{"war", "war_sprite = war_sprite - 350", 5000, 650, 100},
		{"battle", "battle_sprite = battle_sprite - 28", 5000, 1000, 72},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, "update player.characters set gold=5000, war_sprite=1000, battle_sprite=100 where id=9401"); err != nil { t.Fatal(err) }
			if _, err := pool.Exec(ctx, "delete from player.wsp_test_state"); err != nil { t.Fatal(err) }
			callbacks := 0
			run := func(fail bool) error {
				return db.RunInCharacterTransaction(ctx, 9401, func(txCtx context.Context) error {
					if _, err := exec(txCtx, pool, "update player.characters set "+tc.debit+" where id=9401"); err != nil { return err }
					if err := repo.UpsertCharacterFeatureState(txCtx, &statfeature.CharacterFeatureState{
						CharacterID: 9401, FeatureKey: statfeature.FeatureWarSprite,
						State: map[string]any{"wObj": map[string]any{"1": 1101}},
					}); err != nil { return err }
					AfterCommit(txCtx, func() { callbacks++ })
					if fail { return failure }
					return nil
				})
			}
			check := func(gold, war, battle, count int) {
				t.Helper()
				var g,w,b,n int
				if err := pool.QueryRow(ctx, "select gold, war_sprite, battle_sprite from player.characters where id=9401").Scan(&g,&w,&b); err != nil { t.Fatal(err) }
				if err := pool.QueryRow(ctx, "select count(*) from player.wsp_test_state where cid=9401").Scan(&n); err != nil { t.Fatal(err) }
				if g!=gold || w!=war || b!=battle || n!=count { t.Fatalf("wallet/state = %d,%d,%d,%d; want %d,%d,%d,%d",g,w,b,n,gold,war,battle,count) }
			}
			if err := run(true); !errors.Is(err,failure) { t.Fatalf("rollback error: %v",err) }
			check(5000,1000,100,0)
			if callbacks!=0 { t.Fatal("rollback published callback") }
			if err := run(false); err!=nil { t.Fatal(err) }
			check(tc.gold,tc.war,tc.battle,1)
			if callbacks!=1 { t.Fatalf("commit callbacks: %d",callbacks) }
		})
	}
}
