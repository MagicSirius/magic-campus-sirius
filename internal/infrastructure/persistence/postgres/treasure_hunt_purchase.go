package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/domain/statfeature"
)

// PurchaseTreasureHuntDice debits unbound Gold and persists the dice balance
// in one transaction. Not exposed to RTMP until wallet/session integration
// and activity eligibility checks are completed.
func (r *StatFeatureRepository) PurchaseTreasureHuntDice(ctx context.Context, charID int64, dieType, quantity int) (*treasurehunt.State, int64, error) {
	if charID <= 0 {
		return nil, 0, fmt.Errorf("treasure hunt: invalid character")
	}
	tx, err := r.db.pool.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)
	var gold int64
	if err := tx.QueryRow(ctx, "select gold from player.character_wallet where character_id=$1 for update", charID).Scan(&gold); err != nil {
		return nil, 0, err
	}
	key := statfeature.FeatureSecretTreasureHunt
	if _, err := tx.Exec(ctx, "insert into player.character_stat_features(character_id,feature_key,state) values($1,$2,'{}'::jsonb) on conflict(character_id,feature_key) do nothing", charID, key); err != nil {
		return nil, 0, err
	}
	var raw []byte
	if err := tx.QueryRow(ctx, "select state from player.character_stat_features where character_id=$1 and feature_key=$2 for update", charID, key).Scan(&raw); err != nil {
		return nil, 0, err
	}
	var stored map[string]interface{}
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, 0, err
	}
	current, err := treasurehunt.FromMap(stored)
	if err != nil {
		return nil, 0, err
	}
	next, cost, err := treasurehunt.PlanPurchase(current, time.Now(), dieType, quantity, gold)
	if err != nil {
		return nil, 0, err
	}
	payload, err := json.Marshal(next.ToMap())
	if err != nil {
		return nil, 0, err
	}
	tag, err := tx.Exec(ctx, "update player.character_wallet set gold=gold-$2 where character_id=$1 and gold >= $2", charID, cost)
	if err != nil {
		return nil, 0, err
	}
	if tag.RowsAffected() != 1 {
		return nil, 0, fmt.Errorf("treasure hunt: wallet debit failed")
	}
	tag, err = tx.Exec(ctx, "update player.character_stat_features set state=$3::jsonb, updated_at=now() where character_id=$1 and feature_key=$2", charID, key, payload)
	if err != nil {
		return nil, 0, err
	}
	if tag.RowsAffected() != 1 {
		return nil, 0, fmt.Errorf("treasure hunt: state update failed")
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	return next, gold-cost, nil
}
