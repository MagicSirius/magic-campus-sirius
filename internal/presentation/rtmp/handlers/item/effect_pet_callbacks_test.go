// Open-sourced by BaoLT

package item

import (
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
)

type callbackCall struct {
	method string
	args   []interface{}
}

type handlerCallbackRecorder struct {
	calls []callbackCall
}

func (r *handlerCallbackRecorder) SendCallback(method string, args ...interface{}) error {
	copied := make([]interface{}, len(args))
	copy(copied, args)
	r.calls = append(r.calls, callbackCall{method: method, args: copied})
	return nil
}

func hasPetUpdate(recorder *handlerCallbackRecorder, petID float64, key string) bool {
	for _, call := range recorder.calls {
		if call.method == "onUpdatePet" && len(call.args) == 3 && call.args[0] == petID && call.args[1] == key {
			return true
		}
	}
	return false
}

func TestSendUpdatedPetCallbacks_RefreshesPetFieldsWithoutOnAddPet(t *testing.T) {
	pets := []*domainpet.Pet{{ID: 42, Life: 7500, Level: 25, Experience: 12345}}
	recorder := &handlerCallbackRecorder{}

	sendUpdatedPetCallbacks(recorder, pets)

	for _, key := range []string{"life", "level", "exp", "attLastPoint", "currentHp", "currentMp", "hpMax", "mpMax"} {
		if !hasPetUpdate(recorder, float64(42), key) {
			t.Fatalf("expected onUpdatePet callback for pet 42 field %q", key)
		}
	}
	refreshFound := false
	for _, call := range recorder.calls {
		if call.method == "onRefreshPetProp" {
			refreshFound = true
			if len(call.args) != 1 {
				t.Fatalf("onRefreshPetProp args = %#v, want one payload", call.args)
			}
			payload, ok := call.args[0].(map[string]interface{})
			if !ok || payload["id"] != int64(42) {
				t.Fatalf("onRefreshPetProp payload = %#v, want pet id 42", call.args[0])
			}
			if _, ok := payload["s"]; !ok {
				t.Fatalf("onRefreshPetProp payload missing property block: %#v", payload)
			}
		}
	}
	if !refreshFound {
		t.Fatal("expected onRefreshPetProp callback for derived pet attributes")
	}
	if !hasPetUpdate(recorder, float64(42), "life") {
		t.Fatal("expected life callback to remain available")
	}
}

func TestSendUpdatedPetCallbacks_NilPetIsSkipped(t *testing.T) {
	pets := []*domainpet.Pet{nil, {ID: 10, Life: 3000}}
	recorder := &handlerCallbackRecorder{}

	sendUpdatedPetCallbacks(recorder, pets)

	if !hasPetUpdate(recorder, float64(10), "life") {
		t.Fatal("expected update for non-nil pet")
	}
	if hasPetUpdate(recorder, float64(0), "life") {
		t.Fatal("nil pet should not generate callbacks")
	}
}

func TestSendUpdatedPetCallbacks_EmptyListNoCallbacks(t *testing.T) {
	recorder := &handlerCallbackRecorder{}
	sendUpdatedPetCallbacks(recorder, nil)
	if len(recorder.calls) != 0 {
		t.Fatalf("expected 0 callbacks for nil list, got %d", len(recorder.calls))
	}
}

func TestSendUpdatedPetCallbacks_NilSenderNoopSafe(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("sendUpdatedPetCallbacks panicked with nil sender: %v", r)
		}
	}()
	pets := []*domainpet.Pet{{ID: 1, Life: 1000}}
	sendUpdatedPetCallbacks(nil, pets)
}

func TestSendUpdatedPetCallbacks_MultipleUpdatedPets(t *testing.T) {
	pets := []*domainpet.Pet{
		{ID: 11, Life: 2000, Level: 10, Experience: 100},
		{ID: 22, Life: 8000, Level: 20, Experience: 200},
	}
	recorder := &handlerCallbackRecorder{}

	sendUpdatedPetCallbacks(recorder, pets)

	for _, petID := range []float64{11, 22} {
		for _, key := range []string{"life", "level", "exp"} {
			if !hasPetUpdate(recorder, petID, key) {
				t.Fatalf("expected update for pet %v field %q", petID, key)
			}
		}
	}
}
