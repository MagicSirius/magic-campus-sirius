package main

import (
	"reflect"
	"testing"
)

func TestSplitCSVTrimsAndDropsEmptyEntries(t *testing.T) {
	got := splitCSV(" https://game.example.com, ,https://admin.example.com ,,")
	want := []string{"https://game.example.com", "https://admin.example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitCSV() = %#v, want %#v", got, want)
	}
}

func TestSplitCSVEmptyInput(t *testing.T) {
	if got := splitCSV(" , , "); len(got) != 0 {
		t.Fatalf("splitCSV() = %#v, want empty slice", got)
	}
}
