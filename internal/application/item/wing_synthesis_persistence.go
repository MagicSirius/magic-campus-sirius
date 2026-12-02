package item

import (
	"context"
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
)

// wingSynthesisCommitter is implemented by the PostgreSQL item repository.
// Keeping it optional avoids widening the general inventory repository
// contract and breaking unrelated repository adapters and test doubles.
type wingSynthesisCommitter interface {
	CommitWingSynthesis(ctx context.Context, characterID int64, main *domainitem.Item, secondaryItemIDs []int64) error
}

// CommitWingSynthesis persists a previously validated synthesis result using
// one database transaction. Chance calculation and result selection must be
// completed by the caller from verified game rules before invoking this method.
func (s *Service) CommitWingSynthesis(ctx context.Context, characterID int64, main *domainitem.Item, secondaryItemIDs []int64) error {
	committer, ok := s.itemRepo.(wingSynthesisCommitter)
	if !ok {
		return fmt.Errorf("atomic wing synthesis persistence is not supported by this repository")
	}
	return committer.CommitWingSynthesis(ctx, characterID, main, secondaryItemIDs)
}
