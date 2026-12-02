package item

import "testing"

func TestWingPropertyInt(t *testing.T) {
	properties := map[string]interface{}{
		"int": 7,
		"int32": int32(8),
		"int64": int64(9),
		"float32": float32(10),
		"float64": float64(11),
		"string": "12",
		"invalid": "not-a-number",
	}
	cases := map[string]int{
		"int": 7, "int32": 8, "int64": 9, "float32": 10,
		"float64": 11, "string": 12, "invalid": 0, "missing": 0,
	}
	for key, want := range cases {
		if got := wingPropertyInt(properties, key); got != want {
			t.Errorf("wingPropertyInt(%q) = %d, want %d", key, got, want)
		}
	}
	if got := wingPropertyInt(nil, "missing"); got != 0 {
		t.Errorf("wingPropertyInt(nil) = %d, want 0", got)
	}
}

func TestBoolToWingInt(t *testing.T) {
	if boolToWingInt(true) != 1 || boolToWingInt(false) != 0 {
		t.Fatal("boolToWingInt must map true to 1 and false to 0")
	}
}
