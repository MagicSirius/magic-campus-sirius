package postgres

import (
    "context"
    "fmt"
    appitem "mcgame-server/internal/application/item"
)

// OpenWingHoleAtomic is an internal persistence primitive. The application
// must verify the equipment template kind and supply its verified display color.
// It is not exposed as an RPC until cache synchronization is integrated.
func (r *ItemRepository) OpenWingHoleAtomic(ctx context.Context, charID, wingID, materialID int64, wingTemplate, color, expected int) (int, int, int64, error) {
    if charID <= 0 || wingID <= 0 || materialID <= 0 || wingID == materialID || wingTemplate <= 0 {
        return 0,0,0,fmt.Errorf("invalid wing socket request")
    }
    plan, err := appitem.ResolveWingHolePlan(color, expected)
    if err != nil { return 0,0,0,err }
    tx, err := r.db.pool.Begin(ctx)
    if err != nil { return 0,0,0,err }
    defer func(){ _ = tx.Rollback(ctx) }()
    var money, bound int64
    var selected int
    err = tx.QueryRow(ctx, `select money,money_bind,selected_money_type from player.character_wallet where character_id=$1 for update`,charID).Scan(&money,&bound,&selected)
    if err != nil { return 0,0,0,err }
    var balance int64
    switch selected {
    case 1: balance=bound
    case 2: balance=money
    default: return 0,0,0,fmt.Errorf("invalid currency selection")
    }
    if balance < plan.Silver { return 0,0,0,fmt.Errorf("insufficient silver") }
    tag, err := tx.Exec(ctx,`update player.character_items set properties=jsonb_set(coalesce(properties,'{}'::jsonb),'{holeNum}',to_jsonb($1::integer),true),updated_at=now()
        where id=$2 and character_id=$3 and template_id=$4 and item_type=2 and is_bound=true
        and coalesce(properties->>'holeNum','0')=$5::integer::text`,plan.Encoded,wingID,charID,wingTemplate,expected)
    if err != nil { return 0,0,0,err }
    if tag.RowsAffected()!=1 { return 0,0,0,fmt.Errorf("wing changed or not eligible") }
    var stack int
    err=tx.QueryRow(ctx,`select stack_count from player.character_items where id=$1 and character_id=$2 and template_id=2907 and slot_type=0 for update`,materialID,charID).Scan(&stack)
    if err != nil { return 0,0,0,err }
    if stack < plan.Feathers { return 0,0,0,fmt.Errorf("insufficient feathers") }
    remaining:=stack-plan.Feathers
    if remaining==0 {
        tag,err=tx.Exec(ctx,`delete from player.character_items where id=$1 and character_id=$2`,materialID,charID)
    } else {
        tag,err=tx.Exec(ctx,`update player.character_items set stack_count=$1,updated_at=now() where id=$2 and character_id=$3`,remaining,materialID,charID)
    }
    if err != nil { return 0,0,0,err }
    if tag.RowsAffected()!=1 { return 0,0,0,fmt.Errorf("material changed") }
    tag,err=tx.Exec(ctx,`update player.character_wallet set money=money-case when $2=2 then $3::bigint else 0 end,money_bind=money_bind-case when $2=1 then $3::bigint else 0 end where character_id=$1`,charID,selected,plan.Silver)
    if err != nil { return 0,0,0,err }
    if tag.RowsAffected()!=1 { return 0,0,0,fmt.Errorf("wallet changed") }
    if err=tx.Commit(ctx);err!=nil { return 0,0,0,err }
    return plan.Encoded,remaining,balance-plan.Silver,nil
}
