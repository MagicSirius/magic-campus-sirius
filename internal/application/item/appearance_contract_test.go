package item

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestBuildCharacterAppearance_MapsAllFlashCharacterEquipmentSlots(t *testing.T) {
	ctx := context.Background()
	const characterID int64 = 90210

	repo := newItemServiceTestRepo()
	manager := gamedata.NewManager(nil, zap.NewNop())

	templates := make([]json.RawMessage, 0, 30)
	for position := 1; position <= 22; position++ {
		template := models.EquiptTemplateTemplate{
			ID:       int64(10000 + position),
			Position: float64(position),
			Kind:     1,
		}
		switch position {
		case 3:
			template.ResCodeMale = 3303
		case 14:
			template.ResCode = 1414
			template.WavCode = 1415
		case 21:
			template.ResCodeMale = 2121
		case 22:
			template.ResCodeMale = 2222
		}
		templates = append(templates, mustItemJSON(t, template))

		itemID := int64(20000 + position)
		repo.items[itemID] = &domainitem.Item{
			ID:          itemID,
			CharacterID: characterID,
			TemplateID:  int(template.ID),
			ItemType:    domainitem.ItemTypeEquipment,
			SlotType:    domainitem.SlotTypeEquipped,
			SlotIndex:   position - 1,
			StackCount:  1,
		}
	}

	// Pet equipment uses its own storage type and must not be emitted as a
	// character equipment slot in equiptList.
	for position := 50; position <= 57; position++ {
		templateID := 10000 + position
		templates = append(templates, mustItemJSON(t, models.EquiptTemplateTemplate{
			ID:       int64(templateID),
			Position: float64(position),
			Kind:     9,
		}))
		itemID := int64(30000 + position)
		repo.items[itemID] = &domainitem.Item{
			ID:          itemID,
			CharacterID: characterID,
			TemplateID:  templateID,
			ItemType:    domainitem.ItemTypeEquipment,
			SlotType:    domainitem.SlotTypePetEquipped,
			SlotIndex:   position - 50,
			StackCount:  1,
		}
	}

	if err := manager.GetCache().LoadTable(models.TableEquiptTemplate, templates); err != nil {
		t.Fatalf("load equipment templates: %v", err)
	}

	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)

	appearance := service.BuildCharacterAppearance(ctx, characterID, 0)
	if got, want := len(appearance.EquiptList), 22; got != want {
		t.Fatalf("equiptList entries = %d, want %d", got, want)
	}

	for position := 1; position <= 22; position++ {
		key := strconv.Itoa(position)
		dto, ok := appearance.EquiptList[key].(map[string]interface{})
		if !ok {
			t.Fatalf("equiptList[%q] missing or has unexpected type: %#v", key, appearance.EquiptList[key])
		}
		wantID := int64(20000 + position)
		if got := dto["itemId"]; got != wantID {
			t.Errorf("equiptList[%q].itemId = %#v, want %d", key, got, wantID)
		}
	}

	if appearance.WeaponResCode != 3303 {
		t.Errorf("weapon res code = %d, want 3303", appearance.WeaponResCode)
	}
	if !appearance.FlyerEquipped || appearance.FlyerResCode != 1414 || appearance.FlyerFrontResCode != 1415 {
		t.Errorf("flyer appearance = equipped:%v res:%d front:%d, want true/1414/1415",
			appearance.FlyerEquipped, appearance.FlyerResCode, appearance.FlyerFrontResCode)
	}
	if !appearance.DressEquipped || appearance.DressResCode != 2121 {
		t.Errorf("dress appearance = equipped:%v res:%d, want true/2121", appearance.DressEquipped, appearance.DressResCode)
	}
	if appearance.WingResCode != 2222 {
		t.Errorf("wing res code = %d, want 2222", appearance.WingResCode)
	}
}
