package quest

import (
	"context"
	"errors"

	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/internal/domain/quest"
)

// SpiritualityAutoStageReward is a side-effect-free snapshot of one original
// Divine Cultivation stage. Award records are preserved verbatim so item IDs,
// quantities, quality, type and binding-related source fields are not lost.
type SpiritualityAutoStageReward struct {
	QuestID       int                            `json:"questId"`
	Experience    int64                          `json:"experience"`
	Money         int64                          `json:"money"`
	MoneyType     int                            `json:"moneyType"`
	Awards        []map[string]interface{}       `json:"awards"`
}

// BuildSpiritualityAutoRewardPlanFromLoopState only accepts a fully completed,
// inactive manual cycle and uses the exact quest IDs recorded as each stage
// was completed. It never guesses or re-rolls the ten random stages.
func (s *Service) BuildSpiritualityAutoRewardPlanFromLoopState(ctx context.Context, state *quest.LoopState) ([]SpiritualityAutoStageReward, error) {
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

	seen := make(map[int]struct{}, len(questIDs))
	plan := make([]SpiritualityAutoStageReward, 0, 10)
	for _, questID := range questIDs {
		if _, ok := eligible[questID]; !ok {
			return nil, errors.New("stage quest is not part of Divine Cultivation")
		}
		if _, duplicate := seen[questID]; duplicate {
			return nil, errors.New("duplicate Divine Cultivation stage quest")
		}
		seen[questID] = struct{}{}

		tpl := s.gameDataManager.GetQuest(questID)
		if tpl == nil {
			return nil, errors.New("Divine Cultivation stage template not found")
		}

		exp := int64(tpl.AwardExpRe)
		money := int64(tpl.MoneyNum)
		if int(tpl.Type) == predef.QuestTypeClass {
			exp = predef.CalcClassQuestExp(char.Level, char.QuestN)
			money = predef.CalcClassQuestMoney(char.Level, char.QuestN)
		}
		if int(tpl.Type) == predef.QuestTypeCallboard {
			multiplier := predef.CallboardMultiplier(int(tpl.Color))
			exp = int64(float64(exp) * multiplier)
			money = int64(float64(tpl.MoneyNum) * multiplier)
		}
		if predef.IsSiriusRewardQuest(questID) {
			exp, money = predef.CalcSiriusQuestRewards(char.Level)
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
	}
	return plan, nil
}

