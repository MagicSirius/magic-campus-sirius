package item

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mountAppearanceCharacterRepo struct {
	char *domainchar.Character
}

func (r mountAppearanceCharacterRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (mountAppearanceCharacterRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (mountAppearanceCharacterRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (mountAppearanceCharacterRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (mountAppearanceCharacterRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (mountAppearanceCharacterRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (mountAppearanceCharacterRepo) Delete(context.Context, int64) error { return nil }
func (mountAppearanceCharacterRepo) ExistsByName(context.Context, string) (bool, error) {
	return false, nil
}
func (mountAppearanceCharacterRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (mountAppearanceCharacterRepo) UpdateStats(context.Context, int64, int, int, int) error {
	return nil
}

func TestMountDismountAppearanceUsesCurrentWeaponAndCharacterEffects(t *testing.T) {
	const charID int64 = 77
	repo := newItemServiceTestRepo()
	repo.items[1] = &domainitem.Item{
		ID: 1, CharacterID: charID, TemplateID: 3003,
		ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped,
		SlotIndex: 2, StackCount: 1, StarLevel: 6,
	}
	manager := gamedata.NewManager(nil, zap.NewNop())
	raw, err := json.Marshal(models.EquiptTemplateTemplate{
		ID: 3003, Position: 3, ResCodeMale: 30303,
	})
	if err != nil {
		t.Fatalf("marshal weapon template: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{raw}); err != nil {
		t.Fatalf("load weapon template: %v", err)
	}

	char := &domainchar.Character{ID: charID, Gender: 0, Ee: "5", Ef: true}
	service := NewService(repo, zap.NewNop())
	service.SetCharacterRepository(mountAppearanceCharacterRepo{char: char})
	service.SetGameDataManager(manager)

	wp, ee, ef, star := service.MountDismountAppearance(context.Background(), charID)
	if wp != "30303" || ee != "5" || !ef || star != "6" {
		t.Fatalf("MountDismountAppearance() = %q,%q,%v,%q, want %q,%q,true,%q",
			wp, ee, ef, star, "30303", "5", "6")
	}
}
