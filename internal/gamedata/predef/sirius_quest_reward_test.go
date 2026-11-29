package predef

import "testing"

func TestSiriusRewardQuestLevelBounds(t *testing.T) {
	for id := SiriusRewardQuestFirstID; id <= SiriusRewardQuestLastID; id++ {
		min, max, ok := SiriusRewardLevelBounds(id)
		if !ok || min != 50 || max != 160 {
			t.Fatalf("quest %d bounds = (%d, %d, %v), want (50, 160, true)", id, min, max, ok)
		}
	}
	if _, _, ok := SiriusRewardLevelBounds(5003); ok {
		t.Fatal("quest 5003 must not use Sirius reward bounds")
	}
	if _, _, ok := SiriusRewardLevelBounds(5011); ok {
		t.Fatal("quest 5011 must not use Sirius reward bounds")
	}
}

func TestCalcSiriusQuestRewardsScaleWithLevel(t *testing.T) {
	levels := []int{50, 70, 90, 110, 130, 160}
	var previousExp, previousSilver int64
	for _, level := range levels {
		exp, silver := CalcSiriusQuestRewards(level)
		if exp <= 0 || silver <= 0 {
			t.Fatalf("level %d returned non-positive reward: exp=%d silver=%d", level, exp, silver)
		}
		if exp < previousExp || silver < previousSilver {
			t.Fatalf("rewards must not decrease with level: level=%d exp=%d silver=%d previous=(%d,%d)", level, exp, silver, previousExp, previousSilver)
		}
		previousExp, previousSilver = exp, silver
	}
}

func TestCalcSiriusQuestRewardsClampsLevel(t *testing.T) {
	minExp, minSilver := CalcSiriusQuestRewards(50)
	lowExp, lowSilver := CalcSiriusQuestRewards(1)
	if lowExp != minExp || lowSilver != minSilver {
		t.Fatalf("below-range level should clamp to 50: got (%d,%d), want (%d,%d)", lowExp, lowSilver, minExp, minSilver)
	}

	maxExp, maxSilver := CalcSiriusQuestRewards(160)
	highExp, highSilver := CalcSiriusQuestRewards(999)
	if highExp != maxExp || highSilver != maxSilver {
		t.Fatalf("above-range level should clamp to 160: got (%d,%d), want (%d,%d)", highExp, highSilver, maxExp, maxSilver)
	}
}
