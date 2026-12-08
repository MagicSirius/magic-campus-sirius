package collision

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
)

type ManifestEntry struct {
	MapID int `json:"map_id"`
	Width int `json:"width"`
	Height int `json:"height"`
	File string `json:"file"`
	Encoding string `json:"encoding"`
}

// LoadRegistry loads a verified export manifest from a supplied filesystem.
// Files are relative to the filesystem root, not the manifest directory.
// No registry is returned if any entry fails validation.
func LoadRegistry(source fs.FS, manifestPath string) (*Registry, error) {
	raw, err := fs.ReadFile(source, manifestPath)
	if err != nil { return nil, err }
	var entries []ManifestEntry
	if err := json.Unmarshal(raw, &entries); err != nil { return nil, err }
	if len(entries) == 0 { return nil, fmt.Errorf("empty collision manifest") }
	masks := make(map[int]*Mask, len(entries))
	for _, e := range entries {
		if e.MapID <= 0 || masks[e.MapID] != nil || !fs.ValidPath(e.File) || e.File == "." || strings.Contains(e.File, "\\") {
			return nil, fmt.Errorf("invalid or duplicate collision entry for map %d", e.MapID)
		}
		if _, err := maskSize(e.Width, e.Height); err != nil { return nil, fmt.Errorf("map %d: %w", e.MapID, err) }
		data, err := fs.ReadFile(source, e.File)
		if err != nil { return nil, fmt.Errorf("map %d: %w", e.MapID, err) }
		var m *Mask
		switch e.Encoding {
		case "raw":
			m, err = NewMask(e.Width, e.Height, data)
		case "zlib":
			m, err = DecodeZlib(e.Width, e.Height, data)
		default:
			return nil, fmt.Errorf("map %d: unsupported encoding %q", e.MapID, e.Encoding)
		}
		if err != nil { return nil, fmt.Errorf("map %d: %w", e.MapID, err) }
		masks[e.MapID] = m
	}
	return NewRegistry(masks)
}
