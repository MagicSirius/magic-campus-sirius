// Open-sourced by BaoLT

package auth

import "testing"

func TestApplyEquipmentSetPanelStateCopiesFlashFields(t *testing.T) {
	cData := map[string]interface{}{"name": "Sthellyn"}
	cProp := map[string]interface{}{
		"makerActive": true,
		"qualityType": 16,
		"starType":    9,
	}

	applyEquipmentSetPanelState(cData, cProp)

	if cData["makerActive"] != true || cData["qualityType"] != 16 || cData["starType"] != 9 {
		t.Fatalf("equipment set fields not copied into cData: %#v", cData)
	}
	if cData["name"] != "Sthellyn" {
		t.Fatalf("existing cData fields must be preserved: %#v", cData)
	}
}

func TestApplyEquipmentSetPanelStateHandlesMissingProperties(t *testing.T) {
	cData := map[string]interface{}{}
	applyEquipmentSetPanelState(cData, map[string]interface{}{"starType": 8})
	if cData["starType"] != 8 {
		t.Fatalf("starType = %v, want 8", cData["starType"])
	}
	if _, ok := cData["makerActive"]; ok {
		t.Fatalf("missing makerActive should not be fabricated: %#v", cData)
	}
}

func TestApplyEquipmentSetPanelStateHandlesNilMaps(t *testing.T) {
	applyEquipmentSetPanelState(nil, map[string]interface{}{"starType": 8})
	applyEquipmentSetPanelState(map[string]interface{}{}, nil)
}
