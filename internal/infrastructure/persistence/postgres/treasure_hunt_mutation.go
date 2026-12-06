package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/domain/statfeature"
)

// MutateTreasureHuntState serializes feature mutations with the purchase
// transaction by locking the same feature row. It never touches the wallet.
func (r *StatFeatureRepository) MutateTreasureHuntState(ctx context.Context, charID int64, mutate func(*treasurehunt.State) error) (*treasurehunt.State, error) {
	if charID <= 0 || mutate == nil {
		return nil, fmt.Errorf("treasure hunt: invalid mutation")
	}
	tx, err := r.db.pool.Begin(ctx)
	if err != nil { return nil, err }
	defer tx.Rollback(ctx)
	key := statfeature.FeatureSecretTreasureHunt
	if _, err := tx.Exec(ctx, "insert into player.character_stat_features(character_id,feature_key,state) values($1,$2,'{}'::jsonb) on conflict(character_id,feature_key) do nothing", charID, key); err != nil { return nil, err }
	var raw []byte
	if err := tx.QueryRow(ctx, "select state from player.character_stat_features where character_id=$1 and feature_key=$2 for update", charID,key).Scan(&raw); err != nil { return nil, err }
	var stored map[string]interface{}
	if err := json.Unmarshal(raw,&stored); err != nil { return nil, err }
	state, err := treasurehunt.FromMap(stored)
	if err != nil { return nil, err }
	if err := mutate(state); err != nil { return nil, err }
	if err := state.Validate(); err != nil { return nil, err }
	payload, err := json.Marshal(state.ToMap())
	if err != nil { return nil, err }
	tag, err := tx.Exec(ctx, "update player.character_stat_features set state=$3::jsonb, updated_at=$4 where character_id=$1 and feature_key=$2 and state is distinct from $3::jsonb",charID,key,payload,time.Now())
	if err != nil { return nil, err }
	if tag.RowsAffected() > 1 { return nil, fmt.Errorf("treasure hunt: multiple feature rows") }
	if err := tx.Commit(ctx); err != nil { return nil, err }
	return state,nil
}
