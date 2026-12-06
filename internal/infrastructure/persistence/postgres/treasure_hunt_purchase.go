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
func (r *StatFeatureRepository) PurchaseTreasureHuntDice(ctx context.Context, charID int64, dieType, quantity int, grantDiamondExp func(context.Context, int64, int64) error) (*treasurehunt.State, int64, error) {
	if charID <= 0 {
		return nil, 0, fmt.Errorf("treasure hunt: invalid character")
	}
	var next *treasurehunt.State
	var remainingGold int64
	err := r.db.RunInCharacterTransaction(ctx, charID, func(txCtx context.Context) error {
		if grantDiamondExp == nil {
			return fmt.Errorf("treasure hunt: diamond EXP grantor unavailable")
		}
		var gold int64
		if err := queryRow(txCtx, r.db.pool, "select gold from player.character_wallet where character_id=$1 for update", charID).Scan(&gold); err != nil {
			return err
		}
		key := statfeature.FeatureSecretTreasureHunt
		if _, err := exec(txCtx, r.db.pool, "insert into player.character_stat_features(character_id,feature_key,state) values($1,$2,'{}'::jsonb) on conflict(character_id,feature_key) do nothing", charID, key); err != nil {
			return err
		}
		var raw []byte
		if err := queryRow(txCtx, r.db.pool, "select state from player.character_stat_features where character_id=$1 and feature_key=$2 for update", charID, key).Scan(&raw); err != nil {
			return err
		}
		var stored map[string]interface{}
		if err := json.Unmarshal(raw, &stored); err != nil {
			return err
		}
		current, err := treasurehunt.FromMap(stored)
		if err != nil {
			return err
		}
		next, cost, err := treasurehunt.PlanPurchase(current, time.Now(), dieType, quantity, gold)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(next.ToMap())
		if err != nil {
			return err
		}
		tag, err := exec(txCtx, r.db.pool, "update player.character_wallet set gold=gold-$2 where character_id=$1 and gold >= $2", charID, cost)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("treasure hunt: wallet debit failed")
		}
		tag, err = exec(txCtx, r.db.pool, "update player.character_stat_features set state=$3::jsonb, updated_at=now() where character_id=$1 and feature_key=$2", charID, key, payload)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("treasure hunt: state update failed")
		}
		// PM experience is written through the existing PremiumService, using
		// the same transaction context. Failure rolls back wallet and dice.
		if err := grantDiamondExp(txCtx, charID, cost); err != nil {
			return fmt.Errorf("treasure hunt: grant diamond EXP: %w", err)
		}
		remainingGold = gold - cost
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return next, remainingGold, nil
}
