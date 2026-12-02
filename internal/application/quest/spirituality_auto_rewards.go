package quest

import (
	"context"
	"errors"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/predef"
)

// SpiritualityAutoStageReward is a side-effect-free snapshot of one original
// Divine Cultivation stage. Award records are preserved verbatim so item IDs,
// quantities, quality, type and binding-related source fields are not lost.
type SpiritualityAutoStageReward struct {
	QuestID    int                      `json:"questId"`
	Experience int64                    `json:"experience"`
	Money      int64                    `json:"money"`
	MoneyType  int                      `json:"moneyType"`
	Awards     []map[string]interface{} `json:"awards"`
}

// BuildSpiritualityAutoRewardPlanFromLoopState only accepts a fully completed,
// inactive manual cycle and uses the exact quest IDs recorded as each stage
// was completed. It never guesses or re-rolls the ten random stages.
func (s *Service) BuildSpiritualityAutoRewardPlanFromLoopState(ctx context.Context, state *domainquest.LoopState) ([]SpiritualityAutoStageReward, error) {
	if state == nil || state.LoopID != loopDivineCultivationLid || state.Active || state.Ft != 10 || len(state.StageQuestIDs) != 10 {
		return nil, errors.New("a completed manual 10-stage Divine Cultivation cycle is required")
	}
	return s.BuildSpiritualityAutoRewardPlan(ctx, state.CharacterID, state.StageQuestIDs)
}

// BuildSpiritualityAutoRewardPlan reads the original ten quest templates and
// reward rows without granting items, pets, experience or currencies. The
// actual delivery must later pass this immutable plan through the recoverable
// reserve/deliver/confirm flow.
func (s *Service) BuildSpiritualityAutoRewardPlan(ctx context.Context, charID int64, questIDs []int) ([]SpiritualityAutoStageReward, error) {
	if s.gameDataManager == nil || s.charRepo == nil {
		return nil, errors.New("quest reward dependencies are not configured")
	}
	if len(questIDs) != 10 {
		return nil, errors.New("automatic Spirituality requires exactly ten stages")
	}

	loopTpl := s.gameDataManager.GetQuestLoop(loopDivineCultivationLid)
	if loopTpl == nil || int(loopTpl.Num) != 10 {
		return nil, errors.New("Divine Cultivation loop template is missing or is not ten stages")
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char == nil {
		return nil, errors.New("character not found")
	}

	eligible := make(map[int]struct{})
	for _, child := range s.gameDataManager.GetLoopChildren(loopChildPool(loopDivineCultivationLid)) {
		if child != nil {
			eligible[int(child.ID)] = struct{}{}
		}
	}

	plan := make([]SpiritualityAutoStageReward, 0, 10)
	// Manual loop rewards are calculated against the character state at each
	// stage. Simulate the experience/quest counter progression locally so the
	// later stages use the same level and QuestN inputs as manual completion.
	simulated := *char
	for _, questID := range questIDs {
		if _, ok := eligible[questID]; !ok {
			return nil, errors.New("stage quest is not part of Divine Cultivation")
		}

		tpl := s.gameDataManager.GetQuest(questID)
		if tpl == nil {
			return nil, errors.New("Divine Cultivation stage template not found")
		}

		exp := int64(tpl.AwardExpRe)
		money := int64(tpl.MoneyNum)
		switch int(tpl.Type) {
		case predef.QuestTypeClass:
			exp = predef.CalcClassQuestExp(simulated.Level, simulated.QuestN)
			money = predef.CalcClassQuestMoney(simulated.Level, simulated.QuestN)
		case predef.QuestTypeCallboard:
			multiplier := predef.CallboardMultiplier(int(tpl.Color))
			exp = int64(float64(exp) * multiplier)
			money = int64(float64(tpl.MoneyNum) * multiplier)
		}
		if predef.IsSiriusRewardQuest(questID) {
			exp, money = predef.CalcSiriusQuestRewards(simulated.Level)
		}

		// Mirror applyRewards: if a specialized money calculation returns
		// zero, the manual path falls back to the template MoneyNum.
		if money == 0 && tpl.MoneyNum > 0 {
			money = int64(tpl.MoneyNum)
		}

		awards := s.gameDataManager.GetQuestAwards(questID)
		awardRows := make([]map[string]interface{}, 0, len(awards))
		for _, award := range awards {
			if award != nil {
				awardRows = append(awardRows, award.ToDTO())
			}
		}
		plan = append(plan, SpiritualityAutoStageReward{
			QuestID: questID,
			Experience: exp,
			Money: money,
			MoneyType: int(tpl.MoneyType),
			Awards: awardRows,
		})

		if exp > 0 {
			simulated.GainExperience(exp)
		}
		simulated.QuestN++
	}
	return plan, nil
}


// SpiritualityAutoRewardBatch is the immutable combined reward payload for the
// ten manual stages. Awards remain grouped by source quest so the delivery
// layer can preserve each award's type, quality, quantity and binding rules.
type SpiritualityAutoRewardBatch struct {
	Stages       []SpiritualityAutoStageReward `json:"stages"`
	TotalExp     int64                         `json:"totalExp"`
	Currencies   map[int]int64                 `json:"currencies"`
	AwardCount   int                           `json:"awardCount"`
}

// AggregateSpiritualityAutoRewardPlan validates and totals a complete plan
// without granting any reward or mutating character/inventory state.
func AggregateSpiritualityAutoRewardPlan(stages []SpiritualityAutoStageReward) (*SpiritualityAutoRewardBatch, error) {
	if len(stages) != 10 {
		return nil, errors.New("automatic Spirituality reward batch must contain exactly ten stages")
	}

	batch := &SpiritualityAutoRewardBatch{
		Stages: append([]SpiritualityAutoStageReward(nil), stages...),
		Currencies: make(map[int]int64),
	}
	for _, stage := range stages {
		if stage.QuestID <= 0 {
			return nil, errors.New("automatic Spirituality reward batch contains an invalid quest ID")
		}
		if stage.Experience < 0 || stage.Money < 0 {
			return nil, errors.New("automatic Spirituality reward batch contains a negative reward")
		}
		batch.TotalExp += stage.Experience
		batch.Currencies[stage.MoneyType] += stage.Money
		batch.AwardCount += len(stage.Awards)
	}
	return batch, nil
}
