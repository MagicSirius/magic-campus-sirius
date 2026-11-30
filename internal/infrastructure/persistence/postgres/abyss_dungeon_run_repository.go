package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrAbyssRunNotActive = errors.New("abyss dungeon run is not active")

type AbyssDungeonRun struct {
	ID                int64
	GroupID           int64
	LeaderCharacterID int64
	ChannelID         int
	Difficulty        int
	CurrentFloor      int
	Status            string
	Progress          map[string]int
	CreatedAt         time.Time
	UpdatedAt         time.Time
	ExpiresAt         time.Time
	CompletedAt       *time.Time
	Members           []AbyssDungeonRunMember
}

type AbyssDungeonRunMember struct {
	CharacterID int64
	JoinedAt    time.Time
	LastSeenAt  time.Time
	LeftAt      *time.Time
}

type AbyssDungeonRunRepository struct {
	db *Database
}

func NewAbyssDungeonRunRepository(db *Database) *AbyssDungeonRunRepository {
	return &AbyssDungeonRunRepository{db: db}
}

func (r *AbyssDungeonRunRepository) CreateOrGetActive(ctx context.Context, groupID, leaderID int64, channelID, difficulty int) (*AbyssDungeonRun, error) {
	if groupID <= 0 || leaderID <= 0 || channelID <= 0 || difficulty < 1 || difficulty > 3 {
		return nil, fmt.Errorf("invalid abyss run parameters")
	}
	var id int64
	err := r.db.pool.QueryRow(ctx, `
		select player.create_abyss_dungeon_run($1,$2,$3,$4)
	`, groupID, leaderID, channelID, difficulty).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("create or get active abyss run: %w", err)
	}
	run, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, fmt.Errorf("abyss run %d was not returned after creation", id)
	}
	if run.Difficulty != difficulty || run.LeaderCharacterID != leaderID || run.ChannelID != channelID {
		return nil, fmt.Errorf("group already has an active abyss run with different settings")
	}
	return run, nil
}

func (r *AbyssDungeonRunRepository) GetByID(ctx context.Context, id int64) (*AbyssDungeonRun, error) {
	if id <= 0 {
		return nil, nil
	}
	row := r.db.pool.QueryRow(ctx, `
		select id, group_id, leader_character_id, channel_id, difficulty,
		       current_floor, status, progress, created_at, updated_at,
		       expires_at, completed_at
		from player.abyss_dungeon_runs
		where id = $1
	`, id)
	run, err := scanAbyssDungeonRun(row)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get abyss run: %w", err)
	}
	if err := r.loadMembers(ctx, run); err != nil {
		return nil, err
	}
	return run, nil
}

func (r *AbyssDungeonRunRepository) GetActiveByGroup(ctx context.Context, groupID int64) (*AbyssDungeonRun, error) {
	if groupID <= 0 {
		return nil, nil
	}
	var id int64
	err := r.db.pool.QueryRow(ctx, `
		select id from player.abyss_dungeon_runs
		where group_id=$1 and status='active' and expires_at > now()
		order by created_at desc limit 1
	`, groupID).Scan(&id)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get active abyss run by group: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *AbyssDungeonRunRepository) AddMember(ctx context.Context, runID, characterID int64) error {
	var added bool
	err := r.db.pool.QueryRow(ctx, `
		select player.upsert_abyss_dungeon_run_member($1,$2)
	`, runID, characterID).Scan(&added)
	if err != nil {
		return fmt.Errorf("add abyss run member: %w", err)
	}
	if !added {
		return ErrAbyssRunNotActive
	}
	return nil
}

func (r *AbyssDungeonRunRepository) UpdateProgress(ctx context.Context, runID int64, floor int, progress map[string]int, status string) error {
	if runID <= 0 || floor < 1 || floor > 4 || status == "" {
		return fmt.Errorf("invalid abyss progress update")
	}
	payload, err := json.Marshal(progress)
	if err != nil {
		return fmt.Errorf("marshal abyss progress: %w", err)
	}
	var updated bool
	err = r.db.pool.QueryRow(ctx, `
		select player.update_abyss_dungeon_run($1,$2,$3::jsonb,$4)
	`, runID, floor, string(payload), status).Scan(&updated)
	if err != nil {
		return fmt.Errorf("update abyss run progress: %w", err)
	}
	if !updated {
		return ErrAbyssRunNotActive
	}
	return nil
}

func (r *AbyssDungeonRunRepository) loadMembers(ctx context.Context, run *AbyssDungeonRun) error {
	rows, err := r.db.pool.Query(ctx, `
		select character_id, joined_at, last_seen_at, left_at
		from player.abyss_dungeon_run_members
		where run_id=$1 and left_at is null
		order by joined_at, character_id
	`, run.ID)
	if err != nil {
		return fmt.Errorf("load abyss run members: %w", err)
	}
	defer rows.Close()
	run.Members = make([]AbyssDungeonRunMember, 0)
	for rows.Next() {
		var member AbyssDungeonRunMember
		if err := rows.Scan(&member.CharacterID, &member.JoinedAt, &member.LastSeenAt, &member.LeftAt); err != nil {
			return fmt.Errorf("scan abyss run member: %w", err)
		}
		run.Members = append(run.Members, member)
	}
	return rows.Err()
}

type abyssRunScanner interface {
	Scan(dest ...interface{}) error
}

func scanAbyssDungeonRun(row abyssRunScanner) (*AbyssDungeonRun, error) {
	run := &AbyssDungeonRun{}
	var rawProgress []byte
	err := row.Scan(&run.ID, &run.GroupID, &run.LeaderCharacterID, &run.ChannelID,
		&run.Difficulty, &run.CurrentFloor, &run.Status, &rawProgress,
		&run.CreatedAt, &run.UpdatedAt, &run.ExpiresAt, &run.CompletedAt)
	if err != nil {
		return nil, err
	}
	run.Progress = make(map[string]int)
	if len(rawProgress) > 0 {
		if err := json.Unmarshal(rawProgress, &run.Progress); err != nil {
			return nil, fmt.Errorf("decode abyss run progress: %w", err)
		}
	}
	return run, nil
}
