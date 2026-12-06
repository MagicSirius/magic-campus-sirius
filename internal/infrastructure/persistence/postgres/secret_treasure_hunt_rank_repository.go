package postgres

import (
    "context"
    "encoding/json"
    "fmt"
    "github.com/jackc/pgx/v5"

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


// SecretTreasureHuntRewardClaimResult describes an atomic reward claim attempt.
type SecretTreasureHuntRewardClaimResult struct {
    PeriodID int64
    Rank int
    RankingType string
    PackageID int
    Granted bool
    AlreadyClaimed bool
}

// RedeemSecretTreasureHuntReward reserves the unique claim, grants the package
// through grantPackage, and marks the claim granted in one character-locked
// PostgreSQL transaction. Any grant or ledger error rolls the entire transaction
// back, including the pending claim. grantPackage must use repositories that
// honor the transaction context (the standard item repository does).
func (r *StatFeatureRepository) RedeemSecretTreasureHuntReward(
    ctx context.Context,
    characterID int64,
    rankingType string,
    grantPackage func(context.Context, int64, int) error,
) (*SecretTreasureHuntRewardClaimResult, error) {
    if r == nil || r.db == nil || characterID <= 0 || grantPackage == nil {
        return nil, pkgerrors.Wrap(fmt.Errorf("invalid reward claim arguments"), "secret treasure hunt redemption")
    }
    if rankingType != "score" && rankingType != "speed" {
        return nil, pkgerrors.Wrap(fmt.Errorf("invalid ranking type %q", rankingType), "secret treasure hunt redemption")
    }

    result := &SecretTreasureHuntRewardClaimResult{RankingType: rankingType}
    err := r.db.RunInCharacterTransaction(ctx, characterID, func(txCtx context.Context) error {
        var periodID int64
        err := queryRow(txCtx, r.db.pool, `
            select id
              from player.secret_treasure_hunt_periods
             where status = 'finalized' and finalized_at is not null
             order by finalized_at desc, id desc
             limit 1
             for share
        `).Scan(&periodID)
        if err != nil {
            if err == pgx.ErrNoRows {
                return fmt.Errorf("no finalized Secret Treasure Hunt period")
            }
            return pkgerrors.Wrap(err, "load finalized Secret Treasure Hunt period")
        }

        var rank int
        err = queryRow(txCtx, r.db.pool, `
            select rank_position
              from player.secret_treasure_hunt_rankings
             where period_id = $1 and ranking_type = $2 and character_id = $3
        `, periodID, rankingType, characterID).Scan(&rank)
        if err != nil {
            if err == pgx.ErrNoRows {
                return fmt.Errorf("character is not ranked for %s", rankingType)
            }
            return pkgerrors.Wrap(err, "load finalized Secret Treasure Hunt rank")
        }
        if rank < 1 || rank > 10 {
            return fmt.Errorf("rank %d is not eligible for a Secret Treasure Hunt reward", rank)
        }

        packageID, ok := secretTreasureHuntPackageID(rankingType, rank)
        if !ok {
            return fmt.Errorf("rank %d is not eligible for ranking type %s", rank, rankingType)
        }

        var claimID int64
        err = queryRow(txCtx, r.db.pool, `
            insert into player.secret_treasure_hunt_reward_claims
                (period_id, ranking_type, character_id, rank_position, reward_item_id, status)
            values ($1, $2, $3, $4, $5, 'pending')
            on conflict (period_id, ranking_type, character_id) do nothing
            returning id
        `, periodID, rankingType, characterID, rank, packageID).Scan(&claimID)
        if err != nil {
            if err == pgx.ErrNoRows {
                var status string
                if statusErr := queryRow(txCtx, r.db.pool, `
                    select status from player.secret_treasure_hunt_reward_claims
                     where period_id = $1 and ranking_type = $2 and character_id = $3
                     for update
                `, periodID, rankingType, characterID).Scan(&status); statusErr != nil {
                    return pkgerrors.Wrap(statusErr, "load existing Secret Treasure Hunt claim")
                }
                if status == "granted" {
                    result.AlreadyClaimed = true
                    return nil
                }
                return fmt.Errorf("Secret Treasure Hunt reward claim is already pending")
            }
            return pkgerrors.Wrap(err, "reserve Secret Treasure Hunt reward claim")
        }

        if err := grantPackage(txCtx, characterID, packageID); err != nil {
            return pkgerrors.Wrap(err, "grant Secret Treasure Hunt reward package")
        }

        var updated bool
        if err := queryRow(txCtx, r.db.pool, `
            update player.secret_treasure_hunt_reward_claims
               set status = 'granted', granted_at = now()
             where id = $1 and status = 'pending'
            returning true
        `, claimID).Scan(&updated); err != nil {
            return pkgerrors.Wrap(err, "finalize Secret Treasure Hunt reward claim")
        }
        if !updated {
            return fmt.Errorf("Secret Treasure Hunt claim state changed before grant finalization")
        }

        result.PeriodID = periodID
        result.Rank = rank
        result.PackageID = packageID
        result.Granted = true
        return nil
    })
    if err != nil {
        return nil, err
    }
    return result, nil
}


func secretTreasureHuntPackageID(rankingType string, rank int) (int, bool) {
    if rank < 1 || rank > 10 {
        return 0, false
    }
    if rankingType == "score" {
        switch rank {
        case 1: return 5290, true
        case 2: return 5291, true
        case 3: return 5292, true
        default: return 5293, true
        }
    }
    if rankingType == "speed" {
        switch rank {
        case 1: return 5294, true
        case 2: return 5295, true
        case 3: return 5296, true
        default: return 5297, true
        }
    }
    return 0, false
}
