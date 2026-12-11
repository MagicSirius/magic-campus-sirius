package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/domain/statfeature"
)

// MutateTreasureHuntCompletion locks character then feature, matching the
// purchase lock order. Inventory grants must use txCtx.
func (r *StatFeatureRepository) MutateTreasureHuntCompletion(ctx context.Context, charID int64, mutate func(context.Context, *treasurehunt.State) error) (*treasurehunt.State, error) {
	if charID <= 0 || mutate == nil || IsInTransaction(ctx) {
		return nil, fmt.Errorf("treasure hunt: invalid completion transaction")
	}
	var state *treasurehunt.State
	err := r.db.RunInCharacterTransaction(ctx, charID, func(txCtx context.Context) error {
		key := statfeature.FeatureSecretTreasureHunt
		var raw []byte
		if err := queryRow(txCtx, r.db.pool, "select state from player.character_stat_features where character_id=$1 and feature_key=$2 for update", charID, key).Scan(&raw); err != nil {
			return err
		}
		var stored map[string]interface{}
		if err := json.Unmarshal(raw, &stored); err != nil {
			return err
		}
		var err error
		state, err = treasurehunt.FromMap(stored)
		if err != nil {
			return err
		}

		previousRoll := state.PendingRoll

		if err := mutate(txCtx, state); err != nil {
			return err
		}

		if err := r.recordTreasureHuntMovement(
			txCtx, charID, previousRoll, state,
		); err != nil {
			return err
		}

		if err := state.Validate(); err != nil {
			return err
		}
		payload, err := json.Marshal(state.ToMap())
		if err != nil {
			return err
		}
		tag, err := exec(txCtx, r.db.pool, "update player.character_stat_features set state=$3::jsonb, updated_at=$4 where character_id=$1 and feature_key=$2", charID, key, payload, time.Now())
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("treasure hunt: missing completion state")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return state, nil
}
