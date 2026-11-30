package pet

import "testing"

func TestToDTOExposesGrowRateAddAtRootForLiveClientUpdates(t *testing.T) {
	p := &Pet{
		ID:          101,
		CharacterID: 77,
		GrowRateAdd: 0.13,
		Property:    map[string]interface{}{},
	}

	dto := p.ToDTO()
	data, ok := dto["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("ToDTO data type = %T, want map[string]interface{}", dto["data"])
	}
	if got, ok := data["growRateAdd"].(float64); !ok || got != 0.13 {
		t.Fatalf("root growRateAdd = %#v, want 0.13", data["growRateAdd"])
	}
	property, ok := data["property"].(map[string]interface{})
	if !ok {
		t.Fatalf("ToDTO property type = %T, want map[string]interface{}", data["property"])
	}
	if got, ok := property["growRateAdd"].(float64); !ok || got != 0.13 {
		t.Fatalf("property growRateAdd = %#v, want 0.13", property["growRateAdd"])
	}
}
