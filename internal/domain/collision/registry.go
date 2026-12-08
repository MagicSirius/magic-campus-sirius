package collision

import "fmt"

// Registry holds immutable masks indexed by map ID. Missing masks are
// distinguishable from blocked pixels; callers choose their fallback policy.
type Registry struct {
	masks map[int]*Mask
}

func NewRegistry(masks map[int]*Mask) (*Registry, error) {
	r := &Registry{masks: make(map[int]*Mask, len(masks))}
	for id, mask := range masks {
		if id <= 0 || mask == nil || mask.width <= 0 || mask.height <= 0 || len(mask.data) == 0 {
			return nil, fmt.Errorf("invalid collision mask for map %d", id)
		}
		r.masks[id] = mask
	}
	return r, nil
}

// Lookup returns walkability and whether a mask exists for the map.
func (r *Registry) Lookup(mapID, x, y int) (walkable, known bool) {
	if r == nil {
		return false, false
	}
	m, ok := r.masks[mapID]
	if !ok {
		return false, false
	}
	return m.IsWalkable(x, y), true
}
