package postgres

import (
    "context"
    "encoding/json"

    pkgerrors "mcgame-server/pkg/errors"
)

// GetSecretTreasureHuntScoreRank reads the latest finalized score snapshot.
// It never computes or mutates ranking data.
func (r *StatFeatureRepository) GetSecretTreasureHuntScoreRank(ctx context.Context) ([]map[string]interface{}, error) {
    var raw []byte
    if err := r.db.pool.QueryRow(ctx, "select player.get_secret_treasure_hunt_score_rank()").Scan(&raw); err != nil {
        return nil, pkgerrors.Wrap(err, "secret treasure hunt: load score ranking")
    }
    entries := make([]map[string]interface{}, 0)
    if len(raw) == 0 {
        return entries, nil
    }
    if err := json.Unmarshal(raw, &entries); err != nil {
        return nil, pkgerrors.Wrap(err, "secret treasure hunt: decode score ranking")
    }
    if entries == nil {
        entries = make([]map[string]interface{}, 0)
    }
    return entries, nil
}

// GetSecretTreasureHuntSpeedRank reads the latest finalized speed snapshot.
// The time field is expressed in seconds, matching the Flash DataGrid.
func (r *StatFeatureRepository) GetSecretTreasureHuntSpeedRank(ctx context.Context) ([]map[string]interface{}, error) {
    var raw []byte
    if err := r.db.pool.QueryRow(ctx, "select player.get_secret_treasure_hunt_speed_rank()").Scan(&raw); err != nil {
        return nil, pkgerrors.Wrap(err, "secret treasure hunt: load speed ranking")
    }
    entries := make([]map[string]interface{}, 0)
    if len(raw) == 0 {
        return entries, nil
    }
    if err := json.Unmarshal(raw, &entries); err != nil {
        return nil, pkgerrors.Wrap(err, "secret treasure hunt: decode speed ranking")
    }
    if entries == nil {
        entries = make([]map[string]interface{}, 0)
    }
    return entries, nil
}
