package pet

import "testing"

func TestPetGrowthPillMultiplierAcceptsEveryTemplateWithGrowthProperty(t *testing.T) {
	cases := []struct {
		name     string
		itemType int
		propType int
		value    float64
		want     float64
	}{
		{name: "quality pill 0.13", itemType: 507, propType: 3, value: 13, want: 0.13},
		{name: "quality pill 0.25", itemType: 507, propType: 3, value: 25, want: 0.25},
		{name: "quality pill 0.50", itemType: 507, propType: 3, value: 50, want: 0.50},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := petGrowthPillMultiplier(tc.itemType, tc.propType, tc.value)
			if !ok || got != tc.want {
				t.Fatalf("petGrowthPillMultiplier() = (%v, %v), want (%v, true)", got, ok, tc.want)
			}
		})
	}
}

func TestPetGrowthPillMultiplierRejectsNonGrowthPetItems(t *testing.T) {
	cases := []struct {
		name     string
		itemType int
		propType int
		value    float64
	}{
		{name: "not pet function item", itemType: 501, propType: 3, value: 13},
		{name: "different pet function", itemType: 507, propType: 4, value: 13},
		{name: "zero value", itemType: 507, propType: 3, value: 0},
		{name: "negative value", itemType: 507, propType: 3, value: -13},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok := petGrowthPillMultiplier(tc.itemType, tc.propType, tc.value); ok || got != 0 {
				t.Fatalf("petGrowthPillMultiplier() = (%v, %v), want (0, false)", got, ok)
			}
		})
	}
}
