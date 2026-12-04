package cache

import (
	"context"
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
)

type wingStarAtomicDelegate interface {
	UpgradeWingStarAtomic(ctx context.Context, characterID, equipmentID, materialID int64, materialTemplateID, materialCount, newStarLevel int) (*domainitem.Item, *domainitem.Item, bool, error)
}

// UpgradeWingStarAtomic keeps the active player's write-behind cache consistent
// with the PostgreSQL transaction that upgrades a wing and consumes its feather
// stack. The cache is flushed before the transaction so older dirty item values
// cannot overwrite the committed result on the next persistence cycle.
func (r *CachedItemRepository) UpgradeWingStarAtomic(ctx context.Context, characterID, equipmentID, materialID int64, materialTemplateID, materialCount, newStarLevel int) (*domainitem.Item, *domainitem.Item, bool, error) {
	repo, ok := r.delegate.(wingStarAtomicDelegate)
	if !ok {
		return nil, nil, false, fmt.Errorf("atomic wing-star persistence is unavailable")
	}

	r.cache.persistenceMu.Lock()
	defer r.cache.persistenceMu.Unlock()

	data := r.cache.GetPlayer(characterID)
	if data == nil {
		return nil, nil, false, fmt.Errorf("active player cache required for atomic wing-star upgrade")
	}
	if err := r.cache.persistPlayerDataLocked(ctx, data); err != nil {
		return nil, nil, false, err
	}

	equipment, material, deleted, err := repo.UpgradeWingStarAtomic(
		ctx, characterID, equipmentID, materialID, materialTemplateID, materialCount, newStarLevel,
	)
	if err != nil {
		return nil, nil, false, err
	}

	data.mu.Lock()
	if equipment != nil {
		data.Items[equipment.ID] = equipment
		delete(data.dirtyItems, equipment.ID)
	}
	if deleted {
		delete(data.Items, materialID)
		delete(data.dirtyItems, materialID)
		data.deletedItems = append(data.deletedItems, materialID)
	} else if material != nil {
		data.Items[material.ID] = material
		delete(data.dirtyItems, material.ID)
	}
	data.mu.Unlock()

	if err := r.cache.saveToRedis(ctx, data); err != nil {
		_ = r.cache.deleteFromRedis(ctx, characterID)
	}
	if r.cache.warmLoader != nil {
		_ = r.cache.warmLoader.DeleteFromRedis(ctx, characterID)
	}

	return equipment, material, deleted, nil
}
