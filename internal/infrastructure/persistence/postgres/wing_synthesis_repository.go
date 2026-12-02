package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

// CommitWingSynthesis atomically updates the main equipment instance and
// consumes exactly four secondary equipment instances. All rows are locked
// before validation; any error rolls the entire operation back.
func (r *ItemRepository) CommitWingSynthesis(ctx context.Context, characterID int64, main *domainitem.Item, secondaryItemIDs []int64) error {
	if characterID <= 0 || main == nil || main.ID <= 0 || main.CharacterID != characterID || len(secondaryItemIDs) != 4 {
		return pkgerrors.ErrInvalidInput
	}
	seen := map[int64]struct{}{main.ID: {}}
	for _, id := range secondaryItemIDs {
		if id <= 0 {
			return pkgerrors.ErrInvalidInput
		}
		if _, exists := seen[id]; exists {
			return pkgerrors.ErrCannotEquip
		}
		seen[id] = struct{}{}
	}

	tx, err := r.db.pool.Begin(ctx)
	if err != nil {
		return pkgerrors.Wrap(err, "begin wing synthesis transaction")
	}
	defer func() { _ = tx.Rollback(ctx) }()

	type lockedItem struct {
		id int64
		characterID int64
		itemType int
		slotType int
		colorCode int
	}
	ids := append([]int64{main.ID}, secondaryItemIDs...)
	locked := make(map[int64]lockedItem, len(ids))
	for _, id := range ids {
		var row lockedItem
		row.id = id
		err := tx.QueryRow(ctx,
			"select id, character_id, item_type, slot_type, color_code from player.character_items where id = $1 for update",
			id,
		).Scan(&row.id, &row.characterID, &row.itemType, &row.slotType, &row.colorCode)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return pkgerrors.ErrItemNotFound
			}
			return pkgerrors.Wrap(err, "lock wing synthesis item")
		}
		if row.characterID != characterID {
			return pkgerrors.ErrItemNotOwned
		}
		if row.itemType != int(domainitem.ItemTypeEquipment) {
			return pkgerrors.ErrCannotEquip
		}
		locked[id] = row
	}

	mainRow := locked[main.ID]
	if mainRow.colorCode != main.ColorCode {
		return fmt.Errorf("wing synthesis main item changed during request")
	}
	for _, id := range secondaryItemIDs {
		if locked[id].colorCode != mainRow.colorCode {
			return fmt.Errorf("wing synthesis requires matching quality")
		}
	}

	propertiesJSON, err := json.Marshal(main.Properties)
	if err != nil {
		return pkgerrors.Wrap(err, "encode synthesized wing properties")
	}
	now := time.Now()
	var updated bool
	err = tx.QueryRow(ctx,
		"select player.update_character_item($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13::jsonb, $14)",
		main.ID, main.TemplateID, main.ItemType, main.SlotType, main.SlotIndex,
		main.StackCount, main.IsBound, main.Durability, main.MaxDurability,
		main.EnchantLevel, main.StarLevel, main.ColorCode, propertiesJSON, now,
	).Scan(&updated)
	if err != nil {
		return pkgerrors.Wrap(err, "update main wing in synthesis transaction")
	}
	if !updated {
		return pkgerrors.ErrItemNotFound
	}

	for _, id := range secondaryItemIDs {
		var deleted bool
		if err := tx.QueryRow(ctx, "select player.delete_character_item($1)", id).Scan(&deleted); err != nil {
			return pkgerrors.Wrap(err, "consume secondary wing in synthesis transaction")
		}
		if !deleted {
			return pkgerrors.ErrItemNotFound
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return pkgerrors.Wrap(err, "commit wing synthesis transaction")
	}
	return nil
}
