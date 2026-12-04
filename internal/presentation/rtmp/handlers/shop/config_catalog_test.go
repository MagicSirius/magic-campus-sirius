package shop

import (
	"reflect"
	"testing"
)

func TestSplitShopSlotUpdatesPreservesOrderAndBounds(t *testing.T) {
	updates := []string{"one", "two", "three", "four", "five"}
	got := splitShopSlotUpdates(updates, 2)
	want := [][]string{{"one", "two"}, {"three", "four"}, {"five"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitShopSlotUpdates() = %#v, want %#v", got, want)
	}
}

func TestSplitShopSlotUpdatesEmptyCatalogStillSendsSuccessBatch(t *testing.T) {
	got := splitShopSlotUpdates(nil, 2)
	want := [][]string{{}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitShopSlotUpdates(nil) = %#v, want %#v", got, want)
	}
}

func TestSplitShopSlotUpdatesUsesDefaultForInvalidBatchSize(t *testing.T) {
	updates := make([]string, fullShopCatalogCallbackBatchSize+1)
	got := splitShopSlotUpdates(updates, 0)
	if len(got) != 2 {
		t.Fatalf("got %d batches, want 2", len(got))
	}
	if len(got[0]) != fullShopCatalogCallbackBatchSize || len(got[1]) != 1 {
		t.Fatalf("batch lengths = %d and %d, want %d and 1", len(got[0]), len(got[1]), fullShopCatalogCallbackBatchSize)
	}
}
