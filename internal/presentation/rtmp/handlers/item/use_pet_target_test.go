package item

import "testing"

func TestIsPetTargetedConsumable(t *testing.T) {
	for _, id := range []int{425, 426, 427, 1533, 1534, 961, 1586} {
		if !isPetTargetedConsumable(id) {
			t.Errorf("item %d must receive selected PetID", id)
		}
	}
	for _, id := range []int{100, 1515, 1363} {
		if isPetTargetedConsumable(id) {
			t.Errorf("item %d must not receive pet target routing", id)
		}
	}
}
