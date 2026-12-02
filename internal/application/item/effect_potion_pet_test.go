package item

import (
	"context"
	"fmt"
	"testing"
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type petExperienceTestService struct {
	pet       *domainpet.Pet
	lastGrant int64
	saved int
}

func (s *petExperienceTestService) ContractPets(context.Context, int64, []int) ([]*domainpet.Pet, error) {
	return nil, nil
}

func (s *petExperienceTestService) ContractPetsWithQuality(context.Context, int64, []int, int) ([]*domainpet.Pet, error) {
	return nil, nil
}

func (s *petExperienceTestService) GetPetDetail(_ context.Context, charID int64, petID int64) (*domainpet.Pet, error) {
	if s.pet == nil || s.pet.CharacterID != charID || s.pet.ID != petID {
		return nil, errors.ErrNotFound
	}
	pet := *s.pet
	return &pet, nil
}

func (s *petExperienceTestService) Save(_ context.Context, pet *domainpet.Pet) error {
	s.saved++
	copy := *pet
	s.pet = &copy
	return nil
}

func (s *petExperienceTestService) GainExperience(_ context.Context, charID int64, petID int64, amount int64) (*domainpet.Pet, bool, error) {
	if s.pet == nil || s.pet.CharacterID != charID || s.pet.ID != petID {
		return nil, false, errors.ErrNotFound
	}
	s.lastGrant = amount
	leveledUp := s.pet.GainExperience(amount)
	pet := *s.pet
	return &pet, leveledUp, nil
}

func TestPetExperiencePotionAppliesCatalogAmountToSelectedPet(t *testing.T) {
	tests := []struct {
		templateID int
		amount     int64
		minLevel   int
	}{
		{templateID: 961, amount: 30000},
		{templateID: 962, amount: 150000},
		{templateID: 964, amount: 300000},
		{templateID: 1139, amount: 300000},
		{templateID: 1173, amount: 3000000},
		{templateID: 1451, amount: 100000000},
		{templateID: 1585, amount: 300000},
		{templateID: 1586, amount: 2000000, minLevel: 30},
		{templateID: 1587, amount: 6400000, minLevel: 40},
		{templateID: 1836, amount: 12500000, minLevel: 50},
		{templateID: 3339, amount: 100000000, minLevel: 80},
	}

	for _, test := range tests {
		t.Run(strconv.Itoa(test.templateID), func(t *testing.T) {
			petService := &petExperienceTestService{
				pet: &domainpet.Pet{ID: 99, CharacterID: 7, Level: test.minLevel},
			}
			service := NewService(nil, zap.NewNop())
			service.SetPetService(petService)
			handler := &potionEffectHandler{itemService: service}

			result, err := handler.Apply(
				context.Background(),
				&UseContext{PetID: 99},
				&domainchar.Character{ID: 7},
				&domainitem.Item{ID: 123},
				&models.ItemTemplateTemplate{ID: int64(test.templateID), Type: 501, UseType: 2},
			)
			if err != nil {
				t.Fatalf("Apply() error = %v", err)
			}
			if petService.lastGrant != test.amount {
				t.Fatalf("experience grant = %d, want %d", petService.lastGrant, test.amount)
			}
			if result == nil || len(result.UpdatedPets) != 1 || result.UpdatedPets[0].ID != 99 {
				t.Fatalf("updated pets = %#v, want selected pet 99", result)
			}
		})
	}
}

func TestPetExperiencePotionRejectsPetBelowRequiredLevelWithoutGrant(t *testing.T) {
	petService := &petExperienceTestService{
		pet: &domainpet.Pet{ID: 99, CharacterID: 7, Level: 29},
	}
	service := NewService(nil, zap.NewNop())
	service.SetPetService(petService)
	handler := &potionEffectHandler{itemService: service}

	_, err := handler.Apply(
		context.Background(),
		&UseContext{PetID: 99},
		&domainchar.Character{ID: 7},
		&domainitem.Item{ID: 123},
		&models.ItemTemplateTemplate{ID: 1586, Type: 501, UseType: 2},
	)
	if !errors.Is(err, errors.ErrCannotUseItem) {
		t.Fatalf("Apply() error = %v, want ErrCannotUseItem", err)
	}
	if petService.lastGrant != 0 {
		t.Fatalf("experience was granted before validating pet level: %d", petService.lastGrant)
	}
}

func TestIsPetExperienceItem(t *testing.T) {
	for _, id := range []int{961, 962, 964, 1139, 1173, 1451, 1585, 1586, 1587, 1836, 3339} {
		if !IsPetExperienceItem(id) {
			t.Errorf("IsPetExperienceItem(%d) = false, want true", id)
		}
	}
	if IsPetExperienceItem(2144) {
		t.Fatal("gift bag template 2144 was incorrectly treated as a pet experience potion")
	}
	if IsPetExperienceItem(1584) {
		t.Fatal("unregistered item 1584 was treated as a pet experience potion")
	}
}

func TestPetLoyaltyPotionsPersistSelectedPetAndUpdateDTO(t *testing.T) {
	for id, amount := range map[int]int{425: 5, 426: 30, 427: 100} {
		t.Run(strconv.Itoa(id), func(t *testing.T) {
			petService := &petExperienceTestService{pet: &domainpet.Pet{ID: 99, CharacterID: 7, Property: map[string]interface{}{"close": 50}}}
			service := NewService(nil, zap.NewNop())
			service.SetPetService(petService)
			handler := &potionEffectHandler{itemService: service}
			result, err := handler.Apply(context.Background(), &UseContext{PetID: 99}, &domainchar.Character{ID: 7}, &domainitem.Item{ID: 123}, &models.ItemTemplateTemplate{ID: int64(id), Type: 501, UseType: 2})
			if err != nil { t.Fatalf("Apply() error = %v", err) }
			want := 50 + amount
			if want > domainpet.MaxPetLoyalty { want = domainpet.MaxPetLoyalty }
			if petService.pet.Loyalty() != want { t.Fatalf("loyalty = %d, want %d", petService.pet.Loyalty(), want) }
			if petService.saved != 1 { t.Fatalf("Save calls = %d, want 1", petService.saved) }
			if result == nil || len(result.UpdatedPets) != 1 {
				t.Fatalf("updated pets missing: %#v", result)
			}
			dto := result.UpdatedPets[0].ToDTO()
			data, ok := dto["data"].(map[string]interface{})
			if !ok { t.Fatalf("pet DTO missing data wrapper: %#v", dto) }
			got := data["close"]
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("updated pet DTO close = %#v (%T), want %d; property=%#v loyalty=%d", got, got, want, result.UpdatedPets[0].Property, result.UpdatedPets[0].Loyalty())
			}
		})
	}
}

func TestPetLoyaltyPotionRejectsAtMaximumWithoutSaving(t *testing.T) {
	petService := &petExperienceTestService{pet: &domainpet.Pet{ID: 99, CharacterID: 7, Property: map[string]interface{}{"close": 100}}}
	service := NewService(nil, zap.NewNop())
	service.SetPetService(petService)
	handler := &potionEffectHandler{itemService: service}
	_, err := handler.Apply(context.Background(), &UseContext{PetID: 99}, &domainchar.Character{ID: 7}, &domainitem.Item{ID: 123}, &models.ItemTemplateTemplate{ID: 425, Type: 501, UseType: 2})
	if !errors.Is(err, errors.ErrCannotUseItem) { t.Fatalf("Apply() error = %v, want ErrCannotUseItem", err) }
	if petService.saved != 0 { t.Fatalf("Save calls = %d, want 0", petService.saved) }
}


func TestAdvancedPetLongevityPillRestoresLifeToMaximumAndPersists(t *testing.T) {
	petService := &petExperienceTestService{pet: &domainpet.Pet{ID: 99, CharacterID: 7, Life: 2500}}
	service := NewService(nil, zap.NewNop())
	service.SetPetService(petService)
	handler := &potionEffectHandler{itemService: service}

	result, err := handler.Apply(context.Background(), &UseContext{PetID: 99}, &domainchar.Character{ID: 7}, &domainitem.Item{ID: 123}, &models.ItemTemplateTemplate{ID: 1534, Type: 501, UseType: 2})
	if err != nil { t.Fatalf("Apply() error = %v", err) }
	if petService.pet.Life != domainpet.MaxLife { t.Fatalf("pet life = %d, want %d", petService.pet.Life, domainpet.MaxLife) }
	if petService.saved != 1 { t.Fatalf("Save calls = %d, want 1", petService.saved) }
	if result == nil || len(result.UpdatedPets) != 1 || result.UpdatedPets[0].Life != domainpet.MaxLife { t.Fatalf("updated pets = %#v", result) }
}

func TestAdvancedPetLongevityPillRejectsPetAtMaximum(t *testing.T) {
	petService := &petExperienceTestService{pet: &domainpet.Pet{ID: 99, CharacterID: 7, Life: domainpet.MaxLife}}
	service := NewService(nil, zap.NewNop())
	service.SetPetService(petService)
	handler := &potionEffectHandler{itemService: service}
	_, err := handler.Apply(context.Background(), &UseContext{PetID: 99}, &domainchar.Character{ID: 7}, &domainitem.Item{ID: 123}, &models.ItemTemplateTemplate{ID: 1534, Type: 501, UseType: 2})
	if !errors.Is(err, errors.ErrCannotUseItem) { t.Fatalf("Apply() error = %v, want ErrCannotUseItem", err) }
	if petService.saved != 0 { t.Fatalf("Save calls = %d, want 0", petService.saved) }
}

func TestPetLongevityPillRestores1000AndPersists(t *testing.T) {
	petService := &petExperienceTestService{pet: &domainpet.Pet{ID: 99, CharacterID: 7, Life: 2500}}
	service := NewService(nil, zap.NewNop())
	service.SetPetService(petService)
	handler := &potionEffectHandler{itemService: service}
	result, err := handler.Apply(context.Background(), &UseContext{PetID: 99}, &domainchar.Character{ID: 7}, &domainitem.Item{ID: 123}, &models.ItemTemplateTemplate{ID: 1533, Type: 501, UseType: 2})
	if err != nil { t.Fatalf("Apply() error = %v", err) }
	if petService.pet.Life != 3500 { t.Fatalf("pet life = %d, want 3500", petService.pet.Life) }
	if petService.saved != 1 { t.Fatalf("Save calls = %d, want 1", petService.saved) }
	if result == nil || len(result.UpdatedPets) != 1 || result.UpdatedPets[0].Life != 3500 { t.Fatalf("updated pets = %#v", result) }
}

func TestPetLongevityPillsAreRecognized(t *testing.T) {
	for _, id := range []int{1533, 1534} {
		if !IsPetLifeItem(id) { t.Fatalf("item %d must be recognized as pet longevity", id) }
	}
}
