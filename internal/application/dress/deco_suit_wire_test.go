package dress

import "testing"

func TestDecoSuitWireProperties(t *testing.T) {
	props := []SuitPropEntry{
		{T: 1, PropVal: 500},
		{T: 4, PropVal: 130},
		{T: 5, PropVal: 130},
		{T: 11, PropVal: 50},
	}

	wire := buildIndexedPropMap(props)

	if len(wire) != len(props) {
		t.Fatalf("invalid property count: %d", len(wire))
	}

	for i, prop := range props {
		row, ok := wire[i].(map[string]interface{})
		if !ok {
			t.Fatalf("invalid property object at %d", i)
		}

		if row["t"] != prop.T {
			t.Fatalf("invalid property type at %d", i)
		}

		if row["propVal"] != prop.PropVal {
			t.Fatalf("invalid property value at %d", i)
		}
	}

	if empty := buildIndexedPropMap(nil); empty == nil {
		t.Fatal("expected empty array, not null")
	}
}
