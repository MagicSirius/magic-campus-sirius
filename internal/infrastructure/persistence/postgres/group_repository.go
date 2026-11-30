package postgres

import (
	"context"
	"fmt"
	"time"

	domaingroup "mcgame-server/internal/domain/group"

	"github.com/jackc/pgx/v5"
)

var _ domaingroup.Repository = (*GroupRepository)(nil)

type GroupRepository struct {
	db *Database
}

func NewGroupRepository(db *Database) *GroupRepository {
	return &GroupRepository{db: db}
}

func (r *GroupRepository) FindByID(ctx context.Context, id int64) (*domaingroup.Group, error) {
	g, err := r.loadGroup(ctx, r.db.pool.QueryRow(ctx, `
		select id, leader_id, map_id, room_open, room_fid, room_type,
		       min_level, max_level, scheduled_at, created_at, updated_at
		from player.character_groups where id = $1
	`, id))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find group by id: %w", err)
	}
	return g, nil
}

func (r *GroupRepository) FindByMember(ctx context.Context, characterID int64) (*domaingroup.Group, error) {
	var groupID int64
	err := r.db.pool.QueryRow(ctx, `
		select group_id from player.character_group_members where character_id = $1
	`, characterID).Scan(&groupID)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find group by member: %w", err)
	}
	return r.FindByID(ctx, groupID)
}

func (r *GroupRepository) Create(ctx context.Context, g *domaingroup.Group) (*domaingroup.Group, error) {
	tx, err := r.db.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create group: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `
		insert into player.character_groups
			(leader_id, map_id, room_open, room_fid, room_type, min_level, max_level, scheduled_at)
		values ($1,$2,$3,$4,$5,$6,$7,nullif($8::timestamptz, '0001-01-01 00:00:00+00'))
		returning id, created_at, updated_at
	`, g.LeaderID, g.MapID, g.RoomOpen, g.RoomFID, g.RoomType, g.MinLevel, g.MaxLevel, g.ScheduledAt).Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert group: %w", err)
	}
	if err := writeGroupMembers(ctx, tx, g); err != nil {
		return nil, err
	}
	if err := writeGroupApplications(ctx, tx, g); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create group: %w", err)
	}
	return cloneDomainGroup(g), nil
}

func (r *GroupRepository) Update(ctx context.Context, g *domaingroup.Group) error {
	tx, err := r.db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin update group: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		update player.character_groups
		set leader_id=$2, map_id=$3, room_open=$4, room_fid=$5, room_type=$6,
		    min_level=$7, max_level=$8, scheduled_at=nullif($9::timestamptz, '0001-01-01 00:00:00+00'),
		    updated_at=now()
		where id=$1
	`, g.ID, g.LeaderID, g.MapID, g.RoomOpen, g.RoomFID, g.RoomType, g.MinLevel, g.MaxLevel, g.ScheduledAt)
	if err != nil {
		return fmt.Errorf("update group: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, "delete from player.character_group_members where group_id=$1", g.ID); err != nil {
		return fmt.Errorf("replace group members: %w", err)
	}
	if _, err := tx.Exec(ctx, "delete from player.character_group_applications where group_id=$1", g.ID); err != nil {
		return fmt.Errorf("replace group applications: %w", err)
	}
	if err := writeGroupMembers(ctx, tx, g); err != nil {
		return err
	}
	if err := writeGroupApplications(ctx, tx, g); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *GroupRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.pool.Exec(ctx, "delete from player.character_groups where id=$1", id)
	if err != nil {
		return fmt.Errorf("delete group: %w", err)
	}
	return nil
}

func (r *GroupRepository) ListByMap(ctx context.Context, mapID int) ([]*domaingroup.Group, error) {
	query := `
		select id, leader_id, map_id, room_open, room_fid, room_type,
		       min_level, max_level, scheduled_at, created_at, updated_at
		from player.character_groups
	`
	args := []interface{}{}
	if mapID != 0 {
		query += " where map_id=$1"
		args = append(args, mapID)
	}
	query += " order by id"
	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list groups by map: %w", err)
	}
	defer rows.Close()

	groups := make([]*domaingroup.Group, 0)
	for rows.Next() {
		g, err := scanGroupRow(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan group row: %w", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	result := make([]*domaingroup.Group, 0, len(groups))
	for _, g := range groups {
		full, err := r.loadGroupChildren(ctx, g)
		if err != nil {
			return nil, err
		}
		result = append(result, full)
	}
	return result, nil
}

type groupRowScanner interface {
	Scan(dest ...interface{}) error
}

func scanGroupRow(row groupRowScanner) (*domaingroup.Group, error) {
	g := &domaingroup.Group{}
	var scheduledAt *time.Time
	if err := row.Scan(&g.ID, &g.LeaderID, &g.MapID, &g.RoomOpen, &g.RoomFID,
		&g.RoomType, &g.MinLevel, &g.MaxLevel, &scheduledAt, &g.CreatedAt, &g.UpdatedAt); err != nil {
		return nil, err
	}
	if scheduledAt != nil {
		g.ScheduledAt = *scheduledAt
	}
	return g, nil
}

func (r *GroupRepository) loadGroup(ctx context.Context, row groupRowScanner) (*domaingroup.Group, error) {
	g, err := scanGroupRow(row)
	if err != nil {
		return nil, err
	}
	return r.loadGroupChildren(ctx, g)
}

func (r *GroupRepository) loadGroupChildren(ctx context.Context, g *domaingroup.Group) (*domaingroup.Group, error) {
	rows, err := r.db.pool.Query(ctx, `
		select character_id, character_name, is_leader, is_afk
		from player.character_group_members where group_id=$1 order by joined_at, character_id
	`, g.ID)
	if err != nil {
		return nil, fmt.Errorf("load group members: %w", err)
	}
	g.Members = make([]domaingroup.Member, 0)
	for rows.Next() {
		var m domaingroup.Member
		if err := rows.Scan(&m.CharID, &m.Name, &m.IsLeader, &m.AFK); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan group member: %w", err)
		}
		g.Members = append(g.Members, m)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}

	appRows, err := r.db.pool.Query(ctx, `
		select character_id, created_at from player.character_group_applications
		where group_id=$1 order by created_at, character_id
	`, g.ID)
	if err != nil {
		return nil, fmt.Errorf("load group applications: %w", err)
	}
	g.Applications = make([]domaingroup.Application, 0)
	for appRows.Next() {
		var app domaingroup.Application
		if err := appRows.Scan(&app.CharacterID, &app.CreatedAt); err != nil {
			appRows.Close()
			return nil, fmt.Errorf("scan group application: %w", err)
		}
		g.Applications = append(g.Applications, app)
	}
	if err := appRows.Err(); err != nil {
		appRows.Close()
		return nil, err
	}
	appRows.Close()
	return g, nil
}

func writeGroupMembers(ctx context.Context, tx pgx.Tx, g *domaingroup.Group) error {
	for _, m := range g.Members {
		_, err := tx.Exec(ctx, `
			insert into player.character_group_members
				(group_id, character_id, is_leader, is_afk, character_name)
			values ($1,$2,$3,$4,$5)
		`, g.ID, m.CharID, m.IsLeader || m.CharID == g.LeaderID, m.AFK, m.Name)
		if err != nil {
			return fmt.Errorf("insert group member %d: %w", m.CharID, err)
		}
	}
	return nil
}

func writeGroupApplications(ctx context.Context, tx pgx.Tx, g *domaingroup.Group) error {
	for _, app := range g.Applications {
		_, err := tx.Exec(ctx, `
			insert into player.character_group_applications (group_id, character_id, created_at)
			values ($1,$2,$3)
		`, g.ID, app.CharacterID, app.CreatedAt)
		if err != nil {
			return fmt.Errorf("insert group application %d: %w", app.CharacterID, err)
		}
	}
	return nil
}

func cloneDomainGroup(g *domaingroup.Group) *domaingroup.Group {
	c := *g
	c.Members = append([]domaingroup.Member(nil), g.Members...)
	c.Applications = append([]domaingroup.Application(nil), g.Applications...)
	return &c
}
