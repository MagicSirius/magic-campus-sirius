package treasurehunt

import (
	"fmt"
	"time"
)

// PlanPurchase validates a purchase against a copy of the current state.
// The caller must persist the returned state and debit Gold atomically.
func PlanPurchase(current *State, now time.Time, dieType, quantity int, gold int64) (*State, int64, error) {
	if current == nil {
		return nil, 0, fmt.Errorf("treasure hunt: missing state")
	}
	if err := current.Validate(); err != nil {
		return nil, 0, err
	}
	if quantity < 1 || quantity > MaxDicePurchases {
		return nil, 0, fmt.Errorf("treasure hunt: invalid quantity")
	}
	next, err := FromMap(current.ToMap())
	if err != nil {
		return nil, 0, err
	}
	if err := next.ApplyDailyReset(now); err != nil {
		return nil, 0, err
	}
	if quantity > MaxDicePurchases-next.AllSZBuyNum {
		return nil, 0, fmt.Errorf("treasure hunt: daily purchase limit")
	}
	var price int
	switch dieType {
	case 1:
		price = NormalDieGoldPrice
	case 2:
		price = SpecialDieGoldPrice
	default:
		return nil, 0, fmt.Errorf("treasure hunt: invalid die type")
	}
	cost := int64(price) * int64(quantity)
	if gold < cost {
		return nil, 0, fmt.Errorf("treasure hunt: insufficient gold")
	}
	if dieType == 1 {
		next.PTSZNum += quantity
	} else {
		next.XYSZNum += quantity
	}
	next.AllSZBuyNum += quantity
	if err := next.Validate(); err != nil {
		return nil, 0, err
	}
	return next, cost, nil
}
