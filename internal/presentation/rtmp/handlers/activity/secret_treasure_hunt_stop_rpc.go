package activity

import ("context"; "fmt"; "mcgame-server/internal/infrastructure/rtmp")

func (h *Handler) AfterSTHPlayerStop(ctx *rtmp.RPCContext,args []interface{})(interface{},error){
 if !treasureCompletionGameplayEnabled(){return nil,fmt.Errorf("secret treasure hunt: movement disabled")}
 if ctx==nil||h.treasureHuntSvc==nil||len(args)!=0{return nil,fmt.Errorf("secret treasure hunt: invalid stop request")}
 _,charID,err:=h.characterID(ctx,"afterSTHPlayerStop")
 if err!=nil{return nil,err}
 requestContext:=ctx.Context
 if requestContext==nil{requestContext=context.Background()}
 state,result,err:=h.treasureHuntSvc.ResolveStopCallbackAtomic(requestContext,charID)
 if err!=nil{return nil,err}
 if result.Event>=14&&result.Event<=17{
  h.sendActivityCallback(ctx,"onSetSecTreaHuntCanPlay",false,result.Event)
  h.scheduleSTHPenalty(ctx,charID,state)
 }else if result.Event!=0{
  h.sendActivityCallback(ctx,"onSetSecTreaHuntPlayStop",result.Event,result.Value)
 }
 return nil,nil
}
