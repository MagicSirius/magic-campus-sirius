package item

import "testing"

func TestCalculateWingSynthesisChance(t *testing.T) {
	tests := []struct {
		name string
		mainTemplate, quality int
		templates, qualities []int
		want int
		wantErr bool
	}{
		{"same model quality zero", 1676, 0, []int{1676,1676,1676,1676}, []int{0,0,0,0}, 100, false},
		{"four different models quality zero", 1676, 0, []int{1677,1678,1677,1678}, []int{0,0,0,0}, 80, false},
		{"one different model quality one", 1676, 1, []int{1676,1676,1677,1676}, []int{1,1,1,1}, 75, false},
		{"all different quality two", 1676, 2, []int{1677,1678,1677,1678}, []int{2,2,2,2}, 30, false},
		{"quality three", 1676, 3, []int{1676,1676,1676,1676}, []int{3,3,3,3}, 30, false},
		{"mixed quality rejected", 1676, 1, []int{1676,1676,1676,1676}, []int{1,1,2,1}, 0, true},
		{"wrong secondary count rejected", 1676, 0, []int{1676,1676,1676}, []int{0,0,0}, 0, true},
		{"quality cap rejected", 1676, 4, []int{1676,1676,1676,1676}, []int{4,4,4,4}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateWingSynthesisChance(tt.mainTemplate, tt.quality, tt.templates, tt.qualities)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("chance = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCalculateWingStarSuccessChance(t *testing.T) {
	tests := []struct {
		name string
		currentStar int
		stoneCount int
		want int
		wantErr bool
	}{
		{"first star with one stone", 0, 1, 20, false},
		{"first star with five stones", 0, 5, 100, false},
		{"third star with five stones", 2, 5, 90, false},
		{"eighth star with five stones", 7, 5, 30, false},
		{"ninth star with three stones", 8, 3, 18, false},
		{"last valid star level", 9, 5, 30, false},
		{"already at cap", 10, 5, 0, true},
		{"negative star level", -1, 5, 0, true},
		{"zero stones", 0, 0, 0, true},
		{"more than five stones", 0, 6, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateWingStarSuccessChance(tt.currentStar, tt.stoneCount)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("chance = %d, want %d", got, tt.want)
			}
		})
	}
}
