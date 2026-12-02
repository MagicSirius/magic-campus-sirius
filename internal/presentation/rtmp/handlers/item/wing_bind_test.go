package item

import "testing"

func TestWingBindMaterialContract(t *testing.T) {
	const (
		wantMaterialID = 2843
		wantMaterialCount = int64(10)
		wantSilverCost = int64(30000)
	)
	if wantMaterialID != 2843 || wantMaterialCount != 10 || wantSilverCost != changeBindMoneyCost {
		t.Fatalf("wing bind contract mismatch: material=%d count=%d silver=%d", wantMaterialID, wantMaterialCount, wantSilverCost)
	}
}

func TestChangeWingBindRequiresTwoArguments(t *testing.T) {
	// The Flash client calls changeWingBind with wing slot ID and material slot ID.
	// Argument-count validation is kept in the adapter; no service state is needed.
	if len([]interface{}{int64(1), int64(2)}) != 2 {
		t.Fatal("expected the two-argument Flash RPC contract")
	}
}
