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

var descriptionQualityPattern = regexp.MustCompile(`(?i)(?:phẩm chất|qualidade)\s+(\d+(?:[.,]\d+)?)`)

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

// verifiedPetGiftChoices maps Sirius pet gift packs to exact creature templates
// recovered from data.data_tbl_creature. Quality 1.5 is sent to Flash as q=15.
// Item 1326 is a choose-one pack; the other entries each contain one fixed pet.
var verifiedPetGiftChoices = map[int][]int{
	1178: {455}, 1310: {91}, 1326: {19, 20}, 1398: {447},
	1529: {487}, 1532: {488}, 1625: {87}, 1877: {486},
	2019: {71}, 2084: {721}, 2085: {722}, 2262: {776},
	2516: {876}, 2789: {903}, 2815: {953}, 3254: {1088},
	3312: {1151}, 3402: {1177}, 3624: {1270}, 4190: {1672},
	4840: {728}, 5233: {2071}, 5937: {2145}, 6132: {2221},
}

func verifiedPetGiftBoxChoices(itemID int) ([]*GiftBoxChoice, bool) {
	templateIDs, ok := verifiedPetGiftChoices[itemID]
	if !ok { return nil, false }
	choices := make([]*GiftBoxChoice, 0, len(templateIDs))
	for _, templateID := range templateIDs {
		choices = append(choices, &GiftBoxChoice{TableType: 12, ID: templateID, StackNum: 1, Quality: 15})
	}
	return choices, true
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
	if _, ok := verifiedPetGiftChoices[int(tpl.ID)]; ok { return true }
	text := normalizePetSummonText(tpl.Name + " " + tpl.Description)
	// Random-pool packs are handled by TBL_ITEM_AWARD before this selectable-box handler.
	if strings.Contains(text, "ngau nhien") || strings.Contains(text, "aleatoriamente") || strings.Contains(text, "random") {
		return false
	}
	return isPetChoiceDescription(text)
}

func (h *giftBoxEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	result := NewEffectResult()
	result.ConsumeItem = false

	if choices, ok := verifiedPetGiftBoxChoices(int(tpl.ID)); ok {
		return &ItemEffectResult{ConsumeItem: false, GiftBox: &GiftBoxData{Choices: choices, GetNum: 1}}, nil
	}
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

var giftBoxOneOfPattern = regexp.MustCompile(`1\s+(?:trong|entre)\s+(\d+)`)
var giftBoxMascoteChoicePattern = regexp.MustCompile(`(?:1\s+mascote\s+entre|uma\s+das)\s+(\d+)`)
var giftBoxPetCountPattern = regexp.MustCompile(`chua\s+(\d+)\s+pet`)
var giftBoxLeadingNumberPattern = regexp.MustCompile(`^\d+\s+`)

func isPetChoiceDescription(normalized string) bool {
	petMentioned := strings.Contains(normalized, " pet ") || strings.Contains(normalized, " mascote ") ||
		strings.Contains(normalized, " mascotes ")
	if !petMentioned {
		return false
	}
	return strings.Contains(normalized, " chon nhan ") || strings.Contains(normalized, " tu chon ") ||
		strings.Contains(normalized, " 1 trong ") || strings.Contains(normalized, " mo chon nhan ") ||
		strings.Contains(normalized, " permite escolher ") || strings.Contains(normalized, " pode escolher ") ||
		strings.Contains(normalized, " escolher e receber ") || strings.Contains(normalized, " escolha 1 mascote ")
}

func buildGiftBoxChoices(description string, creatures []*models.CreatureTemplate, descriptionQuality float64) ([]*GiftBoxChoice, error) {
	segments := giftBoxChoiceSegments(description)
	choices := make([]*GiftBoxChoice, 0, len(segments))
	seen := make(map[int]struct{})
	for _, segment := range segments {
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
		for _, stop := range []string{" pham chat ", " qualidade ", " de qualidade ", " co the ", " cap do su dung ", " nivel minimo "} {
			if index := strings.Index(segment, stop); index >= 0 {
				segment = segment[:index]
			}
		}
		for _, prefix := range []string{"ao abrir permite escolher ", "permite escolher e receber ", "permite escolher ", "pode escolher ", "mo chon nhan ", "chon nhan ", "tu chon ", "escolher e receber ", "escolher ", "chon ", "1 mascote ", "mascote ", "pet "} {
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
	if match := giftBoxMascoteChoicePattern.FindStringSubmatch(normalized); len(match) == 2 {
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
