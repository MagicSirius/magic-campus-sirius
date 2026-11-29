package item

import "testing"

func TestConfirmedKeyBagTemplateID(t *testing.T) {
	tests := []struct {
		keyTemplateID int
		wantBagID     int
		wantOK        bool
	}{
		{keyTemplateID: 1169, wantBagID: 1178, wantOK: true},
		{keyTemplateID: 1531, wantBagID: 1532, wantOK: true},
		{keyTemplateID: 1878, wantBagID: 1877, wantOK: true},
		{keyTemplateID: 2407, wantBagID: 2262, wantOK: true},
		{keyTemplateID: 1528, wantOK: false},
		{keyTemplateID: 2787, wantOK: false},
		{keyTemplateID: 999999, wantOK: false},
	}

	for _, tt := range tests {
		got, ok := confirmedKeyBagTemplateID(tt.keyTemplateID)
		if got != tt.wantBagID || ok != tt.wantOK {
			t.Errorf("confirmedKeyBagTemplateID(%d) = (%d, %t), want (%d, %t)", tt.keyTemplateID, got, ok, tt.wantBagID, tt.wantOK)
		}
	}
}
