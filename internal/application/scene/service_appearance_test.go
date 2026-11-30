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
func (s sceneAppearanceProviderStub) ApplyCharacterMakerSetState(ctx context.Context, char *domainchar.Character) {
	char.MakerActive = true
	char.QualityType = 16
}
func (s sceneAppearanceProviderStub) ApplyCharacterStarSetState(ctx context.Context, char *domainchar.Character) {
	char.StarType = 9
}

func TestGetCharacterForClient_IncludesAppearanceForOtherPlayers(t *testing.T) {
	service := NewService(nil, nil, nil, nil, zap.NewNop())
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
		"wp":                "30301",
		"dressResCode":      int64(212101),
		"flyerResCode":      "141401",
		"flyerFrontResCode": "1415",
		"wingResCode":       int(222201),
		"star":              7,
		"makerActive":       true,
		"qualityType":       16,
		"starType":          9,
		"mountResCode":      int64(0),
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

type sceneMountAppearanceStub struct {
	dressID int
	active  bool
	resCode int64
	err     error
}

func (s sceneMountAppearanceStub) ActiveMountDress(context.Context, int64) (int, bool, error) {
	return s.dressID, s.active, s.err
}
func (s sceneMountAppearanceStub) DressResCode(int) int64 { return s.resCode }

func TestGetCharacterForClient_IncludesActiveMountAppearance(t *testing.T) {
	service := NewService(nil, nil, nil, nil, zap.NewNop())
	service.SetMountAppearanceProvider(sceneMountAppearanceStub{
		dressID: 7,
		active:  true,
		resCode: 77007,
	})

	char := domainchar.NewCharacter(uuid.New(), "mounted-player", 1, 0)
	char.ID = 88002
	payload := service.GetCharacterForClient(char)
	if got := payload["mountResCode"]; got != int64(77007) {
		t.Fatalf("scene player mountResCode = %#v, want 77007", got)
	}
}

func TestGetCharacterForClient_UsesNoMountAppearanceWhenNotActive(t *testing.T) {
	service := NewService(nil, nil, nil, nil, zap.NewNop())
	service.SetMountAppearanceProvider(sceneMountAppearanceStub{
		dressID: 7,
		active:  false,
		resCode: 77007,
	})

	char := domainchar.NewCharacter(uuid.New(), "unmounted-player", 1, 0)
	char.ID = 88003
	payload := service.GetCharacterForClient(char)
	if got := payload["mountResCode"]; got != int64(0) {
		t.Fatalf("scene player mountResCode = %#v, want 0", got)
	}
}


func TestGetCharacterForClient_ReflectsRuntimeFlyingState(t *testing.T) {
	service := NewService(nil, nil, nil, nil, zap.NewNop())
	char := domainchar.NewCharacter(uuid.New(), "flying-player", 1, 0)
	char.ID = 88004

	if got := service.GetCharacterForClient(char)["isFlying"]; got != false {
		t.Fatalf("new scene entry isFlying = %#v, want false", got)
	}

	service.setFlyingState(char.ID, true)
	if got := service.GetCharacterForClient(char)["isFlying"]; got != true {
		t.Fatalf("flying scene entry isFlying = %#v, want true", got)
	}

	service.setFlyingState(char.ID, false)
	if got := service.GetCharacterForClient(char)["isFlying"]; got != false {
		t.Fatalf("grounded scene entry isFlying = %#v, want false", got)
	}
}


type flightTransitionCharacterRepo struct {
	char *domainchar.Character
}

func (r flightTransitionCharacterRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (flightTransitionCharacterRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (flightTransitionCharacterRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (flightTransitionCharacterRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (flightTransitionCharacterRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (flightTransitionCharacterRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (flightTransitionCharacterRepo) Delete(context.Context, int64) error { return nil }
func (flightTransitionCharacterRepo) ExistsByName(context.Context, string) (bool, error) {
	return false, nil
}
func (flightTransitionCharacterRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (flightTransitionCharacterRepo) UpdateStats(context.Context, int64, int, int, int) error {
	return nil
}

func TestFlightTransitions_AreIdempotent(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "flight-transition", 1, 0)
	char.ID = 88005
	service := NewService(flightTransitionCharacterRepo{char: char}, nil, nil, nil, zap.NewNop())

	firstTakeoff, err := service.BeginFlying(context.Background(), char.ID)
	if err != nil {
		t.Fatalf("first BeginFlying() error = %v", err)
	}
	if !firstTakeoff.Changed {
		t.Fatal("first BeginFlying() Changed = false, want true")
	}

	duplicateTakeoff, err := service.BeginFlying(context.Background(), char.ID)
	if err != nil {
		t.Fatalf("duplicate BeginFlying() error = %v", err)
	}
	if duplicateTakeoff.Changed {
		t.Fatal("duplicate BeginFlying() Changed = true, want false")
	}

	firstLanding, err := service.StopFlying(context.Background(), char.ID)
	if err != nil {
		t.Fatalf("first StopFlying() error = %v", err)
	}
	if !firstLanding.Changed {
		t.Fatal("first StopFlying() Changed = false, want true")
	}

	duplicateLanding, err := service.StopFlying(context.Background(), char.ID)
	if err != nil {
		t.Fatalf("duplicate StopFlying() error = %v", err)
	}
	if duplicateLanding.Changed {
		t.Fatal("duplicate StopFlying() Changed = true, want false")
	}
}
