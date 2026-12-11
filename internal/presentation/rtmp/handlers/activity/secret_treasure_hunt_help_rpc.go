package activity

import (
	"context"
	"fmt"
	"math"
	"time"

	"go.uber.org/zap"
	"mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) SetTreasureHelpDependencies(r treasurehunt.HelpRelationships, p treasurehunt.HelpPresence) {
	h.treasureHelpRelationships = r
	h.treasureHelpPresence = p
}

// Help follows the authoritative event gameplay gate.
func treasureHelpGameplayEnabled() bool {
	return treasureCompletionGameplayEnabled()
}

func parseTreasureHelpID(v interface{}) (int64, bool) {
	const maxID = int64(9007199254740991)
	switch n := v.(type) {
	case int:
		return int64(n), n > 0 && int64(n) <= maxID
	case int64:
		return n, n > 0 && n <= maxID
	case int32:
		return int64(n), n > 0
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || n < 1 || n > float64(maxID) || math.Trunc(n) != n {
			return 0, false
		}
		return int64(n), true
	default:
		return 0, false
	}
}

func (h *Handler) STHForHelp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if !treasureHelpGameplayEnabled() {
		return nil, fmt.Errorf("secret treasure hunt gameplay unavailable")
	}
	_, requester, err := h.characterID(ctx, "STHForHelp")
	if err != nil {
		return nil, err
	}
	if len(args) != 2 || h.treasureHuntSvc == nil || h.characterRepo == nil {
		return nil, fmt.Errorf("invalid help request")
	}
	helper, ok := parseTreasureHelpID(args[0])
	claimed, valid := parseTreasureHelpID(args[1])
	if !ok || !valid || int64(claimed) != requester || helper <= 0 {
		return nil, fmt.Errorf("invalid help identity")
	}
	c := ctx.Context
	if c == nil {
		c = context.Background()
	}
	char, err := h.characterRepo.FindByID(c, requester)
	if err != nil {
		return nil, err
	}
	if char == nil {
		return nil, fmt.Errorf("requester not found")
	}
	now := time.Now()
	state, err := h.treasureHuntSvc.RequestHelpAtomic(c, h.treasureHelpRelationships, h.treasureHelpPresence, requester, int64(helper), now, now.Add(time.Minute))
	if err != nil {
		return nil, err
	}
	if err := h.sendCommittedTreasureHelpPrompt(state, char.Name, time.Now()); err != nil {
		h.logger.Warn("help prompt delivery failed", zap.Error(err))
	}
	return nil, nil
}

func (h *Handler) STHCancelTrip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if !treasureHelpGameplayEnabled() {
		return nil, fmt.Errorf("secret treasure hunt gameplay unavailable")
	}
	_, actor, err := h.characterID(ctx, "STHCancelTrip")
	if err != nil {
		return nil, err
	}
	if len(args) != 5 || h.treasureHuntSvc == nil {
		return nil, fmt.Errorf("invalid help response")
	}
	requester, ok := parseTreasureHelpID(args[0])
	accepted, valid := args[1].(bool)
	claimed, identity := parseTreasureHelpID(args[2])
	requestID, rOK := args[3].(string)
	penaltyID, pOK := args[4].(string)
	if !ok || !valid || !identity || !rOK || !pOK || int64(claimed) != actor || requester <= 0 {
		return nil, fmt.Errorf("invalid help response identity")
	}
	c := ctx.Context
	if c == nil {
		c = context.Background()
	}
	state, err := h.treasureHuntSvc.RespondHelpAtomic(c, h.treasureHelpRelationships, h.treasureHelpPresence, int64(requester), actor, penaltyID, requestID, accepted, time.Now())
	if err != nil {
		return nil, err
	}
	if accepted {
		if err := h.sendCommittedTreasureHelpAccepted(state); err != nil {
			h.logger.Warn("help acceptance delivery failed", zap.Error(err))
		}
	}
	return nil, nil
}

type treasureHelpFriendLister interface {
	GetFriendList(context.Context, int64) ([]map[string]any, error)
}

func (h *Handler) GetFriendOnlList(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if !treasureHelpGameplayEnabled() {
		return nil, fmt.Errorf("secret treasure hunt gameplay unavailable")
	}
	_, requester, err := h.characterID(ctx, "getFriendOnlList")
	if err != nil {
		return nil, err
	}
	lister, ok := h.treasureHelpPresence.(treasureHelpFriendLister)
	if !ok || len(args) != 0 {
		return nil, fmt.Errorf("friend list unavailable")
	}
	c := ctx.Context
	if c == nil {
		c = context.Background()
	}
	friends, err := lister.GetFriendList(c, requester)
	if err != nil {
		return nil, err
	}
	rows := make([]map[string]interface{}, 0)
	for _, friend := range friends {
		id, ok := friend["otherId"].(int64)
		if !ok || friend["data"] == nil {
			continue
		}
		if err := treasurehunt.ValidateHelpEligibility(c, h.treasureHelpRelationships, h.treasureHelpPresence, requester, id); err != nil {
			continue
		}
		rows = append(rows, map[string]interface{}{"cid": id, "name": friend["name"]})
	}
	h.sendActivityCallback(ctx, "onGetFriendOnlList", rows)
	return nil, nil
}

// Refresh only: the accepted response already removed the penalty atomically.
// Never use this legacy no-argument RPC to mutate or release a penalty.
func (h *Handler) FriendSecTreaHuntJiechu(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if !treasureHelpGameplayEnabled() {
		return nil, fmt.Errorf("secret treasure hunt gameplay unavailable")
	}
	_, id, err := h.characterID(ctx, "friendSecTreaHuntJiechu")
	if err != nil {
		return nil, err
	}
	if len(args) != 0 || h.treasureHuntSvc == nil {
		return nil, fmt.Errorf("invalid help refresh")
	}
	c := ctx.Context
	if c == nil {
		c = context.Background()
	}
	state, err := h.treasureHuntSvc.Load(c, id)
	if err != nil {
		return nil, err
	}
	h.sendActivityCallback(ctx, "onSetSecTreaHuntCanPlay", state.CanPlay, state.PenaltyType)
	return nil, nil
}
