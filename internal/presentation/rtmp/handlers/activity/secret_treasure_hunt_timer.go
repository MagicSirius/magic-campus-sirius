package activity

import (
 "context"
 "strconv"
 "time"

 apptreasurehunt "mcgame-server/internal/application/treasurehunt"
 "mcgame-server/internal/infrastructure/rtmp"
 "go.uber.org/zap"
)

func (h *Handler) scheduleSTHPenalty(rpc *rtmp.RPCContext, charID int64, state *apptreasurehunt.State) {
 if rpc.Connection == nil || state == nil || state.CanPlay || state.PenaltyID == "" || state.PenaltyExpiresAt == "" { return }
 conn := rpc.Connection
 id, deadline, kind := state.PenaltyID, state.PenaltyExpiresAt, state.PenaltyType
 key := struct { conn uint32; penalty string }{rpc.ConnID,id}
 if _, exists := h.sthPenaltyTimers.LoadOrStore(key, true); exists { return }
 go func() {
  defer h.sthPenaltyTimers.Delete(key)
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()
  go func() {
   select {
   case <-conn.Done(): cancel()
   case <-ctx.Done():
   }
  }()
  _, released, err := h.treasureHuntSvc.WaitPenaltyExpiry(ctx,charID,id,deadline)
  if err != nil {
   if ctx.Err() == nil { h.logger.Warn("STH penalty timer failed",zap.Error(err)) }
   return
  }
  if !released || ctx.Err()!=nil || !conn.MatchesCharacter(strconv.FormatInt(charID,10)) { return }
  // Recheck authoritative state before notifying the legacy client.
  checkCtx, stop := context.WithTimeout(ctx,5*time.Second)
  defer stop()
  current, err := h.treasureHuntSvc.Load(checkCtx,charID)
  if err != nil || !current.CanPlay || current.PenaltyID != "" || ctx.Err()!=nil { return }
  _ = conn.SendCallback("onSetSecTreaHuntCanPlay",true,kind)
 }()
}
