// Open-sourced by BaoLT

// Gift box effect handler for choose-one pet selection items.
// Handles items (type 508/550) with descriptions indicating player choice,
// building a GiftBoxData with creature choices for client selection UI.
package item

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

var descriptionQualityPattern = regexp.MustCompile(`phẩm chất\s+(\d+(?:[.,]\d+)?)`)

func parseDescriptionQuality(description string) float64 {
	m := descriptionQualityPattern.FindStringSubmatch(description)
	if len(m) < 2 {
		return 0
	}
	s := strings.ReplaceAll(m[1], ",", ".")
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f <= 0 || f > 25 {
		return 0
	}
	return math.Round(f*1000) / 100
}

type giftBoxEffectHandler struct {
	gameData *gamedata.Manager
}

func (h *giftBoxEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil || int(tpl.UseType) != 1 {
		return false
	}
	if int(tpl.Type) != 508 && int(tpl.Type) != 550 {
		return false
	}
	text := normalizePetSummonText(tpl.Name + " " + tpl.Description)
	return strings.Contains(text, " chon nhan ") ||
		strings.Contains(text, " tu chon ") ||
		strings.Contains(text, " 1 trong ") ||
		strings.Contains(text, " mo chon nhan ")
}

func (h *giftBoxEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	result := NewEffectResult()
	result.ConsumeItem = false

	if h.gameData == nil {
		return nil, fmt.Errorf("gamedata manager not available")
	}

	choices, err := buildGiftBoxChoices(tpl.Description, h.gameData.GetAllCreatures(), parseDescriptionQuality(tpl.Description))
	if err != nil {
		return nil, err
	}

	result.GiftBox = &GiftBoxData{
		Choices: choices,
		GetNum:  1,
	}

	return result, nil
}

var giftBoxOneOfPattern = regexp.MustCompile(`1\s+trong\s+(\d+)`)
var giftBoxPetCountPattern = regexp.MustCompile(`chua\s+(\d+)\s+pet`)
var giftBoxLeadingNumberPattern = regexp.MustCompile(`^\d+\s+`)

var giftBoxCreatureNameAliases = map[string]int{
	"kim nguu": 367,
}

func buildGiftBoxChoices(description string, creatures []*models.CreatureTemplate, descriptionQuality float64) ([]*GiftBoxChoice, error) {
	segments := giftBoxChoiceSegments(description)
	choices := make([]*GiftBoxChoice, 0, len(segments))
	seen := make(map[int]struct{})
	for _, segment := range segments {
		if aliasID, ok := giftBoxCreatureNameAliases[segment]; ok {
			for _, creature := range creatures {
				if creature == nil || int(creature.ID) != aliasID {
					continue
				}
				quality := descriptionQuality
				if quality <= 0 {
					quality = creature.GrowBase * 10
				}
				choices = append(choices, &GiftBoxChoice{TableType: 12, ID: aliasID, StackNum: 1, Quality: quality})
				seen[aliasID] = struct{}{}
				break
			}
			continue
		}
		for _, creature := range creatures {
			if creature == nil || creature.ID <= 0 || strings.TrimSpace(creature.Name) == "" {
				continue
			}
			if strings.TrimSpace(normalizePetSummonText(creature.Name)) != segment {
				continue
			}
			id := int(creature.ID)
			if _, exists := seen[id]; exists {
				break
			}
			quality := descriptionQuality
			if quality <= 0 {
				quality = creature.GrowBase * 10
			}
			choices = append(choices, &GiftBoxChoice{TableType: 12, ID: id, StackNum: 1, Quality: quality})
			seen[id] = struct{}{}
			break
		}
	}

	expected := expectedGiftBoxChoiceCount(description)
	if expected > 0 && len(choices) != expected {
		return choices, fmt.Errorf("gift box declares %d pet choices but only %d exact creature templates were found", expected, len(choices))
	}
	if len(choices) == 0 {
		return nil, fmt.Errorf("no exact creature choices found in gift box description")
	}
	return choices, nil
}

func giftBoxChoiceSegments(description string) []string {
	parts := strings.FieldsFunc(description, func(r rune) bool {
		return r == ',' || r == '/' || r == ';' || r == '\n' || r == '(' || r == ')' || r == ':'
	})
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		segment := strings.TrimSpace(normalizePetSummonText(part))
		for _, stop := range []string{" pham chat ", " co the ", " cap do su dung "} {
			if index := strings.Index(segment, stop); index >= 0 {
				segment = segment[:index]
			}
		}
		for _, prefix := range []string{"mo chon nhan ", "chon nhan ", "tu chon ", "chon ", "pet "} {
			segment = strings.TrimSpace(strings.TrimPrefix(segment, prefix))
		}
		for _, marker := range []string{" gom ", " sau ", " trong ", " pet "} {
			if index := strings.LastIndex(segment, marker); index >= 0 {
				segment = segment[index+len(marker):]
			}
		}
		segment = strings.TrimSpace(giftBoxLeadingNumberPattern.ReplaceAllString(segment, ""))
		if index := strings.Index(segment, " bao bao"); index >= 0 {
			segment = segment[:index]
		}
		if segment != "" {
			segments = append(segments, segment)
		}
	}
	return segments
}

func expectedGiftBoxChoiceCount(description string) int {
	normalized := normalizePetSummonText(description)
	if match := giftBoxOneOfPattern.FindStringSubmatch(normalized); len(match) == 2 {
		count, _ := strconv.Atoi(match[1])
		return count
	}
	if strings.Contains(normalized, " tu chon ") && strings.Contains(description, "/") {
		return strings.Count(description, "/") + 1
	}
	if match := giftBoxPetCountPattern.FindStringSubmatch(normalized); len(match) == 2 {
		count, _ := strconv.Atoi(match[1])
		return count
	}
	return 0
}
