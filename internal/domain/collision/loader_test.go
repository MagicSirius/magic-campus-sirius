package collision

import (
	"testing"
	"testing/fstest"
)

func TestLoadRegistry(t *testing.T) {
	source := fstest.MapFS{
		"manifest.json": {Data: []byte(`[{"map_id":1,"width":2,"height":1,"file":"map.bin","encoding":"raw"}]`)},
		"map.bin": {Data: []byte{1}},
	}
	r, err := LoadRegistry(source, "manifest.json")
	if err != nil { t.Fatal(err) }
	if w,k := r.Lookup(1,0,0); !w || !k { t.Fatal("expected walkable pixel") }
	if w,k := r.Lookup(1,1,0); w || !k { t.Fatal("expected blocked pixel") }
	for _, invalid := range []string{
		`[]`,
		`[{"map_id":1,"width":2,"height":1,"file":"missing.bin","encoding":"raw"}]`,
		`[{"map_id":1,"width":2,"height":1,"file":"../map.bin","encoding":"raw"}]`,
		`[{"map_id":1,"width":2,"height":1,"file":"map.bin","encoding":"unknown"}]`,
		`[{"map_id":1,"width":9,"height":1,"file":"map.bin","encoding":"raw"}]`,
		`[{"map_id":1,"width":2,"height":1,"file":"map.bin","encoding":"raw"},{"map_id":1,"width":2,"height":1,"file":"map.bin","encoding":"raw"}]`,
	} {
		source["manifest.json"] = &fstest.MapFile{Data: []byte(invalid)}
		if r, err := LoadRegistry(source,"manifest.json"); err == nil || r != nil {
			t.Errorf("accepted invalid manifest %s",invalid)
		}
	}
}
