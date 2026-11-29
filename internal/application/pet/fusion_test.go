package pet

import "testing"

func TestValidatePetFusionIDs(t *testing.T) {
	tests := []struct {
		name        string
		mainID      int64
		materialIDs []int64
		wantErr     bool
	}{
		{name: "single material", mainID: 10, materialIDs: []int64{11}},
		{name: "multiple materials", mainID: 10, materialIDs: []int64{11, 12, 13}},
		{name: "empty materials", mainID: 10, materialIDs: nil, wantErr: true},
		{name: "invalid main id", mainID: 0, materialIDs: []int64{11}, wantErr: true},
		{name: "zero material id", mainID: 10, materialIDs: []int64{0}, wantErr: true},
		{name: "negative material id", mainID: 10, materialIDs: []int64{-11}, wantErr: true},
		{name: "main pet selected as material", mainID: 10, materialIDs: []int64{10}, wantErr: true},
		{name: "duplicate material", mainID: 10, materialIDs: []int64{11, 11}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePetFusionIDs(tt.mainID, tt.materialIDs)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validatePetFusionIDs() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
