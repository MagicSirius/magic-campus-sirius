package activity

import (
 "context"
 "fmt"
 "time"

 "mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) SecretTreasureHuntGo(ctx *rtmp.RPCContext,args []interface{})(interface{},error){
 if len(args)!=0{return nil,fmt.Errorf("secret treasure hunt: unexpected normal die arguments")}
 return h.reserveSecretTreasureRoll(ctx,"pt",0)
}

func (h *Handler) SecretTreasureHuntGoXY(ctx *rtmp.RPCContext,args []interface{})(interface{},error){
 if len(args)!=1{return nil,fmt.Errorf("secret treasure hunt: expected special die selection")}
 var steps int
 switch v:=args[0].(type){
 case float64: if v<1||v>6||v!=float64(int(v)){return nil,fmt.Errorf("invalid special die")};steps=int(v)
 case int: steps=v
 case int32: steps=int(v)
 case int64: if v<1||v>6{return nil,fmt.Errorf("invalid special die")};steps=int(v)
 default:return nil,fmt.Errorf("invalid special die")
 }
 if steps<1||steps>6{return nil,fmt.Errorf("invalid special die")}
 return h.reserveSecretTreasureRoll(ctx,"xy",steps)
}

func (h *Handler) reserveSecretTreasureRoll(ctx *rtmp.RPCContext,kind string,steps int)(interface{},error){
 if !treasureCompletionGameplayEnabled(){return nil,fmt.Errorf("secret treasure hunt: movement disabled")}
 if ctx==nil||h.treasureHuntSvc==nil{return nil,fmt.Errorf("secret treasure hunt: unavailable")}
 _,charID,err:=h.characterID(ctx,"SecretTreasureHuntGo")
 if err!=nil{return nil,err}
 requestContext:=ctx.Context
 if requestContext==nil{requestContext=context.Background()}
 state,err:=h.treasureHuntSvc.ReserveRollAtomic(requestContext,charID,kind,steps,time.Now())
 if err!=nil{return nil,err}
 r:=state.PendingRoll
 if r==nil{return nil,fmt.Errorf("secret treasure hunt: missing committed roll")}
 return map[string]interface{}{"num":r.Steps,"rollId":r.ID,"destination":r.Destination,"pt":state.PTSZNum,"xy":state.XYSZNum},nil
}
