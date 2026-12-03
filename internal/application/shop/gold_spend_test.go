package shop

import (
	"context"
	"testing"

	"mcgame-server/internal/application/activity"
)

type goldSpendPMExpRecorder struct {
	characterID int64
	deltas      []int64
}

func (r *goldSpendPMExpRecorder) ChangePMExp(_ context.Context, characterID int64, delta int64) (*activity.PMExpChange, error) {
	r.characterID = characterID
	r.deltas = append(r.deltas, delta)
	return &activity.PMExpChange{CharacterID: characterID, Delta: delta}, nil
}

func TestGrantGoldSpendPMExpOnlyCountsUnboundGold(t *testing.T) {
	recorder := &goldSpendPMExpRecorder{}
	service := &shopService{pmExpService: recorder}

	service.grantGoldSpendPMExp(context.Background(), 42, 3, 500) // bound gold
	service.grantGoldSpendPMExp(context.Background(), 42, 2, 500) // silver
	service.grantGoldSpendPMExp(context.Background(), 42, 0, 500) // points
	service.grantGoldSpendPMExp(context.Background(), 42, 4, 0)   // no spend
	if len(recorder.deltas) != 0 {
		t.Fatalf("non-gold spending granted VIP exp: %v", recorder.deltas)
	}

	service.grantGoldSpendPMExp(context.Background(), 42, 4, 1688)
	if recorder.characterID != 42 {
		t.Fatalf("characterID = %d, want 42", recorder.characterID)
	}
	if len(recorder.deltas) != 1 || recorder.deltas[0] != 1688 {
		t.Fatalf("VIP exp deltas = %v, want [1688]", recorder.deltas)
	}
}


func TestShopPurchaseBindingByCurrency(t *testing.T) {
	cases := []struct {
		currencyType int
		wantBound    bool
	}{
		{currencyType: 1, wantBound: true},  // bound silver
		{currencyType: 2, wantBound: false}, // ordinary silver
		{currencyType: 3, wantBound: true},  // paper/bound gold
		{currencyType: 4, wantBound: false}, // ordinary gold
	}
	for _, tt := range cases {
		if got := isShopPurchaseBound(tt.currencyType); got != tt.wantBound {
			t.Errorf("isShopPurchaseBound(%d) = %v, want %v", tt.currencyType, got, tt.wantBound)
		}
	}
}
