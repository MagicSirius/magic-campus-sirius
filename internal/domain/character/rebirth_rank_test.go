package character

import "testing"

func TestMilitaryRankBoundaries(t *testing.T) {
	want := []int64{1,500,1350,2750,5150,9150,15550,25500,40700,63300,95850,141900,205800,293150,410900,567750,774150,1043200}
	for i, threshold := range want {
		if got := MilitaryRank(threshold-1); got != i {
			t.Fatalf("below %d: rank %d, want %d", threshold, got, i)
		}
		if got := MilitaryRank(threshold); got != i+1 {
			t.Fatalf("at %d: rank %d, want %d", threshold, got, i+1)
		}
		if got := NextMilitaryMerit(threshold-1); got != threshold {
			t.Fatalf("next below %d: got %d", threshold, got)
		}
	}
	if MilitaryRank(1043828) != 18 || NextMilitaryMerit(1043828) != 0 {
		t.Fatal("maximum rank must remain capped")
	}
}
