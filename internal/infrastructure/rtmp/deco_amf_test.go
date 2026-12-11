package rtmp

import "testing"

func TestDecoSuitAMFArray(t *testing.T) {
	payload := map[string]interface{}{
		"suitProp": []interface{}{
			map[string]interface{}{
				"t":       float64(1),
				"propVal": float64(500),
			},
			map[string]interface{}{
				"t":       float64(4),
				"propVal": float64(65),
			},
		},
		"actFlag":  true,
		"linkFlag": false,
		"linkProp": "null",
	}

	data, err := encodeAMFResponseBody(payload)
	if err != nil {
		t.Fatal(err)
	}

	if len(data) == 0 {
		t.Fatal("empty AMF response")
	}

	t.Logf("AMF response encoded: %d bytes", len(data))
}
