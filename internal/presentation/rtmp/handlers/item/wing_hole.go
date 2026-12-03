package item

import (
    "strconv"
    "mcgame-server/internal/infrastructure/rtmp"
    pkgerrors "mcgame-server/pkg/errors"
    "go.uber.org/zap"
)

func (h *Handler) AddWingHole(ctx *rtmp.RPCContext,args []interface{})(interface{},error){
    fail:=map[string]interface{}{"f":false}
    if len(args)<2{return nil,pkgerrors.ErrInvalidArgs}
    wingID,ok:=parseFlexibleInt64(args[0]);if !ok||wingID<=0{return fail,nil}
    materialID,ok:=parseFlexibleInt64(args[1]);if !ok||materialID<=0||materialID==wingID{return fail,nil}
    charID,err:=strconv.ParseInt(ctx.CharacterID,10,64);if err!=nil{return nil,pkgerrors.ErrUnauthorized}
    wing,err:=h.itemService.GetItemByID(ctx.Context,charID,wingID)
    if err!=nil||wing==nil{return fail,nil}
    material,err:=h.itemService.GetItemByID(ctx.Context,charID,materialID)
    if err!=nil||material==nil||material.TemplateID!=2907{return fail,nil}
    sid:=material.CalculateSID()
    encoded,remaining,_,err:=h.itemService.OpenWingHole(ctx.Context,charID,wingID,materialID,wingPropertyInt(wing.Properties,"holeNum"))
    if err!=nil{h.logger.Warn("AddWingHole failed",zap.Error(err));return fail,nil}
    if remaining==0{
        _=ctx.Connection.SendCallback("onDelCharactorSlot",float64(materialID),float64(sid))
    }else if updated,e:=h.itemService.GetItemByID(ctx.Context,charID,materialID);e==nil&&updated!=nil{
        _=ctx.Connection.SendCallback("onAddCharactorSlot",h.itemDTO(updated))
    }
    if updated,e:=h.itemService.GetItemByID(ctx.Context,charID,wingID);e==nil&&updated!=nil{
        _=ctx.Connection.SendCallback("onAddCharactorSlot",h.itemDTO(updated))
    }
    if ch,e:=h.charService.GetByID(ctx.Context,charID);e==nil&&ch!=nil{
        _=ctx.Connection.SendCallback("onUPP",charMoneyUpdatePayload(ch))
    }
    return map[string]interface{}{"f":true,"i":float64(wingID),"h":encoded,"ii":float64(materialID),"n":remaining},nil
}
