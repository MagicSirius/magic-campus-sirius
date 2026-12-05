package cache

import (
	"context"
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
)

type wingSynthesisAtomicDelegate interface {
	CommitWingSynthesis(ctx context.Context, characterID int64, main *domainitem.Item, secondaryItemIDs []int64) error
}

// CommitWingSynthesis flushes pending write-behind changes before committing
// the PostgreSQL transaction, then reconciles every affected item in the
// active-player cache so a later cache flush cannot resurrect consumed wings.
func (r *CachedItemRepository) CommitWingSynthesis(ctx context.Context, characterID int64, main *domainitem.Item, secondaryItemIDs []int64) error {
	if characterID <= 0 || main == nil || main.ID <= 0 || main.CharacterID != characterID || len(secondaryItemIDs) != 4 {
		return fmt.Errorf("invalid wing synthesis request")
	}
	repo, ok := r.delegate.(wingSynthesisAtomicDelegate)
	if !ok {
		return fmt.Errorf("atomic wing synthesis persistence is unavailable")
	}

	r.cache.persistenceMu.Lock()
	defer r.cache.persistenceMu.Unlock()

	data := r.cache.GetPlayer(characterID)
	if data == nil {
		return fmt.Errorf("active player cache required for atomic wing synthesis")
	}
	if err := r.cache.persistPlayerDataLocked(ctx, data); err != nil {
		return err
	}

	// The PostgreSQL adapter re-locks and validates ownership/type/quality for
	// all five rows, then updates the main item and deletes all four materials
	// in one transaction. Do not mutate cache state before it commits.
	if err := repo.CommitWingSynthesis(ctx, characterID, main, secondaryItemIDs); err != nil {
		return err
	}

	data.mu.Lock()
	data.Items[main.ID] = main
	delete(data.dirtyItems, main.ID)
	for _, id := range secondaryItemIDs {
		delete(data.Items, id)
		delete(data.dirtyItems, id)
	}
	data.mu.Unlock()

	if err := r.cache.saveToRedis(ctx, data); err != nil {
		_ = r.cache.deleteFromRedis(ctx, characterID)
	}
	if r.cache.warmLoader != nil {
		_ = r.cache.warmLoader.DeleteFromRedis(ctx, characterID)
	}
	return nil
}
