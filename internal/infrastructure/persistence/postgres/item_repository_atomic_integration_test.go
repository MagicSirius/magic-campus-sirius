package postgres

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func TestItemRepositoryMoveItems_RollsBackAllMovesOnFailure(t *testing.T) {
	dsn := os.Getenv("POSTGRES_INTEGRATION_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_INTEGRATION_TEST_URL is not set; skipping disposable PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to disposable PostgreSQL: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping disposable PostgreSQL: %v", err)
	}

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
		) returns boolean language sql as $$
			with upd as (
				update player.character_items
				set slot_type = p_slot_type, slot_index = p_slot_index, updated_at = p_now
				where id = p_id returning 1
			)
			select exists(select 1 from upd);
		$$`,
		"insert into player.character_items values (7001, 9001, 0, 4, now()), (7002, 9001, 1, 2, now()), (7003, 9001, 0, 5, now()), (7004, 9001, 0, 6, now())",
	}
	for _, statement := range setup {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("prepare isolated player schema: %v", err)
		}
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, "drop schema if exists player cascade")
	})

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

	// A slot occupied by an item outside the move batch must be rejected.
	if err := repo.MoveItem(ctx, 7001, domainitem.SlotTypeBag, 0); !pkgerrors.Is(err, pkgerrors.ErrCannotEquip) {
		t.Fatalf("MoveItem() occupied destination error = %v, want ErrCannotEquip", err)
	}

	// Two concurrent requests for the same free destination must not both win.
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
	dsn := os.Getenv("POSTGRES_INTEGRATION_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_INTEGRATION_TEST_URL is not set; skipping disposable PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to disposable PostgreSQL: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping disposable PostgreSQL: %v", err)
	}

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
		`create table player.pet_state (
			id bigint primary key,
			equipped_item_id bigint not null
		)`,
		`create function player.move_character_item(
			p_id bigint, p_slot_type integer, p_slot_index integer, p_now timestamptz
		) returns boolean language sql as $fn$
			with upd as (
				update player.character_items
				set slot_type = p_slot_type, slot_index = p_slot_index, updated_at = p_now
				where id = p_id returning 1
			)
			select exists(select 1 from upd);
		$fnpackage postgres

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func TestItemRepositoryMoveItems_RollsBackAllMovesOnFailure(t *testing.T) {
	dsn := os.Getenv("POSTGRES_INTEGRATION_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_INTEGRATION_TEST_URL is not set; skipping disposable PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to disposable PostgreSQL: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping disposable PostgreSQL: %v", err)
	}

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
		) returns boolean language sql as $$
			with upd as (
				update player.character_items
				set slot_type = p_slot_type, slot_index = p_slot_index, updated_at = p_now
				where id = p_id returning 1
			)
			select exists(select 1 from upd);
		$$`,
		"insert into player.character_items values (7001, 9001, 0, 4, now()), (7002, 9001, 1, 2, now()), (7003, 9001, 0, 5, now()), (7004, 9001, 0, 6, now())",
	}
	for _, statement := range setup {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("prepare isolated player schema: %v", err)
		}
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, "drop schema if exists player cascade")
	})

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

	// A slot occupied by an item outside the move batch must be rejected.
	if err := repo.MoveItem(ctx, 7001, domainitem.SlotTypeBag, 0); !pkgerrors.Is(err, pkgerrors.ErrCannotEquip) {
		t.Fatalf("MoveItem() occupied destination error = %v, want ErrCannotEquip", err)
	}

	// Two concurrent requests for the same free destination must not both win.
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
	dsn := os.Getenv("POSTGRES_INTEGRATION_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_INTEGRATION_TEST_URL is not set; skipping disposable PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to disposable PostgreSQL: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping disposable PostgreSQL: %v", err)
	}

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
		`create table player.pet_state (
			id bigint primary key,
			equipped_item_id bigint not null
		)`,
		`create function player.move_character_item(
			p_id bigint, p_slot_type integer, p_slot_index integer, p_now timestamptz
		) returns boolean language sql as $fn$
			with upd as (
				update player.character_items
				set slot_type = p_slot_type, slot_index = p_slot_index, updated_at = p_now
				where id = p_id returning 1
			)
			select exists(select 1 from upd);,
		"insert into player.character_items values (7101, 9101, 0, 8, now())",
		"insert into player.pet_state values (9101, 7100)",
	}
	for _, statement := range setup {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("prepare isolated shared transaction schema: %v", err)
		}
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, "drop schema if exists player cascade")
	})

	repo := NewItemRepository(&Database{pool: pool, logger: zap.NewNop()})
	moves := []domainitem.SlotMove{{
		ItemID: 7101, SlotType: domainitem.SlotTypePetEquipped, SlotIndex: 1001,
	}}
	saveFailure := errors.New("simulated pet save failure")
	err = repo.MovePetEquipment(ctx, moves, func(txCtx context.Context) error {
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
