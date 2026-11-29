// Open-sourced by BaoLT

// Gift box effect handler for choose-one pet selection items.
// Handles items (type 508/550) with descriptions indicating player choice,
// building a GiftBoxData with creature choices for client selection UI.
package item

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

var descriptionQualityPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(?:phẩm\s+chất|pham\s+chat)(?:\s+cam)?\s+(\d+(?:[.,]\d+)?)`),
	regexp.MustCompile(`(?i)\bpet\s+(\d+(?:[.,]\d+)?)`),
	regexp.MustCompile(`(?i)\bcam\s+(\d+(?:[.,]\d+)?)`),
}

func parseDescriptionQuality(description string) float64 {
	for _, pattern := range descriptionQualityPatterns {
		m := pattern.FindStringSubmatch(description)
		if len(m) < 2 {
			continue
		}
		s := strings.ReplaceAll(m[1], ",", ".")
		f, err := strconv.ParseFloat(s, 64)
		if err == nil && f > 0 && f <= 25 {
			return f
		}
	}
	return 0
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

	text := normalizePetSummonText(tpl.Description)
	descQuality := parseDescriptionQuality(tpl.Description)
	creatures := h.gameData.GetAllCreatures()
	matches, err := matchGiftBoxCreatureNames(text, creatures)
	if err != nil {
		return nil, err
	}

	if err := validateGiftBoxChoiceCount(int(tpl.ID), len(matches)); err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no complete creature choices found in gift box %d description", tpl.ID)
	}

	choices := make([]*GiftBoxChoice, 0, len(matches))
	for _, creature := range matches {
		quality := descQuality
		if quality <= 0 {
			quality = creature.GrowBase
		}
		choices = append(choices, &GiftBoxChoice{
			TableType: 12,
			ID:        int(creature.ID),
			StackNum:  1,
			Quality:   quality,
		})
	}

	result.GiftBox = &GiftBoxData{Choices: choices, GetNum: 1}
	return result, nil
}

var requiredGiftBoxChoiceCounts = map[int]int{
	2841: 3,
	2842: 4,
	3691: 11,
	3847: 7,
	4786: 5,
	4817: 10,
	5266: 5,
	5978: 4,
	6050: 12,
	6081: 9,
	6082: 9,
	6083: 9,
	6084: 9,
	6085: 9,
	6086: 9,
	6087: 9,
	6088: 9,
	6089: 9,
}

func validateGiftBoxChoiceCount(templateID, actual int) error {
	if expected, ok := requiredGiftBoxChoiceCounts[templateID]; ok && actual != expected {
		return fmt.Errorf("gift box %d has %d verified creature choices; expected %d; refusing incomplete selection", templateID, actual, expected)
	}
	return nil
}

type giftBoxCreatureMatch struct {
	creature *models.CreatureTemplate
	start    int
	end      int
	name     string
}

// matchGiftBoxCreatureNames matches complete normalized names, chooses the
// longest name when matches overlap, and preserves their order in the text.
func matchGiftBoxCreatureNames(text string, creatures []*models.CreatureTemplate) ([]*models.CreatureTemplate, error) {
	byName := make(map[string]*models.CreatureTemplate)
	ambiguous := make(map[string]bool)
	for _, creature := range creatures {
		if creature == nil || creature.ID <= 0 || strings.TrimSpace(creature.Name) == "" {
			continue
		}
		name := strings.TrimSpace(normalizePetSummonText(creature.Name))
		if name == "" {
			continue
		}
		if previous, exists := byName[name]; exists && previous.ID != creature.ID {
			previousIsClean := previous.Name == strings.TrimSpace(previous.Name)
			currentIsClean := creature.Name == strings.TrimSpace(creature.Name)
			switch {
			case previousIsClean && !currentIsClean:
				continue
			case !previousIsClean && currentIsClean:
				byName[name] = creature
				delete(ambiguous, name)
				continue
			default:
				ambiguous[name] = true
				continue
			}
		}
		byName[name] = creature
	}

	matches := make([]giftBoxCreatureMatch, 0)
	for name, creature := range byName {
		needle := " " + name + " "
		from := 0
		for from < len(text) {
			relative := strings.Index(text[from:], needle)
			if relative < 0 {
				break
			}
			needleStart := from + relative
			needleEnd := needleStart + len(needle)
			if hasKnownCreatureNameQualifier(name, text[needleEnd:]) {
				from = needleEnd
				continue
			}
			if ambiguous[name] {
				return nil, fmt.Errorf("ambiguous creature name %q in gift box description", name)
			}
			// Exclude the shared boundary spaces from the span. Adjacent options
			// separated by commas normalize to one shared space and must both match.
			matches = append(matches, giftBoxCreatureMatch{
				creature: creature,
				start:    needleStart + 1,
				end:      needleEnd - 1,
				name:     name,
			})
			from = needleStart + 1
		}
	}

	// Longest match wins when two creature names overlap. The start-position
	// tie-break preserves the source description's option order.
	sortGiftBoxMatches(matches)
	selected := make([]*models.CreatureTemplate, 0, len(matches))
	coveredUntil := -1
	seenIDs := make(map[int64]bool)
	for _, match := range matches {
		if match.start < coveredUntil || seenIDs[match.creature.ID] {
			continue
		}
		selected = append(selected, match.creature)
		seenIDs[match.creature.ID] = true
		coveredUntil = match.end
	}
	return selected, nil
}

// Some catalog names are also prefixes of a longer variant label in item
// descriptions. Do not silently treat "Pony Cam" as the catalog creature "Pony".
var creatureNameQualifierSuffixes = map[string]map[string]bool{
	"pony": {"cam": true},
}

func hasKnownCreatureNameQualifier(name, remainingText string) bool {
	first, _, _ := strings.Cut(strings.TrimSpace(remainingText), " ")
	return creatureNameQualifierSuffixes[name][first]
}

func sortGiftBoxMatches(matches []giftBoxCreatureMatch) {
	for i := 1; i < len(matches); i++ {
		for j := i; j > 0; j-- {
			left, right := matches[j-1], matches[j]
			if left.start < right.start || (left.start == right.start && len(left.name) >= len(right.name)) {
				break
			}
			matches[j-1], matches[j] = matches[j], matches[j-1]
		}
	}
}

