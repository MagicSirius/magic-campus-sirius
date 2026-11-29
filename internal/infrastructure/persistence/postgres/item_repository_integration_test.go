package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// TestItemRepositoryMoveItem_PostgreSQLIntegration runs only against the
// dedicated disposable PostgreSQL service configured by CI. It intentionally
// does not fall back to the application's Supabase or production URL.
func TestItemRepositoryMoveItem_PostgreSQLIntegration(t *testing.T) {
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

	// The workflow provides a fresh database. The minimal schema below mirrors
	// the exact SQL contract used by ItemRepository.MoveItem without applying
	// or touching any application/production migrations.
	setupStatements := []string{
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
		) returns boolean
		language sql
		as $$
			with upd as (
				update player.character_items
				set slot_type = p_slot_type, slot_index = p_slot_index, updated_at = p_now
				where id = p_id
				returning 1
			)
			select exists(select 1 from upd);
		$$`,
		"insert into player.character_items(id, character_id, slot_type, slot_index, updated_at) values (7001, 9001, 0, 4, now())",
	}
	for _, statement := range setupStatements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("prepare isolated player schema: %v", err)
		}
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, "drop schema if exists player cascade")
	})

	db := &Database{pool: pool, logger: zap.NewNop()}
	repo := NewItemRepository(db)

	if err := repo.MoveItem(ctx, 7001, domainitem.SlotTypeEquipped, 20); err != nil {
		t.Fatalf("MoveItem() error = %v", err)
	}

	var slotType, slotIndex int
	if err := pool.QueryRow(ctx,
		"select slot_type, slot_index from player.character_items where id = $1", 7001,
	).Scan(&slotType, &slotIndex); err != nil {
		t.Fatalf("read moved item after repository call: %v", err)
	}
	if slotType != int(domainitem.SlotTypeEquipped) || slotIndex != 20 {
		t.Fatalf("persisted slot = (%d,%d), want (%d,20)", slotType, slotIndex, domainitem.SlotTypeEquipped)
	}

	if err := repo.MoveItem(ctx, 7999, domainitem.SlotTypeEquipped, 2); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("MoveItem() missing ID error = %v, want ErrItemNotFound", err)
	}
}
