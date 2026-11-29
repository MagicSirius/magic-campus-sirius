// Open-sourced by BaoLT

// PostgreSQL implementation of item repository.
// Handles inventory CRUD with slot management and JSON properties.
// Supports bag, equipped, and bank storage types.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type ItemRepository struct {
	db *Database
}

func NewItemRepository(db *Database) *ItemRepository {
	return &ItemRepository{db: db}
}

func (r *ItemRepository) FindByID(ctx context.Context, id int64) (*item.Item, error) {
	it := &item.Item{}
	var propertiesJSON []byte
	err := r.db.pool.QueryRow(ctx, "select * from player.get_character_item_by_id($1)", id).Scan(
		&it.ID, &it.CharacterID, &it.TemplateID, &it.ItemType, &it.SlotType, &it.SlotIndex,
		&it.StackCount, &it.IsBound, &it.Durability, &it.MaxDurability, &it.EnchantLevel,
		&it.StarLevel, &it.ColorCode, &propertiesJSON, &it.CreatedAt, &it.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkgerrors.ErrItemNotFound
		}
		return nil, pkgerrors.Wrap(err, "failed to find item by ID")
	}

	if len(propertiesJSON) > 0 {
		if err := json.Unmarshal(propertiesJSON, &it.Properties); err != nil {
			it.Properties = make(map[string]interface{})
		}
	} else {
		it.Properties = make(map[string]interface{})
	}

	return it, nil
}

func (r *ItemRepository) FindByCharacterID(ctx context.Context, charID int64) ([]*item.Item, error) {
	rows, err := r.db.pool.Query(ctx, "select * from player.get_character_items_by_character($1)", charID)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to find items by character ID")
	}
	defer rows.Close()

	return r.scanItems(rows)
}

func (r *ItemRepository) FindByCharacterAndSlotType(ctx context.Context, charID int64, slotType item.SlotType) ([]*item.Item, error) {
	rows, err := r.db.pool.Query(ctx, "select * from player.get_character_items_by_slot_type($1, $2)", charID, slotType)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to find items by slot type")
	}
	defer rows.Close()

	return r.scanItems(rows)
}

func (r *ItemRepository) FindBySlot(ctx context.Context, charID int64, slotType item.SlotType, slotIndex int) (*item.Item, error) {
	it := &item.Item{}
	var propertiesJSON []byte
	err := r.db.pool.QueryRow(ctx, "select * from player.get_character_item_by_slot($1, $2, $3)", charID, slotType, slotIndex).Scan(
		&it.ID, &it.CharacterID, &it.TemplateID, &it.ItemType, &it.SlotType, &it.SlotIndex,
		&it.StackCount, &it.IsBound, &it.Durability, &it.MaxDurability, &it.EnchantLevel,
		&it.StarLevel, &it.ColorCode, &propertiesJSON, &it.CreatedAt, &it.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkgerrors.ErrItemNotFound
		}
		return nil, pkgerrors.Wrap(err, "failed to find item by slot")
	}

	if len(propertiesJSON) > 0 {
		if err := json.Unmarshal(propertiesJSON, &it.Properties); err != nil {
			it.Properties = make(map[string]interface{})
		}
	} else {
		it.Properties = make(map[string]interface{})
	}

	return it, nil
}

func (r *ItemRepository) FindEquipped(ctx context.Context, charID int64) ([]*item.Item, error) {
	return r.FindByCharacterAndSlotType(ctx, charID, item.SlotTypeEquipped)
}

func (r *ItemRepository) Create(ctx context.Context, it *item.Item) error {
	propertiesJSON, err := json.Marshal(it.Properties)
	if err != nil {
		propertiesJSON = []byte("{}")
	}

	now := time.Now()
	it.CreatedAt = now
	it.UpdatedAt = now

	err = r.db.pool.QueryRow(ctx,
		"select player.create_character_item($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13::jsonb, $14, $15)",
		it.CharacterID, it.TemplateID, it.ItemType, it.SlotType, it.SlotIndex,
		it.StackCount, it.IsBound, it.Durability, it.MaxDurability, it.EnchantLevel,
		it.StarLevel, it.ColorCode, propertiesJSON, it.CreatedAt, it.UpdatedAt,
	).Scan(&it.ID)

	if err != nil {
		return pkgerrors.Wrap(err, "failed to create item")
	}

	return nil
}

func (r *ItemRepository) Update(ctx context.Context, it *item.Item) error {
	propertiesJSON, err := json.Marshal(it.Properties)
	if err != nil {
		propertiesJSON = []byte("{}")
	}

	it.UpdatedAt = time.Now()

	var updated bool
	err = r.db.pool.QueryRow(ctx,
		"select player.update_character_item($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13::jsonb, $14)",
		it.ID,
		it.TemplateID, it.ItemType, it.SlotType, it.SlotIndex,
		it.StackCount, it.IsBound, it.Durability, it.MaxDurability,
		it.EnchantLevel, it.StarLevel, it.ColorCode,
		propertiesJSON, it.UpdatedAt,
	).Scan(&updated)

	if err != nil {
		return pkgerrors.Wrap(err, "failed to update item")
	}

	if !updated {
		return pkgerrors.ErrItemNotFound
	}

	return nil
}

func (r *ItemRepository) Delete(ctx context.Context, id int64) error {
	var deleted bool
	if err := r.db.pool.QueryRow(ctx, "select player.delete_character_item($1)", id).Scan(&deleted); err != nil {
		return pkgerrors.Wrap(err, "failed to delete item")
	}

	if !deleted {
		return pkgerrors.ErrItemNotFound
	}

	return nil
}

func (r *ItemRepository) DeleteByCharacterID(ctx context.Context, charID int64) error {
	_, err := r.db.pool.Exec(ctx, "select player.delete_character_items_by_character($1)", charID)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to delete character items")
	}

	return nil
}

func (r *ItemRepository) MoveItem(ctx context.Context, id int64, slotType item.SlotType, slotIndex int) error {
	return r.MoveItems(ctx, []item.SlotMove{{
		ItemID: id, SlotType: slotType, SlotIndex: slotIndex,
	}})
}

// MoveItems applies multiple slot changes atomically and serializes writes to
// the same character slot. This prevents concurrent requests from placing
// different items into one occupied slot.
func (r *ItemRepository) MoveItems(ctx context.Context, moves []item.SlotMove) error {
	if len(moves) == 0 {
		return nil
	}
	tx, err := r.db.pool.Begin(ctx)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to begin item move transaction")
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := r.moveItemsInTransaction(ctx, tx, moves); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return pkgerrors.Wrap(err, "failed to commit item move transaction")
	}
	return nil
}

// MovePetEquipment commits item movements and the pet record update in the
// same PostgreSQL transaction. PetRepository.Save participates through ctx.
func (r *ItemRepository) MovePetEquipment(ctx context.Context, moves []item.SlotMove, savePet func(context.Context) error) error {
	if len(moves) == 0 || savePet == nil {
		return pkgerrors.ErrSystemError
	}
	tx, err := r.db.pool.Begin(ctx)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to begin pet equipment transaction")
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := r.moveItemsInTransaction(ctx, tx, moves); err != nil {
		return err
	}
	txCtx := contextWithTransaction(ctx, tx)
	if err := savePet(txCtx); err != nil {
		return pkgerrors.Wrap(err, "failed to save pet in equipment transaction")
	}
	if err := tx.Commit(ctx); err != nil {
		return pkgerrors.Wrap(err, "failed to commit pet equipment transaction")
	}
	return nil
}

func (r *ItemRepository) moveItemsInTransaction(ctx context.Context, tx pgx.Tx, moves []item.SlotMove) error {
		type destination struct {
			characterID int64
			slotType    item.SlotType
			slotIndex   int
			key         string
		}
		destinations := make([]destination, 0, len(moves))
		movedIDs := make(map[int64]struct{}, len(moves))
		destinationKeys := make(map[string]struct{}, len(moves))
		var characterID int64
	
		for _, move := range moves {
			if _, exists := movedIDs[move.ItemID]; exists {
				return pkgerrors.ErrCannotEquip
			}
			movedIDs[move.ItemID] = struct{}{}
	
			var itemCharacterID int64
			if err := tx.QueryRow(ctx,
				"select character_id from player.character_items where id = $1 for update",
				move.ItemID,
			).Scan(&itemCharacterID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return pkgerrors.ErrItemNotFound
				}
				return pkgerrors.Wrap(err, "failed to lock item before moving")
			}
			if characterID == 0 {
				characterID = itemCharacterID
			} else if characterID != itemCharacterID {
				return pkgerrors.ErrCannotEquip
			}
	
			key := fmt.Sprintf("%d:%d:%d", itemCharacterID, move.SlotType, move.SlotIndex)
			if _, exists := destinationKeys[key]; exists {
				return pkgerrors.ErrCannotEquip
			}
			destinationKeys[key] = struct{}{}
			destinations = append(destinations, destination{
				characterID: itemCharacterID,
				slotType: move.SlotType,
				slotIndex: move.SlotIndex,
				key: key,
			})
		}
	
		// Acquire advisory locks in a stable order to avoid deadlocks when two
		// concurrent operations target overlapping sets of slots.
		lockKeys := make([]string, 0, len(destinations))
		for _, dst := range destinations {
			lockKeys = append(lockKeys, dst.key)
		}
		sort.Strings(lockKeys)
		for _, key := range lockKeys {
			if _, err := tx.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended($1, 0))", key); err != nil {
				return pkgerrors.Wrap(err, "failed to lock destination item slot")
			}
		}
	
		// A destination may already be occupied only if that occupant is also
		// part of this same atomic batch and is moving elsewhere.
		for _, dst := range destinations {
			var occupantID int64
			err := tx.QueryRow(ctx,
				"select id from player.character_items where character_id = $1 and slot_type = $2 and slot_index = $3 for update",
				dst.characterID, dst.slotType, dst.slotIndex,
			).Scan(&occupantID)
			if err == nil {
				if _, movesAway := movedIDs[occupantID]; !movesAway {
					return pkgerrors.ErrCannotEquip
				}
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return pkgerrors.Wrap(err, "failed to validate destination item slot")
			}
		}
	
		now := time.Now()
		for _, move := range moves {
			var moved bool
			if err := tx.QueryRow(ctx,
				"select player.move_character_item($1, $2, $3, $4)",
				move.ItemID, move.SlotType, move.SlotIndex, now,
			).Scan(&moved); err != nil {
				return pkgerrors.Wrap(err, "failed to move item in transaction")
			}
			if !moved {
				return pkgerrors.ErrItemNotFound
			}
		}
	
	now := time.Now()
	for _, move := range moves {
		var moved bool
		if err := tx.QueryRow(ctx,
			"select player.move_character_item($1, $2, $3, $4)",
			move.ItemID, move.SlotType, move.SlotIndex, now,
		).Scan(&moved); err != nil {
			return pkgerrors.Wrap(err, "failed to move item in transaction")
		}
		if !moved {
			return pkgerrors.ErrItemNotFound
		}
	}
	return nil
}

func (r *ItemRepository) UpdateStack(ctx context.Context, id int64, stackCount int) error {
	var updated bool
	if err := r.db.pool.QueryRow(ctx, "select player.update_character_item_stack($1, $2, $3)", id, stackCount, time.Now()).Scan(&updated); err != nil {
		return pkgerrors.Wrap(err, "failed to update stack")
	}

	if !updated {
		return pkgerrors.ErrItemNotFound
	}

	return nil
}

func (r *ItemRepository) FindFirstEmptySlot(ctx context.Context, charID int64, slotType item.SlotType, maxSlots int) (int, error) {
	rows, err := r.db.pool.Query(ctx, "select * from player.get_character_item_slot_indexes($1, $2)", charID, slotType)
	if err != nil {
		return -1, pkgerrors.Wrap(err, "failed to find occupied slots")
	}
	defer rows.Close()

	occupied := make(map[int]bool)
	for rows.Next() {
		var idx int
		if err := rows.Scan(&idx); err != nil {
			return -1, pkgerrors.Wrap(err, "failed to scan slot index")
		}
		occupied[idx] = true
	}

	for i := 0; i < maxSlots; i++ {
		if !occupied[i] {
			return i, nil
		}
	}

	return -1, pkgerrors.ErrInventoryFull
}

func (r *ItemRepository) CountBySlotType(ctx context.Context, charID int64, slotType item.SlotType) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, "select player.count_character_items_by_slot_type($1, $2)", charID, slotType).Scan(&count)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to count items")
	}

	return count, nil
}

func (r *ItemRepository) scanItems(rows pgx.Rows) ([]*item.Item, error) {
	var items []*item.Item
	for rows.Next() {
		it := &item.Item{}
		var propertiesJSON []byte
		err := rows.Scan(
			&it.ID, &it.CharacterID, &it.TemplateID, &it.ItemType, &it.SlotType, &it.SlotIndex,
			&it.StackCount, &it.IsBound, &it.Durability, &it.MaxDurability, &it.EnchantLevel,
			&it.StarLevel, &it.ColorCode, &propertiesJSON, &it.CreatedAt, &it.UpdatedAt,
		)
		if err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan item row")
		}

		if len(propertiesJSON) > 0 {
			if err := json.Unmarshal(propertiesJSON, &it.Properties); err != nil {
				it.Properties = make(map[string]interface{})
			}
		} else {
			it.Properties = make(map[string]interface{})
		}

		items = append(items, it)
	}

	return items, nil
}
