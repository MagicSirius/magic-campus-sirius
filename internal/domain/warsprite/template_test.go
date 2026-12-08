package warsprite

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestPropPairs_SkipsPackedMarkerSlots(t *testing.T) {
	tpl := &models.WarSpriteTemplate{
		PT1: 1, PN1: 100,
		PT2: 5, PN2: 999,
		PT3: 11, PN3: 20,
		PT4: 7, PN4: 888,
		PT5: 13, PN5: 30,
	}
	got := PropPairs(tpl)
	want := [][2]int{{1, 100}, {11, 20}, {13, 30}}
	if len(got) != len(want) {
		t.Fatalf("PropPairs length = %d, want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("PropPairs[%d] = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestAggregateMultiplied_SkipsPackedMarkerSlotsAndKeepsRawMultiplierAlignment(t *testing.T) {
	war := &models.WarSpriteTemplate{
		ID: 1101, PT1: 1, PN1: 100,
		PT2: 5, PN2: 999,
		PT3: 11, PN3: 20,
		PT4: 7, PN4: 888,
		PT5: 13, PN5: 30,
	}
	battle := &models.WarSpriteTemplate{
		ID: 2101,
		PN1: 5000, PN2: 7777, PN3: 10000, PN4: 9999, PN5: 5000,
	}
	templates := map[int]*models.WarSpriteTemplate{1101: war, 2101: battle}
	state := NewState()
	if err := state.Set(KindWarSprite, 1, 1101); err != nil {
		t.Fatal(err)
	}
	if err := state.Set(KindBattleSprite, 1, 2101); err != nil {
		t.Fatal(err)
	}

	got := AggregateMultiplied(state, func(id int) *models.WarSpriteTemplate {
		return templates[id]
	})
	if _, exists := got[5]; exists {
		t.Fatalf("packed marker pT=5 must not become a character property: %#v", got)
	}
	if _, exists := got[7]; exists {
		t.Fatalf("packed marker pT=7 must not become a character property: %#v", got)
	}
	if got[1] != 150 {
		t.Errorf("property 1 = %d, want 150", got[1])
	}
	if got[11] != 40 {
		t.Errorf("property 11 = %d, want 40 (20 + 20*10000/10000)", got[11])
	}
	if got[13] != 45 {
		t.Errorf("property 13 = %d, want 45 (30 + 30*5000/10000)", got[13])
	}
}
