package item

import (
	"testing"

	"mcgame-server/internal/domain/character"
)

func TestGrantBattleMedalPoints(t *testing.T) {
	tests := []struct {
		name       string
		templateID int
		amount     int
	}{
		{name: "gold medal", templateID: 1085, amount: 100},
		{name: "general medal", templateID: 1086, amount: 1000},
		{name: "major medal", templateID: 1453, amount: 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			char := &character.Character{ID: 42, ArenaPoints: 7, ExpBattle: 25}
			result, err := grantBattleMedalPoints(char, tt.templateID)
			if err != nil {
				t.Fatalf("grantBattleMedalPoints() error = %v", err)
			}
			if got, want := char.ExpBattle, int64(25+tt.amount); got != want {
				t.Fatalf("ExpBattle = %d, want %d", got, want)
			}
			if char.ArenaPoints != 7 {
				t.Fatalf("ArenaPoints changed to %d; medal must credit expBattle only", char.ArenaPoints)
			}
			if result == nil || !result.ConsumeItem || !result.RefreshCharacterView {
				t.Fatalf("unexpected effect result: %#v", result)
			}
			if len(result.GrantedCurrencies) != 1 {
				t.Fatalf("GrantedCurrencies length = %d, want 1", len(result.GrantedCurrencies))
			}
			grant := result.GrantedCurrencies[0]
			if grant.ClientKey != "expBattle" || grant.Delta != int64(tt.amount) || grant.Total != float64(25+tt.amount) {
				t.Fatalf("unexpected currency grant: %#v", grant)
			}
		})
	}
}

func TestGrantBattleMedalPointsRejectsUnknownItem(t *testing.T) {
	if _, err := grantBattleMedalPoints(&character.Character{ID: 42}, 999999); err == nil {
		t.Fatal("expected unknown medal item to be rejected")
	}
}
