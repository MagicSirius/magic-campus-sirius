package postgres

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func openDisposablePostgres(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()
	dsn := os.Getenv("POSTGRES_INTEGRATION_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_INTEGRATION_TEST_URL is not set; skipping disposable PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to disposable PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping disposable PostgreSQL: %v", err)
	}
	return pool, ctx
}

func setupItemSlotSchema(t *testing.T, pool *pgxpool.Pool, ctx context.Context, extra ...string) {
	t.Helper()
	setup := []string{
		"drop schema if exists player cascade",
		"create schema player",
		`create table player.character_items (
			id bigint primary key,
			character_id bigint not null,
			slot_type integer not null,
			slot_index integer not null,
			updated_at timestamptz not null
		)`,
		`create function player.move_character_item(
			p_id bigint, p_slot_type integer, p_slot_index integer, p_now timestamptz
		) returns boolean language sql as 'with upd as (update player.character_items set slot_type = p_slot_type, slot_index = p_slot_index, updated_at = p_now where id = p_id returning 1) select exists(select 1 from upd)'`,
	}
	setup = append(setup, extra...)
	for _, statement := range setup {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("prepare isolated player schema: %v", err)
		}
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = pool.Exec(cleanupCtx, "drop schema if exists player cascade")
	})
}

func TestItemRepositoryMoveItems_RollsBackAllMovesOnFailure(t *testing.T) {
	pool, ctx := openDisposablePostgres(t)
	setupItemSlotSchema(t, pool, ctx,
		"insert into player.character_items values (7001, 9001, 0, 4, now()), (7002, 9001, 1, 2, now()), (7003, 9001, 0, 5, now()), (7004, 9001, 0, 6, now())",
	)
	repo := NewItemRepository(&Database{pool: pool, logger: zap.NewNop()})

	failedMoves := []domainitem.SlotMove{
		{ItemID: 7002, SlotType: domainitem.SlotTypeBag, SlotIndex: 0},
		{ItemID: 7999, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 2},
	}
	if err := repo.MoveItems(ctx, failedMoves); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("MoveItems() error = %v, want ErrItemNotFound", err)
	}
	var slotType, slotIndex int
	if err := pool.QueryRow(ctx, "select slot_type, slot_index from player.character_items where id = 7002").Scan(&slotType, &slotIndex); err != nil {
		t.Fatalf("read item after rolled-back move: %v", err)
	}
	if slotType != int(domainitem.SlotTypeEquipped) || slotIndex != 2 {
		t.Fatalf("first move was not rolled back: slot=(%d,%d), want equipped/2", slotType, slotIndex)
	}

	successfulMoves := []domainitem.SlotMove{
		{ItemID: 7002, SlotType: domainitem.SlotTypeBag, SlotIndex: 0},
		{ItemID: 7001, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 20},
	}
	if err := repo.MoveItems(ctx, successfulMoves); err != nil {
		t.Fatalf("MoveItems() successful batch error = %v", err)
	}
	var firstType, firstIndex, secondType, secondIndex int
	if err := pool.QueryRow(ctx, `select
		(select slot_type from player.character_items where id = 7002),
		(select slot_index from player.character_items where id = 7002),
		(select slot_type from player.character_items where id = 7001),
		(select slot_index from player.character_items where id = 7001)`,
	).Scan(&firstType, &firstIndex, &secondType, &secondIndex); err != nil {
		t.Fatalf("read committed batch: %v", err)
	}
	if firstType != int(domainitem.SlotTypeBag) || firstIndex != 0 ||
		secondType != int(domainitem.SlotTypeEquipped) || secondIndex != 20 {
		t.Fatalf("committed batch slots = (%d,%d), (%d,%d)", firstType, firstIndex, secondType, secondIndex)
	}

	if err := repo.MoveItem(ctx, 7001, domainitem.SlotTypeBag, 0); !pkgerrors.Is(err, pkgerrors.ErrCannotEquip) {
		t.Fatalf("MoveItem() occupied destination error = %v, want ErrCannotEquip", err)
	}

	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, id := range []int64{7003, 7004} {
		wg.Add(1)
		go func(itemID int64) {
			defer wg.Done()
			<-start
			errs <- repo.MoveItem(ctx, itemID, domainitem.SlotTypeEquipped, 10)
		}(id)
	}
	close(start)
	wg.Wait()
	close(errs)
	successes, conflicts := 0, 0
	for err := range errs {
		if err == nil {
			successes++
		} else if pkgerrors.Is(err, pkgerrors.ErrCannotEquip) {
			conflicts++
		} else {
			t.Fatalf("concurrent MoveItem() unexpected error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent slot claims: successes=%d conflicts=%d, want 1 each", successes, conflicts)
	}
	var occupants int
	if err := pool.QueryRow(ctx,
		"select count(*) from player.character_items where character_id = 9001 and slot_type = $1 and slot_index = 10",
		domainitem.SlotTypeEquipped,
	).Scan(&occupants); err != nil {
		t.Fatalf("count concurrent slot occupants: %v", err)
	}
	if occupants != 1 {
		t.Fatalf("concurrent destination has %d occupants, want exactly 1", occupants)
	}
}

func TestItemRepositoryMovePetEquipment_SharesPetSaveTransaction(t *testing.T) {
	pool, ctx := openDisposablePostgres(t)
	setupItemSlotSchema(t, pool, ctx,
		`create table player.pet_state (id bigint primary key, equipped_item_id bigint not null)`,
		"insert into player.character_items values (7101, 9101, 0, 8, now())",
		"insert into player.pet_state values (9101, 7100)",
	)
	repo := NewItemRepository(&Database{pool: pool, logger: zap.NewNop()})
	moves := []domainitem.SlotMove{{
		ItemID: 7101, SlotType: domainitem.SlotTypePetEquipped, SlotIndex: 1001,
	}}
	saveFailure := errors.New("simulated pet save failure")
	err := repo.MovePetEquipment(ctx, moves, func(txCtx context.Context) error {
		var updated int64
		if err := queryRow(txCtx, pool,
			"update player.pet_state set equipped_item_id = $1 where id = $2 returning equipped_item_id",
			7101, 9101,
		).Scan(&updated); err != nil {
			return err
		}
		return saveFailure
	})
	if !errors.Is(err, saveFailure) {
		t.Fatalf("MovePetEquipment() error = %v, want simulated save failure", err)
	}

	var slotType, slotIndex int
	var equippedItemID int64
	if err := pool.QueryRow(ctx, "select slot_type, slot_index from player.character_items where id = 7101").Scan(&slotType, &slotIndex); err != nil {
		t.Fatalf("read item after shared rollback: %v", err)
	}
	if err := pool.QueryRow(ctx, "select equipped_item_id from player.pet_state where id = 9101").Scan(&equippedItemID); err != nil {
		t.Fatalf("read pet after shared rollback: %v", err)
	}
	if slotType != int(domainitem.SlotTypeBag) || slotIndex != 8 || equippedItemID != 7100 {
		t.Fatalf("shared rollback state: item=(%d,%d), pet item=%d; want bag/8 and 7100", slotType, slotIndex, equippedItemID)
	}

	if err := repo.MovePetEquipment(ctx, moves, func(txCtx context.Context) error {
		var updated int64
		return queryRow(txCtx, pool,
			"update player.pet_state set equipped_item_id = $1 where id = $2 returning equipped_item_id",
			7101, 9101,
		).Scan(&updated)
	}); err != nil {
		t.Fatalf("MovePetEquipment() successful shared transaction error = %v", err)
	}
	if err := pool.QueryRow(ctx, "select slot_type, slot_index from player.character_items where id = 7101").Scan(&slotType, &slotIndex); err != nil {
		t.Fatalf("read item after shared commit: %v", err)
	}
	if err := pool.QueryRow(ctx, "select equipped_item_id from player.pet_state where id = 9101").Scan(&equippedItemID); err != nil {
		t.Fatalf("read pet after shared commit: %v", err)
	}
	if slotType != int(domainitem.SlotTypePetEquipped) || slotIndex != 1001 || equippedItemID != 7101 {
		t.Fatalf("shared commit state: item=(%d,%d), pet item=%d; want pet-equipped/1001 and 7101", slotType, slotIndex, equippedItemID)
	}
}

func TestDatabaseRunInTransaction_CommitRollbackAndNestedCallbacks(t *testing.T) {
	pool, ctx := openDisposablePostgres(t)
	if _, err := pool.Exec(ctx, `create table if not exists public.transaction_context_test (
		id bigint primary key,
		value text not null
	)`); err != nil {
		t.Fatalf("create transaction test table: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "drop table if exists public.transaction_context_test")
	})

	db := &Database{pool: pool, logger: zap.NewNop()}
	id := time.Now().UnixNano()
	sentinel := errors.New("force rollback")
	var callbacks int

	err := db.RunInTransaction(ctx, func(txCtx context.Context) error {
		if !IsInTransaction(txCtx) {
			t.Fatal("callback context is not marked transactional")
		}
		if !AfterCommit(txCtx, func() { callbacks++ }) {
			t.Fatal("expected after-commit callback to be registered")
		}
		if _, err := exec(txCtx, pool, "insert into public.transaction_context_test(id, value) values ($1, 'rollback')", id); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("RunInTransaction() error = %v, want sentinel", err)
	}
	if callbacks != 0 {
		t.Fatalf("rollback executed %d after-commit callbacks, want 0", callbacks)
	}
	var count int
	if err := pool.QueryRow(ctx, "select count(*) from public.transaction_context_test where id = $1", id).Scan(&count); err != nil {
		t.Fatalf("count rolled-back row: %v", err)
	}
	if count != 0 {
		t.Fatalf("rollback left %d rows, want 0", count)
	}

	err = db.RunInTransaction(ctx, func(txCtx context.Context) error {
		if !AfterCommit(txCtx, func() { callbacks++ }) {
			t.Fatal("expected outer callback to be registered")
		}
		return db.RunInTransaction(txCtx, func(nestedCtx context.Context) error {
			if !IsInTransaction(nestedCtx) {
				t.Fatal("nested callback lost transaction context")
			}
			if !AfterCommit(nestedCtx, func() { callbacks++ }) {
				t.Fatal("expected nested callback to reuse outer callback queue")
			}
			_, err := exec(nestedCtx, pool, "insert into public.transaction_context_test(id, value) values ($1, 'commit')", id)
			return err
		})
	})
	if err != nil {
		t.Fatalf("RunInTransaction() commit error = %v", err)
	}
	if callbacks != 2 {
		t.Fatalf("successful nested transaction ran %d callbacks, want 2", callbacks)
	}
	if err := pool.QueryRow(ctx, "select count(*) from public.transaction_context_test where id = $1", id).Scan(&count); err != nil {
		t.Fatalf("count committed row: %v", err)
	}
	if count != 1 {
		t.Fatalf("commit left %d rows, want 1", count)
	}
	if IsInTransaction(ctx) {
		t.Fatal("original context unexpectedly became transactional")
	}
	if AfterCommit(ctx, func() {}) {
		t.Fatal("AfterCommit outside transaction should return false")
	}
}

func TestItemRepositoryMoves_ReuseOuterTransaction(t *testing.T) {
	pool, ctx := openDisposablePostgres(t)
	setupItemSlotSchema(t, pool, ctx,
		`create table player.pet_state (id bigint primary key, equipped_item_id bigint not null)`,
		"insert into player.character_items values (7201, 9201, 0, 4, now()), (7202, 9201, 0, 5, now())",
		"insert into player.pet_state values (9201, 7200)",
	)
	db := &Database{pool: pool, logger: zap.NewNop()}
	repo := NewItemRepository(db)
	sentinel := errors.New("rollback enclosing transaction")

	err := db.RunInTransaction(ctx, func(txCtx context.Context) error {
		if err := repo.MoveItems(txCtx, []domainitem.SlotMove{{
			ItemID: 7201, SlotType: domainitem.SlotTypeBag, SlotIndex: 20,
		}}); err != nil {
			return err
		}
		if err := repo.MovePetEquipment(txCtx, []domainitem.SlotMove{{
			ItemID: 7202, SlotType: domainitem.SlotTypePetEquipped, SlotIndex: 1001,
		}}, func(petCtx context.Context) error {
			_, err := exec(petCtx, pool,
				"update player.pet_state set equipped_item_id = $1 where id = $2",
				7202, 9201,
			)
			return err
		}); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("outer transaction error = %v, want sentinel", err)
	}

	var firstSlotType, firstSlotIndex, secondSlotType, secondSlotIndex int
	if err := pool.QueryRow(ctx,
		"select slot_type, slot_index from player.character_items where id = 7201",
	).Scan(&firstSlotType, &firstSlotIndex); err != nil {
		t.Fatalf("read first item after outer rollback: %v", err)
	}
	if err := pool.QueryRow(ctx,
		"select slot_type, slot_index from player.character_items where id = 7202",
	).Scan(&secondSlotType, &secondSlotIndex); err != nil {
		t.Fatalf("read second item after outer rollback: %v", err)
	}
	var equippedItemID int64
	if err := pool.QueryRow(ctx,
		"select equipped_item_id from player.pet_state where id = 9201",
	).Scan(&equippedItemID); err != nil {
		t.Fatalf("read pet state after outer rollback: %v", err)
	}
	if firstSlotType != int(domainitem.SlotTypeBag) || firstSlotIndex != 4 ||
		secondSlotType != int(domainitem.SlotTypeBag) || secondSlotIndex != 5 ||
		equippedItemID != 7200 {
		t.Fatalf("nested operations escaped outer rollback: item1=(%d,%d), item2=(%d,%d), pet=%d",
			firstSlotType, firstSlotIndex, secondSlotType, secondSlotIndex, equippedItemID)
	}
}

func TestDecoHoleFeatureState_PostgresRollback(t *testing.T) {
	pool, ctx := openDisposablePostgres(t)
	setupItemSlotSchema(t, pool, ctx,
		"create table player.characters (id bigint primary key, mithril bigint not null, bound_silver bigint not null)",
		"insert into player.characters values (9301, 100, 100)",
		"create table player.deco_test_state (cid bigint primary key, state jsonb not null check (state <> '{}'::jsonb))",
		"create function player.upsert_character_feature_state(bigint, text, jsonb) returns boolean language sql as 'insert into player.deco_test_state values ($1, $3) on conflict (cid) do update set state = excluded.state returning true'",
	)
	db := &Database{pool: pool, logger: zap.NewNop()}
	repo := &StatFeatureRepository{db: db}
	err := db.RunInCharacterTransaction(ctx, 9301, func(txCtx context.Context) error {
		if _, err := exec(txCtx, pool, "update player.characters set mithril = 90, bound_silver = 80 where id = 9301"); err != nil {
			return err
		}
		return repo.UpsertCharacterFeatureState(txCtx, &statfeature.CharacterFeatureState{
			CharacterID: 9301, FeatureKey: statfeature.FeatureDecoHole, State: map[string]any{},
		})
	})
	if err == nil {
		t.Fatal("expected database constraint failure")
	}
	var mithril, silver int
	if err := pool.QueryRow(ctx, "select mithril, bound_silver from player.characters where id = 9301").Scan(&mithril, &silver); err != nil {
		t.Fatal(err)
	}
	if mithril != 100 || silver != 100 {
		t.Fatalf("rollback lost balances: %d, %d", mithril, silver)
	}
}

func TestRelicFinancialPostgresRollback(t *testing.T) {
	pool, ctx := openDisposablePostgres(t)

	setupItemSlotSchema(t, pool, ctx,
		"create table player.characters (id bigint primary key, gold bigint not null, pm_exp bigint not null check (pm_exp <= 100))",
		"insert into player.characters values (9302, 1000, 0)",
		"create table player.deco_test_state (cid bigint primary key, state jsonb not null)",
		"create function player.upsert_character_feature_state(bigint, text, jsonb) returns boolean language sql as 'insert into player.deco_test_state values ($1, $3) on conflict (cid) do update set state = excluded.state returning true'",
	)

	db := &Database{pool: pool, logger: zap.NewNop()}
	repo := &StatFeatureRepository{db: db}

	err := db.RunInCharacterTransaction(ctx, 9302, func(txCtx context.Context) error {
		if _, err := exec(txCtx, pool,
			"update player.characters set gold = gold - 188 where id = 9302",
		); err != nil {
			return err
		}

		if err := repo.UpsertCharacterFeatureState(
			txCtx,
			&statfeature.CharacterFeatureState{
				CharacterID: 9302,
				FeatureKey:  statfeature.FeatureDecoHole,
				State:       map[string]any{"activated": true},
			},
		); err != nil {
			return err
		}

		_, err := exec(txCtx, pool,
			"update player.characters set pm_exp = pm_exp + 188 where id = 9302",
		)
		return err
	})

	if err == nil {
		t.Fatal("expected VIP persistence failure")
	}

	var gold, exp, count int

	if err := pool.QueryRow(ctx,
		"select gold, pm_exp from player.characters where id = 9302",
	).Scan(&gold, &exp); err != nil {
		t.Fatal(err)
	}

	if err := pool.QueryRow(ctx,
		"select count(*) from player.deco_test_state",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if gold != 1000 || exp != 0 || count != 0 {
		t.Fatalf(
			"rollback failed: gold=%d exp=%d activations=%d",
			gold, exp, count,
		)
	}
}
