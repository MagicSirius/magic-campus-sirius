package dress

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
)

var decoLegacyKey = regexp.MustCompile(
	`([{,]\s*)([a-zA-Z0-9_]+)\s*:`,
)

func decodeDecoActivation(raw string) (map[string]json.RawMessage, error) {
	flags := make(map[string]json.RawMessage)

	if raw == "" {
		raw = "{}"
	}

	if err := json.Unmarshal([]byte(raw), &flags); err != nil {
		normalized := decoLegacyKey.ReplaceAllString(raw, `${1}"${2}":`)
		flags = make(map[string]json.RawMessage)

		if err := json.Unmarshal([]byte(normalized), &flags); err != nil {
			return nil, fmt.Errorf("invalid deco activation: %w", err)
		}
	}

	if flags == nil {
		flags = make(map[string]json.RawMessage)
	}

	for _, key := range []string{"r", "s"} {
		if len(flags[key]) == 0 {
			flags[key] = json.RawMessage("{}")
		}
	}

	return flags, nil
}

func decoActivatedShows(hole *HolePosition) (map[string]int64, error) {
	flags, err := decodeDecoActivation(hole.ActiveFlag)
	if err != nil {
		return nil, err
	}

	shows := make(map[string]int64)

	if err := json.Unmarshal(flags["s"], &shows); err != nil {
		return nil, err
	}

	if shows == nil {
		shows = make(map[string]int64)
	}

	return shows, nil
}

func activatePermanentDeco(hole *HolePosition, id int64) error {
	flags, err := decodeDecoActivation(hole.ActiveFlag)
	if err != nil {
		return err
	}

	shows, err := decoActivatedShows(hole)
	if err != nil {
		return err
	}

	shows[strconv.FormatInt(id, 10)] = 1

	data, err := json.Marshal(shows)
	if err != nil {
		return err
	}

	flags["s"] = data

	encoded, err := json.Marshal(flags)
	if err != nil {
		return err
	}

	hole.ActiveFlag = string(encoded)
	return nil
}
