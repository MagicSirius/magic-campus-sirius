package postgres

import (
    "context"
    "encoding/json"
    "fmt"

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


// SecretTreasureHuntRewardEligibility is a read-only view of a character's
// entitlement in the latest finalized event period.
type SecretTreasureHuntRewardEligibility struct {
    Eligible    bool   `json:"eligible"`
    Claimed     bool   `json:"claimed"`
    ClaimStatus string `json:"claim_status,omitempty"`
    Reason      string `json:"reason"`
    PeriodID    int64  `json:"period_id,omitempty"`
    Rank        int    `json:"rank,omitempty"`
    RankingType string `json:"ranking_type,omitempty"`
    PackageID   int    `json:"package_id,omitempty"`
}

// GetSecretTreasureHuntRewardEligibility checks one ranking category.
// It never creates a claim reservation or grants an item.
func (r *StatFeatureRepository) GetSecretTreasureHuntRewardEligibility(ctx context.Context, characterID int64, rankingType string) (*SecretTreasureHuntRewardEligibility, error) {
    if characterID <= 0 {
        return nil, pkgerrors.Wrap(fmt.Errorf("invalid character id"), "secret treasure hunt eligibility")
    }
    if rankingType != "score" && rankingType != "speed" {
        return nil, pkgerrors.Wrap(fmt.Errorf("invalid ranking type %q", rankingType), "secret treasure hunt eligibility")
    }
    var raw []byte
    if err := r.db.pool.QueryRow(ctx,
        "select player.get_secret_treasure_hunt_reward_eligibility($1, $2)",
        characterID, rankingType,
    ).Scan(&raw); err != nil {
        return nil, pkgerrors.Wrap(err, "secret treasure hunt: check reward eligibility")
    }
    result := &SecretTreasureHuntRewardEligibility{}
    if err := json.Unmarshal(raw, result); err != nil {
        return nil, pkgerrors.Wrap(err, "secret treasure hunt: decode reward eligibility")
    }
    return result, nil
}
