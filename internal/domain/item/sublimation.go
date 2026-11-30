package item

import (
	"encoding/json"
	"strconv"
)

type SublimationState struct {
	Level   int
	Element int
	AddRate int
}

// ReadSublimationState reads the Flash client's instance flag payload. The flag
// is normally a JSON string, but adapters may already have decoded it.
func ReadSublimationState(properties map[string]interface{}) SublimationState {
	if properties == nil {
		return SublimationState{}
	}
	value, ok := properties["flag"]
	if !ok || value == nil {
		return SublimationState{}
	}

	var fields map[string]interface{}
	switch typed := value.(type) {
	case map[string]interface{}:
		fields = typed
	case string:
		if typed == "" || json.Unmarshal([]byte(typed), &fields) != nil {
			return SublimationState{}
		}
	case []byte:
		if json.Unmarshal(typed, &fields) != nil {
			return SublimationState{}
		}
	default:
		encoded, err := json.Marshal(value)
		if err != nil || json.Unmarshal(encoded, &fields) != nil {
			return SublimationState{}
		}
	}
	if fields == nil {
		return SublimationState{}
	}
	return SublimationState{
		Level:   sublimationInt(fields["sublimeId"]),
		Element: sublimationInt(fields["sublimeElement"]),
		AddRate: sublimationInt(fields["sublimeAdd"]),
	}
}

func sublimationInt(value interface{}) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int32:
		return int(typed)
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case float32:
		return int(typed)
	case json.Number:
		parsed, err := typed.Int64()
		if err == nil {
			return int(parsed)
		}
	case string:
		parsed, err := strconv.Atoi(typed)
		if err == nil {
			return parsed
		}
	}
	return 0
}
