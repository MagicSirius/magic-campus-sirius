package item

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type skillBookTestService struct {
	learnedID int
	hasSkill  bool
}

func (s *skillBookTestService) HasSkill(context.Context, int64, int) (bool, error) {
	return s.hasSkill, nil
}

func (s *skillBookTestService) LearnSkill(_ context.Context, charID int64, skillID int) (*domainskill.CharacterSkill, error) {
	s.learnedID = skillID
	return &domainskill.CharacterSkill{CharacterID: charID, SkillID: skillID, Level: 1}, nil
}

func TestSkillBookEffectLearnsMappedCharacterSkill(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	loadSkillBookTestSkills(t, manager,
		map[string]interface{}{"id": 7001, "name": "Bạch Hổ", "use_env": 0, "level": 1},
		map[string]interface{}{"id": 7002, "name": "Hổ", "use_env": 0, "level": 1},
	)
	service := NewService(nil, zap.NewNop())
	service.SetGameDataManager(manager)
	skillService := &skillBookTestService{}
	service.SetSkillService(skillService)

	handler := &skillBookEffectHandler{itemService: service}
	result, err := handler.Apply(context.Background(), nil,
		&domainchar.Character{ID: 55}, nil,
		&models.ItemTemplateTemplate{ID: 9001, Type: 505, Name: "Bí Kíp Bạch Hổ"})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if skillService.learnedID != 7001 {
		t.Fatalf("learned skill = %d, want longest suffix match 7001", skillService.learnedID)
	}
	if len(result.GrantedSkillIDs) != 1 || result.GrantedSkillIDs[0] != 7001 {
		t.Fatalf("granted skill ids = %#v, want [7001]", result.GrantedSkillIDs)
	}
	if !result.ConsumeItem {
		t.Fatal("successful skill book use must consume the book")
	}
	if result.Message != "" {
		t.Fatalf("successful skill book use message = %q, want no chat notice", result.Message)
	}
}

func TestSkillBookEffectPrefersExplicitSkillID(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	loadSkillBookTestSkills(t, manager,
		map[string]interface{}{"id": 7001, "name": "Bạch Hổ", "use_env": 0, "level": 1},
		map[string]interface{}{"id": 7002, "name": "Thanh Long", "use_env": 0, "level": 1},
	)
	service := NewService(nil, zap.NewNop())
	service.SetGameDataManager(manager)
	skillService := &skillBookTestService{}
	service.SetSkillService(skillService)

	handler := &skillBookEffectHandler{itemService: service}
	_, err := handler.Apply(context.Background(), nil,
		&domainchar.Character{ID: 55}, nil,
		&models.ItemTemplateTemplate{ID: 9002, Type: 505, Name: "Livro sem nome correspondente", SkillID: 7002})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if skillService.learnedID != 7002 {
		t.Fatalf("learned skill = %d, want explicit skill_id 7002", skillService.learnedID)
	}
}

func TestSkillBookEffectDoesNotConsumeDuplicateOrUnknownBook(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	loadSkillBookTestSkills(t, manager,
		map[string]interface{}{"id": 7001, "name": "Bạch Hổ", "use_env": 0, "level": 1},
	)
	service := NewService(nil, zap.NewNop())
	service.SetGameDataManager(manager)
	skillService := &skillBookTestService{hasSkill: true}
	service.SetSkillService(skillService)
	handler := &skillBookEffectHandler{itemService: service}

	_, err := handler.Apply(context.Background(), nil,
		&domainchar.Character{ID: 55}, nil,
		&models.ItemTemplateTemplate{ID: 9003, Type: 505, Name: "Bí Kíp Bạch Hổ"})
	if !pkgerrors.Is(err, pkgerrors.ErrAlreadyExists) {
		t.Fatalf("duplicate Apply() error = %v, want ErrAlreadyExists", err)
	}
	if skillService.learnedID != 0 {
		t.Fatalf("duplicate book unexpectedly learned skill %d", skillService.learnedID)
	}

	_, err = handler.Apply(context.Background(), nil,
		&domainchar.Character{ID: 55}, nil,
		&models.ItemTemplateTemplate{ID: 9004, Type: 505, Name: "Livro sem habilidade"})
	if err == nil {
		t.Fatal("unknown skill book must fail instead of silently consuming")
	}
}

func loadSkillBookTestSkills(t *testing.T, manager *gamedata.Manager, rows ...map[string]interface{}) {
	t.Helper()
	raw := make([]json.RawMessage, 0, len(rows))
	for _, row := range rows {
		data, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("marshal skill template: %v", err)
		}
		raw = append(raw, data)
	}
	if err := manager.GetCache().LoadTable(models.TableSkill, raw); err != nil {
		t.Fatalf("load skill templates: %v", err)
	}
}

func TestSkillBookResolverAllowsUseEnvSixClassSkill(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	loadSkillBookTestSkills(t, manager,
		map[string]interface{}{"id": 8101, "name": "Class Skill", "code_name": "class_skill", "use_env": 6, "level": 1},
	)
	service := NewService(nil, zap.NewNop())
	service.SetGameDataManager(manager)
	handler := &skillBookEffectHandler{itemService: service}
	got := handler.resolveSkillID(&models.ItemTemplateTemplate{ID: 8801, Name: "Sách Kỹ Năng - Class Skill"})
	if got != 8101 {
		t.Fatalf("resolveSkillID() = %d, want useEnv=6 skill 8101", got)
	}
}

func TestSkillBookResolverStillExcludesSeparateLearningSystems(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	loadSkillBookTestSkills(t, manager,
		map[string]interface{}{"id": 8102, "name": "Excluded Skill", "code_name": "excluded_skill", "use_env": 3, "level": 1},
	)
	service := NewService(nil, zap.NewNop())
	service.SetGameDataManager(manager)
	handler := &skillBookEffectHandler{itemService: service}
	if got := handler.resolveSkillID(&models.ItemTemplateTemplate{ID: 8802, Name: "Sách Kỹ Năng - Excluded Skill"}); got != 0 {
		t.Fatalf("resolveSkillID() = %d, want excluded skill to remain unavailable", got)
	}
}
