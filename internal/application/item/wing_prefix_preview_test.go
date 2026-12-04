package item

import "testing"

func TestWingPrefixPreview(t *testing.T) {
	current := map[string]interface{}{
		"mainPropNum1": 10, "mainProp1": 2, "upgradeNum": 8,
		"bindMainPropNum1": 12, "flag": "original", "color": 3,
	}
	limits := [4]int{100, 200, 50, 0}
	preview, err := WingPrefixPreview(current, limits, [4]int{80, 150, 30, 0})
	if err != nil {
		t.Fatal(err)
	}
	if current["mainPropNum1"] != 10 || preview["mainPropNum1"] != 80 {
		t.Fatal("preview mutated original or did not apply roll")
	}
	for _, key := range []string{"mainProp1", "upgradeNum", "bindMainPropNum1", "flag", "color"} {
		if preview[key] != current[key] {
			t.Errorf("preview changed %s", key)
		}
	}
	for _, rolls := range [][4]int{{101, 150, 30, 0}, {0, 150, 30, 0}, {80, 150, -1, 0}, {80, 150, 30, 1}} {
		if _, err := WingPrefixPreview(current, limits, rolls); err == nil {
			t.Errorf("accepted invalid rolls %v", rolls)
		}
	}
}
