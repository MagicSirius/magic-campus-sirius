package character

import (
	"testing"

	"github.com/google/uuid"
)

func TestBuildUPPPayload_OmitsClassRankFromGenericRefresh(t *testing.T) {
	char := NewCharacter(uuid.New(), "tester", 1, 0)
	char.ClassRank = 5

	payload := BuildUPPPayload(char)
	if _, ok := payload["cl"]; ok {
		t.Fatalf("generic onUPP payload must omit top-level cl to avoid promotion toast")
	}

	property, ok := payload["property"].(map[string]interface{})
	if !ok {
		t.Fatalf("property type = %T, want map[string]interface{}", payload["property"])
	}
	if property["cl"] != 5 {
		t.Fatalf("property.cl = %v, want 5 so the refreshed character state remains available", property["cl"])
	}
}
