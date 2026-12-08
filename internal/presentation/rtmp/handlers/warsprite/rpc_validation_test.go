package warsprite

import (
	"math"
	"testing"
)

func TestRPCUpgradeIndexValidation(t *testing.T) {
	for _, v := range []any{1.9, float32(2.5), math.NaN(), math.Inf(1), -1, 0, 9, int64(1<<40), "1.5", nil} {
		if _, err := parseIndex([]any{v}); err == nil {
			t.Errorf("accepted invalid index %v", v)
		}
	}
	for _, v := range []any{1, float64(8), float32(2), int64(3), "4"} {
		if _, err := parseIndex([]any{v}); err != nil {
			t.Errorf("rejected valid index %v: %v", v, err)
		}
	}
}
