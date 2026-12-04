package postgres

import (
	"context"
	"time"
)

// SpecialGiftCampaign is the server-owned configuration for a distribution.
type SpecialGiftCampaign struct {
	ID int64
	ItemID int
	Quantity int
	AvailableAt time.Time
	ExpiresAt time.Time
}

type SpecialGiftRepository struct { db *Database }

func NewSpecialGiftRepository(db *Database) *SpecialGiftRepository {
	return &SpecialGiftRepository{db: db}
}

func (r *SpecialGiftRepository) Create(ctx context.Context, itemID, quantity int, available, expires time.Time) (int64, error) {
	var id int64
	err := r.db.pool.QueryRow(ctx, `
		insert into player.special_gift_campaign (item_id, quantity, available_at, expires_at)
		values ($1,$2,$3,$4) returning id
	`, itemID, quantity, available, expires).Scan(&id)
	return id, err
}

func (r *SpecialGiftRepository) Active(ctx context.Context, characterID int64) ([]SpecialGiftCampaign, error) {
	rows, err := r.db.pool.Query(ctx, `
		select c.id,c.item_id,c.quantity,c.available_at,c.expires_at
		from player.special_gift_campaign c
		where c.available_at <= now() and c.expires_at > now()
		and not exists (select 1 from player.special_gift_claim g where g.campaign_id=c.id and g.character_id=$1)
		order by c.id
	`, characterID)
	if err != nil { return nil, err }
	defer rows.Close()
	var result []SpecialGiftCampaign
	for rows.Next() {
		var c SpecialGiftCampaign
		if err := rows.Scan(&c.ID,&c.ItemID,&c.Quantity,&c.AvailableAt,&c.ExpiresAt); err != nil { return nil, err }
		result = append(result,c)
	}
	return result, rows.Err()
}

// Reserve atomically verifies the campaign window and reserves a single claim.
// The caller must reconcile an undelivered reservation before retrying delivery.
func (r *SpecialGiftRepository) Reserve(ctx context.Context, campaignID, characterID int64) (SpecialGiftCampaign, error) {
	var c SpecialGiftCampaign
	err := r.db.pool.QueryRow(ctx, `
		with reserved as (
			insert into player.special_gift_claim (campaign_id,character_id)
			select id,$2 from player.special_gift_campaign
			where id=$1 and available_at <= now() and expires_at > now()
			on conflict (campaign_id,character_id) do nothing
			returning campaign_id
		)
		select c.id,c.item_id,c.quantity,c.available_at,c.expires_at
		from reserved r join player.special_gift_campaign c on c.id=r.campaign_id
	`, campaignID, characterID).Scan(&c.ID,&c.ItemID,&c.Quantity,&c.AvailableAt,&c.ExpiresAt)
	return c,err
}

func (r *SpecialGiftRepository) MarkDelivered(ctx context.Context, campaignID, characterID int64) (bool,error) {
	tag,err := r.db.pool.Exec(ctx, `
		update player.special_gift_claim set delivered_at=now()
		where campaign_id=$1 and character_id=$2 and delivered_at is null
	`,campaignID,characterID)
	return err == nil && tag.RowsAffected()==1,err
}
