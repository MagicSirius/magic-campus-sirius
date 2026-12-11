package dress

import (
	"encoding/json"
	"testing"
)

func TestDecoActivationPreservesRunes(t *testing.T) {
	hole := &HolePosition{
		Hid:        5,
		ActiveFlag: `{r:{0:1,1:1},s:{}}`,
	}
	hole.R[0] = 71
	hole.R[1] = 831

	if err := activatePermanentDeco(hole, 1); err != nil {
		t.Fatal(err)
	}

	if err := activatePermanentDeco(hole, 5); err != nil {
		t.Fatal(err)
	}

	flags, err := decodeDecoActivation(hole.ActiveFlag)
	if err != nil {
		t.Fatal(err)
	}

	var runes map[string]int
	if err := json.Unmarshal(flags["r"], &runes); err != nil {
		t.Fatal(err)
	}

	shows, err := decoActivatedShows(hole)
	if err != nil {
		t.Fatal(err)
	}

	if shows["1"] != 1 || shows["5"] != 1 {
		t.Fatal("activation lost")
	}

	if runes["0"] != 1 || runes["1"] != 1 {
		t.Fatal("rune flags lost")
	}

	if hole.R[0] != 71 || hole.R[1] != 831 || hole.Hid != 5 {
		t.Fatal("existing relic state changed")
	}
}
