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

// WingHolePlan follows the Flash decimal encoding: tens = first group,
// units = second group. Each group has its own escalating material cost.
type WingHolePlan struct {
    Encoded int
    Feathers int
    Silver int64
}

func ResolveWingHolePlan(color, encoded int) (WingHolePlan, error) {
    caps := [...]int{2, 2, 2, 3, 5}
    if color < 0 || color >= len(caps) || encoded < 0 {
        return WingHolePlan{}, fmt.Errorf("invalid wing quality or socket state")
    }
    a, b := encoded/10, encoded%10
    cap := caps[color]
    if a > cap || b > cap || a < b || a-b > 1 || (a == cap && b == cap) {
        return WingHolePlan{}, fmt.Errorf("invalid or full wing socket state")
    }
    count, next := a, encoded+10
    if a > b {
        count, next = b, encoded+1
    }
    cost, err := ResolveNextWingHoleCost(count)
    if err != nil { return WingHolePlan{}, err }
    return WingHolePlan{Encoded: next, Feathers: cost.Feathers, Silver: cost.Silver}, nil
}
