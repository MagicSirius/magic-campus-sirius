package scene

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type sceneAppearanceProviderStub struct {
	appearance appitem.CharacterAppearance
}

func (s sceneAppearanceProviderStub) BuildCharacterAppearance(ctx context.Context, charID int64, gender int) appitem.CharacterAppearance {
	return s.appearance
}

func (s sceneAppearanceProviderStub) ApplyDressStateToAppearance(appearance appitem.CharacterAppearance, gender int, dressInfo string, dressHidden bool) appitem.CharacterAppearance {
	return appearance
}

func (s sceneAppearanceProviderStub) ApplyCharacterElementState(ctx context.Context, char *domainchar.Character) {}

func TestGetCharacterForClient_IncludesAppearanceForOtherPlayers(t *testing.T) {
	service := NewService(nil, nil, nil, zap.NewNop())
	service.SetAppearanceProvider(sceneAppearanceProviderStub{
		appearance: appitem.CharacterAppearance{
			WeaponResCode:     30301,
			DressResCode:      212101,
			DressEquipped:     true,
			FlyerResCode:      141401,
			FlyerFrontResCode: 1415,
			FlyerEquipped:     true,
			WingResCode:       222201,
			Star:              7,
			EquiptList: map[string]interface{}{
				"3":  map[string]interface{}{"itemId": int64(3003)},
				"14": map[string]interface{}{"itemId": int64(3014)},
				"21": map[string]interface{}{"itemId": int64(3021)},
				"22": map[string]interface{}{"itemId": int64(3022)},
			},
		},
	})

	char := domainchar.NewCharacter(uuid.New(), "appearance-sync", 1, 0)
	char.ID = 88001
	payload := service.GetCharacterForClient(char)

	checks := map[string]interface{}{
		"wp":                int64(30301),
		"dressResCode":      int64(212101),
		"flyerResCode":      int64(141401),
		"flyerFrontResCode": int64(1415),
		"wingResCode":       int64(222201),
		"star":              7,
		"mountResCode":      0,
	}
	for key, want := range checks {
		if got := payload[key]; got != want {
			t.Errorf("scene player payload[%q] = %#v, want %#v", key, got, want)
		}
	}

	equipment, ok := payload["equiptList"].(map[string]interface{})
	if !ok {
		t.Fatalf("equiptList type = %T, want map[string]interface{}", payload["equiptList"])
	}
	for _, slot := range []string{"3", "14", "21", "22"} {
		if _, exists := equipment[slot]; !exists {
			t.Errorf("equiptList missing visual equipment slot %q: %#v", slot, equipment)
		}
	}
}
