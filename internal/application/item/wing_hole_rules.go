package item

import "fmt"

const (
	WingHoleSilverCost int64 = 50000
	WingHoleMaximumCount = 5
)

// Wing-hole feather costs, indexed by the number of already-open holes.
// The fourth hole costs 125 feathers (25 x 5).
var wingHoleFeatherCosts = [...]int{1, 5, 25, 125, 625}

type WingHoleCost struct {
	NextHole int
	Feathers int
	Silver   int64
}

// ResolveNextWingHoleCost returns the material and silver cost for opening
// the next hole. Currency selection (silver or bound silver), item ownership,
// equipment eligibility and atomic persistence are enforced by the
// RPC/application integration, not by this pure rule.
func ResolveNextWingHoleCost(openHoles int) (WingHoleCost, error) {
	if openHoles < 0 || openHoles >= WingHoleMaximumCount {
		return WingHoleCost{}, fmt.Errorf("wing hole count must be between 0 and 4")
	}
	return WingHoleCost{
		NextHole: openHoles + 1,
		Feathers: wingHoleFeatherCosts[openHoles],
		Silver:   WingHoleSilverCost,
	}, nil
}
