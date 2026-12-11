package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/domain/statfeature"
)

// MutateTreasureHuntState serializes feature mutations using the
// canonical character lock and the shared PostgreSQL transaction.
func (r *StatFeatureRepository) MutateTreasureHuntState(
	ctx context.Context,
	charID int64,
	mutate func(*treasurehunt.State) error,
) (*treasurehunt.State, error) {
	if charID <= 0 || mutate == nil {
		return nil, fmt.Errorf("treasure hunt: invalid mutation")
	}

	var state *treasurehunt.State

	err := r.db.RunInCharacterTransaction(
		ctx,
		charID,
		func(txCtx context.Context) error {
			key := statfeature.FeatureSecretTreasureHunt

			_, err := exec(
				txCtx,
				r.db.pool,
				`insert into player.character_stat_features
					(character_id, feature_key, state)
				 values ($1, $2, '{}'::jsonb)
				 on conflict (character_id, feature_key)
				 do nothing`,
				charID,
				key,
			)
			if err != nil {
				return err
			}

			var raw []byte

			err = queryRow(
				txCtx,
				r.db.pool,
				`select state
				 from player.character_stat_features
				 where character_id = $1
				   and feature_key = $2
				 for update`,
				charID,
				key,
			).Scan(&raw)
			if err != nil {
				return err
			}

			var stored map[string]interface{}

			if err := json.Unmarshal(raw, &stored); err != nil {
				return err
			}

			state, err = treasurehunt.FromMap(stored)
			if err != nil {
				return err
			}

			var previousRollID string

			if state.PendingRoll != nil {
				previousRollID = state.PendingRoll.ID
			}

			if err := mutate(state); err != nil {
				return err
			}

			if state.PendingRoll != nil &&
				state.PendingRoll.ID != previousRollID &&
				state.PendingRoll.PeriodKey != "" {

				if err := r.ensureTreasureHuntRun(
					txCtx, charID, state.PendingRoll,
				); err != nil {
					return err
				}
			}

			if err := state.Validate(); err != nil {
				return err
			}

			payload, err := json.Marshal(state.ToMap())
			if err != nil {
				return err
			}

			tag, err := exec(
				txCtx,
				r.db.pool,
				`update player.character_stat_features
				 set state = $3::jsonb, updated_at = $4
				 where character_id = $1
				   and feature_key = $2`,
				charID,
				key,
				payload,
				time.Now(),
			)
			if err != nil {
				return err
			}

			if tag.RowsAffected() != 1 {
				return fmt.Errorf(
					"treasure hunt: missing feature state",
				)
			}

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return state, nil
}
