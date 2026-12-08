package collision

import "testing"

func TestRegistry(t *testing.T) {
	m, err := NewMask(2, 1, []byte{1})
	if err != nil {
		t.Fatal(err)
	}
	source := map[int]*Mask{1: m}
	r, err := NewRegistry(source)
	if err != nil {
		t.Fatal(err)
	}
	delete(source, 1)
	for _, c := range []struct {
		id, x, y int
		walkable, known bool
	}{
		{1, 0, 0, true, true},
		{1, 1, 0, false, true},
		{1, 2, 0, false, true},
		{2, 0, 0, false, false},
	} {
		w, k := r.Lookup(c.id, c.x, c.y)
		if w != c.walkable || k != c.known {
			t.Errorf("lookup %+v returned %v, %v", c, w, k)
		}
	}
	if _, err := NewRegistry(map[int]*Mask{0: m}); err == nil {
		t.Fatal("accepted invalid map ID")
	}
	if _, err := NewRegistry(map[int]*Mask{1: nil}); err == nil {
		t.Fatal("accepted nil mask")
	}
}
