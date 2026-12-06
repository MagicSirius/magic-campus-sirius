package postgres

import (
    "fmt"
    "testing"
)

func TestSecretTreasureHuntPackageSelection(t *testing.T) {
    tests := []struct {
        rankingType string
        rank int
        want int
        ok bool
    }{
        {"score", 1, 5290, true},
        {"score", 2, 5291, true},
        {"score", 3, 5292, true},
        {"score", 4, 5293, true},
        {"score", 10, 5293, true},
        {"speed", 1, 5294, true},
        {"speed", 2, 5295, true},
        {"speed", 3, 5296, true},
        {"speed", 4, 5297, true},
        {"speed", 10, 5297, true},
        {"score", 0, 0, false},
        {"speed", 11, 0, false},
        {"unknown", 1, 0, false},
    }
    for _, tt := range tests {
        t.Run(fmt.Sprintf("%s/%d", tt.rankingType, tt.rank), func(t *testing.T) {
            got, ok := secretTreasureHuntPackageID(tt.rankingType, tt.rank)
            if got != tt.want || ok != tt.ok {
                t.Fatalf("secretTreasureHuntPackageID(%q, %d) = (%d, %v), want (%d, %v)", tt.rankingType, tt.rank, got, ok, tt.want, tt.ok)
            }
        })
    }
}
