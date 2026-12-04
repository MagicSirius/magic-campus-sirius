package item

import "fmt"

// WingPrefixPreview copies the current properties and replaces only the four
// base attribute values. The caller supplies server-generated rolls and must
// persist the exact preview only after confirmation.
func WingPrefixPreview(current map[string]interface{}, limits, rolls [4]int) (map[string]interface{}, error) {
	keys := [...]string{"mainPropNum1", "mainPropNum2", "propNum1", "propNum2"}
	for i, roll := range rolls {
		if limits[i] < 0 || roll < 0 || roll > limits[i] || (limits[i] > 0 && roll == 0) {
			return nil, fmt.Errorf("invalid wing attribute roll at index %d", i)
		}
	}
	preview := make(map[string]interface{}, len(current)+4)
	for k, v := range current {
		preview[k] = v
	}
	for i, key := range keys {
		preview[key] = rolls[i]
	}
	return preview, nil
}
