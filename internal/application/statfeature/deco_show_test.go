package statfeature

import (
	"testing"

	"go.uber.org/zap"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

func TestDecoShowActivationBonuses(t *testing.T) {
	service := NewService(&testRepository{}, zap.NewNop())

	service.SetGameDataManager(loadTestManager(t,
		map[string][]map[string]interface{}{
			models.TableDecoShow: {
				{
					"id":          1,
					"position":    1,
					"target_type": 3,
					"prop_type1":  1,
					"prop_num1":   500,
				},
				{
					"id":          9,
					"position":    1,
					"target_type": 3,
					"prop_type1":  1,
					"prop_num1":   800,
				},
			},
		},
	))

	for _, id := range []int{1, 9} {
		tpl := service.gameDataManager.GetDecoShow(id)

		if tpl == nil {
			t.Fatalf("Relíquia %d não carregada no catálogo", id)
		}

		t.Logf("Relíquia %d: %+v", id, tpl)
	}

	direct := domainchar.NewEquipmentStatBonuses()
	applyCharacterPropBonus(&direct, 1, 500)
	t.Logf("Aplicação direta de HP: %+v", direct)

	row := map[string]interface{}{
		"activeFlag": `{"r":{},"s":{"1":1,"9":1}}`,
		"did":        1,
		"isShow":     1,
	}

	state := map[string]interface{}{
		"positions": map[string]interface{}{
			"1": row,
		},
	}

	check := func(want int) {
		t.Helper()
		b := domainchar.NewEquipmentStatBonuses()
		service.applyDecoShowBonuses(&b, state)

		if int(b.Flat[domainchar.NormalizeCharacterPropType(1)]) != want {
			t.Fatalf("HP = %v, want %d", b.Flat[domainchar.NormalizeCharacterPropType(1)], want)
		}
	}

	check(1300)

	row["isShow"] = 0
	check(1300)

	row["did"] = 0
	check(1300)

	row["activeFlag"] = `{"r":{},"s":{"1":1,"9":2}}`
	check(500)

	row["activeFlag"] = `{r:{},s:{1:1}}`
	check(500)

	row["activeFlag"] = `{"r":{},"s":{}}`
	check(0)
}
