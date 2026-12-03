// Open-sourced by BaoLT

package item

import (
	"context"
	"fmt"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

type skillBookEffectHandler struct {
	itemService *Service
}

func (h *skillBookEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return tpl != nil && int(tpl.Type) == 505
}

func (h *skillBookEffectHandler) Apply(ctx context.Context, _ *UseContext, char *character.Character, _ *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	result := NewEffectResult()
	if tpl == nil || char == nil {
		return nil, pkgerrors.ErrInvalidInput
	}

	// I1 marks the legacy "use only" skill-book variants. Preserve their
	// original behavior; regular skill books must actually teach a TBL_SKILL.
	if int(tpl.I1) > 0 {
		result.Message = fmt.Sprintf("Đã sử dụng %s.", tpl.Name)
		return result, nil
	}
	if h.itemService == nil || h.itemService.skillService == nil || h.itemService.gameDataRec == nil {
		return nil, pkgerrors.ErrSystemError
	}

	skillID := h.resolveSkillID(tpl)
	if skillID <= 0 {
		return nil, fmt.Errorf("skill book %d (%q) has no matching TBL_SKILL", tpl.ID, tpl.Name)
	}

	alreadyLearned, err := h.itemService.skillService.HasSkill(ctx, char.ID, skillID)
	if err != nil {
		return nil, err
	}
	if alreadyLearned {
		return nil, pkgerrors.ErrAlreadyExists
	}

	learned, err := h.itemService.skillService.LearnSkill(ctx, char.ID, skillID)
	if err != nil {
		return nil, err
	}
	if learned == nil {
		return nil, pkgerrors.ErrSystemError
	}

	result.GrantedSkillIDs = append(result.GrantedSkillIDs, learned.SkillID)
	// Learning is confirmed by the skill-state callbacks; do not emit a chat/system notice.
	return result, nil
}

// resolveSkillID follows the Flash client's skillBookBySkillName contract:
// a type-505 item is named with the skill's display name as its suffix.
// Prefer an explicit skill_id when game data provides one, then use the
// longest exact suffix match to avoid partial-name collisions.
func (h *skillBookEffectHandler) resolveSkillID(tpl *models.ItemTemplateTemplate) int {
	if h == nil || h.itemService == nil || h.itemService.gameDataRec == nil || tpl == nil {
		return 0
	}
	if id := int(tpl.SkillID); id > 0 && h.itemService.gameDataRec.GetSkill(id) != nil {
		return id
	}

	itemName := normalizeSkillBookName(tpl.Name)
	bestID, bestLength := 0, 0
	for _, skill := range h.itemService.gameDataRec.GetAllSkills() {
		if skill == nil || skill.Name == "" {
			continue
		}
		// Skill books are used for ordinary character skills. Life, guild,
		// training, and magic-weapon skills have their own learning RPCs.
		switch int(skill.UseEnv) {
		case 3, 4, 5:
			continue
		}
		skillName := normalizeSkillBookName(skill.Name)
		if skillName == "" || len(skillName) <= bestLength {
			continue
		}
		if itemName == skillName || strings.HasSuffix(itemName, skillName) {
			bestID, bestLength = int(skill.ID), len(skillName)
		}
	}
	return bestID
}

func normalizeSkillBookName(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
}
