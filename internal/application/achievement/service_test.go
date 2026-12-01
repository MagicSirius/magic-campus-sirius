// Open-sourced by BaoLT

package achievement

import (
	"context"
	"encoding/json"
	"testing"
	"strings"
	"time"

	domainachievement "mcgame-server/internal/domain/achievement"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	domainchar "mcgame-server/internal/domain/character"

	"go.uber.org/zap"
)

type achievementTestRepo struct {
	rows            []*domainachievement.Progress
	requirementRows []*domainachievement.RequirementProgress
	claimedIDs      []int64
	retroactiveUnlocks []*domainachievement.RetroactiveUnlock
	backfillCalls int
}

func (r *achievementTestRepo) GetProgressByCharacter(ctx context.Context, characterID int64) ([]*domainachievement.Progress, error) {
	return r.rows, nil
}

func (r *achievementTestRepo) BackfillCharacter(ctx context.Context, characterID int64) ([]*domainachievement.RetroactiveUnlock, error) {
	r.backfillCalls++
	return r.retroactiveUnlocks, nil
}

func (r *achievementTestRepo) GetRequirementProgressByCharacter(ctx context.Context, characterID int64) ([]*domainachievement.RequirementProgress, error) {
	return r.requirementRows, nil
}

func (r *achievementTestRepo) UpsertRequirementProgress(ctx context.Context, progress *domainachievement.RequirementProgress) (*domainachievement.RequirementProgress, error) {
	for i, row := range r.requirementRows {
		if row != nil && row.RequirementID == progress.RequirementID {
			r.requirementRows[i] = progress
			return progress, nil
		}
	}
	r.requirementRows = append(r.requirementRows, progress)
	return progress, nil
}

func (r *achievementTestRepo) UpsertProgress(ctx context.Context, progress *domainachievement.Progress) (*domainachievement.Progress, error) {
	for i, row := range r.rows {
		if row != nil && row.AchievementID == progress.AchievementID {
			r.rows[i] = progress
			return progress, nil
		}
	}
	r.rows = append(r.rows, progress)
	return progress, nil
}

func (r *achievementTestRepo) MarkCompleted(ctx context.Context, characterID, achievementID int64, completedAt time.Time) (*domainachievement.Progress, error) {
	return nil, nil
}

func (r *achievementTestRepo) MarkClaimed(ctx context.Context, characterID, achievementID int64, claimedAt time.Time) (*domainachievement.Progress, error) {
	r.claimedIDs = append(r.claimedIDs, achievementID)
	for _, row := range r.rows {
		if row == nil || row.AchievementID != achievementID {
			continue
		}
		row.IsClaimed = true
		row.ClaimedAt = &claimedAt
		return row, nil
	}
	return nil, nil
}

func (r *achievementTestRepo) ListClaimedCounts(ctx context.Context, characterID int64) (map[int64]int, error) {
	return nil, nil
}

func TestLoadSnapshotBuildsClientMaps(t *testing.T) {
	now := time.Date(2026, 4, 21, 10, 0, 0, 0, time.UTC)
	manager := gamedata.NewManager(nil, zap.NewNop())

	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 1001, Award: 5}),
		mustAchievementJSON(t, models.AchievementTemplate{ID: 1002, Award: 7}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 1, Aid: 1001, Num: 10}),
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 2, Aid: 1002, Num: 8}),
	}

	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement require table: %v", err)
	}

	repo := &achievementTestRepo{rows: []*domainachievement.Progress{
		{
			ID:            1,
			CharacterID:   99,
			AchievementID: 1001,
			Progress:      10,
			Target:        0,
			IsCompleted:   true,
			IsClaimed:     true,
			CompletedAt:   &now,
		},
		{
			ID:            2,
			CharacterID:   99,
			AchievementID: 1002,
			Progress:      3,
			Target:        0,
			IsCompleted:   false,
			IsClaimed:     false,
		},
	}}

	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)

	snapshot, err := service.LoadSnapshot(context.Background(), 99)
	if err != nil {
		t.Fatalf("LoadSnapshot() error = %v", err)
	}

	if got := snapshot.AchievementPoints; got != 5 {
		t.Fatalf("AchievementPoints = %d, want 5", got)
	}
	if got := snapshot.AchieveLog["1001"]; got != now.UnixMilli() {
		t.Fatalf("AchieveLog[1001] = %v, want %d", got, now.UnixMilli())
	}
	if got := snapshot.TakeAchieveAwardLog["1001"]; got != 1 {
		t.Fatalf("TakeAchieveAwardLog[1001] = %v, want 1", got)
	}

	progressEntry, ok := snapshot.AchieveReqLog["2"].(map[string]interface{})
	if !ok {
		t.Fatalf("AchieveReqLog[2] type = %T, want map[string]interface{}", snapshot.AchieveReqLog["2"])
	}
	if got := progressEntry["done"]; got != 8 {
		t.Fatalf("AchieveReqLog[2][done] = %v, want 8", got)
	}
	if got := progressEntry["progress"]; got != 3 {
		t.Fatalf("AchieveReqLog[2][progress] = %v, want 3", got)
	}
}


type achievementTestNotifier struct {
	characterIDs []int64
	methods      []string
	payloads     []interface{}
	globalMethods []string
	globalPayloads []interface{}
}

func (n *achievementTestNotifier) BroadcastToCharacter(characterID int64, method string, payload interface{}) error {
	n.characterIDs = append(n.characterIDs, characterID)
	n.methods = append(n.methods, method)
	n.payloads = append(n.payloads, payload)
	return nil
}

func (n *achievementTestNotifier) BroadcastToAll(method string, payload interface{}) {
	n.globalMethods = append(n.globalMethods, method)
	n.globalPayloads = append(n.globalPayloads, payload)
}

type achievementTestCharacterNames struct { name string }

func (r achievementTestCharacterNames) FindByID(ctx context.Context, characterID int64) (*domainchar.Character, error) {
	return &domainchar.Character{ID: characterID, Name: r.name}, nil
}

func TestQuestFinishedUnlocksCumulativeQuestAchievement(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 5042, Award: 10, Type: 504, Enable: 1, Name: "Mestre das Missões"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 248, Aid: 5042, Type: 1, Name: "Số lượng nhiệm vụ hoàn thành", Num: 2}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement requirements: %v", err)
	}

	repo := &achievementTestRepo{}
	notifier := &achievementTestNotifier{}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)

	if err := service.OnQuestFinished(context.Background(), 99, 7001); err != nil {
		t.Fatalf("first OnQuestFinished() error = %v", err)
	}
	if len(notifier.payloads) != 0 {
		t.Fatalf("announcements after first quest = %d, want 0", len(notifier.payloads))
	}
	if err := service.OnQuestFinished(context.Background(), 99, 7002); err != nil {
		t.Fatalf("second OnQuestFinished() error = %v", err)
	}

	if len(repo.rows) != 1 || !repo.rows[0].IsCompleted || repo.rows[0].Progress != 2 {
		t.Fatalf("persisted progress = %#v, want completed progress 2", repo.rows)
	}
	if len(notifier.payloads) != 1 {
		t.Fatalf("announcements = %d, want exactly 1", len(notifier.payloads))
	}
	if notifier.methods[0] != "onSystemMidMsgOrNote" {
		t.Fatalf("announcement method = %q, want onSystemMidMsgOrNote", notifier.methods[0])
	}
	if !strings.Contains(notifier.payloads[0].(string), "Você desbloqueou a conquista") || !strings.Contains(notifier.payloads[0].(string), "Mestre das Missões") {
		t.Fatalf("announcement = %v", notifier.payloads[0])
	}

	// Further quest completions must not announce an already completed achievement again.
	if err := service.OnQuestFinished(context.Background(), 99, 7003); err != nil {
		t.Fatalf("third OnQuestFinished() error = %v", err)
	}
	if len(notifier.payloads) != 1 {
		t.Fatalf("announcements after third quest = %d, want 1", len(notifier.payloads))
	}
}

func TestMonsterKilledTracksEachRequirementBeforeUnlockingMultiBossAchievement(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 5005, Type: 501, Enable: 1, Name: "Cuộc Chiến Tử Vong"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 201, Aid: 5005, Type: 0, Name: "Tà Thần"}),
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 202, Aid: 5005, Type: 0, Name: "Tử Thần"}),
	}
	creatureRows := []json.RawMessage{
		mustAchievementJSON(t, models.CreatureTemplate{ID: 9001, Name: "Tà Thần"}),
		mustAchievementJSON(t, models.CreatureTemplate{ID: 9002, Name: "Tử Thần"}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement requirements: %v", err)
	}
	if err := manager.GetCache().LoadTable("TBL_CREATURE", creatureRows); err != nil {
		t.Fatalf("load creature table: %v", err)
	}

	repo := &achievementTestRepo{}
	notifier := &achievementTestNotifier{}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)

	if err := service.OnMonsterKilled(context.Background(), 99, 9001, 1); err != nil {
		t.Fatalf("first OnMonsterKilled() error = %v", err)
	}
	if len(repo.requirementRows) != 1 || repo.requirementRows[0].RequirementID != 201 || !repo.requirementRows[0].IsCompleted {
		t.Fatalf("first boss requirement progress = %#v, want only requirement 201 completed", repo.requirementRows)
	}
	if len(repo.rows) != 1 || repo.rows[0].IsCompleted || repo.rows[0].Progress != 1 || repo.rows[0].Target != 2 {
		t.Fatalf("achievement after first boss = %#v, want incomplete 1/2", repo.rows)
	}
	if len(notifier.payloads) != 0 {
		t.Fatalf("announcements after first boss = %#v, want none", notifier.payloads)
	}
	snapshot, err := service.LoadSnapshot(context.Background(), 99)
	if err != nil {
		t.Fatalf("LoadSnapshot() after first boss error = %v", err)
	}
	firstRequirement, ok := snapshot.AchieveReqLog["201"].(map[string]interface{})
	if !ok || firstRequirement["progress"] != 1 || firstRequirement["done"] != 1 {
		t.Fatalf("first boss requirement snapshot = %#v, want 1/1", snapshot.AchieveReqLog["201"])
	}
	secondRequirement, ok := snapshot.AchieveReqLog["202"].(map[string]interface{})
	if !ok || secondRequirement["progress"] != 0 || secondRequirement["done"] != 1 {
		t.Fatalf("second boss requirement snapshot = %#v, want 0/1", snapshot.AchieveReqLog["202"])
	}

	if err := service.OnMonsterKilled(context.Background(), 99, 9002, 1); err != nil {
		t.Fatalf("second OnMonsterKilled() error = %v", err)
	}
	if len(repo.requirementRows) != 2 {
		t.Fatalf("requirement rows after second boss = %d, want 2", len(repo.requirementRows))
	}
	if len(repo.rows) != 1 || !repo.rows[0].IsCompleted || repo.rows[0].Progress != 2 || repo.rows[0].Target != 2 {
		t.Fatalf("achievement after second boss = %#v, want completed 2/2", repo.rows)
	}
	if len(notifier.payloads) != 1 || !strings.Contains(notifier.payloads[0].(string), "Você desbloqueou a conquista") || !strings.Contains(notifier.payloads[0].(string), "Cuộc Chiến Tử Vong") {
		t.Fatalf("unlock notifications = %#v, want exactly one", notifier.payloads)
	}
}

func TestMonsterKilledCompletesGroupedBossRequirementsFromPrerequisiteAchievements(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 5004, Type: 501, Enable: 1, Name: "Thần Ma Bất Phân"}),
		mustAchievementJSON(t, models.AchievementTemplate{ID: 5013, Type: 501, Enable: 1, Name: "Vượt Qua Tất Cả"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 193, Aid: 5004, Type: 0, Name: "Ma Thần"}),
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 194, Aid: 5013, Type: 15, Name: "Đánh bại tứ thần"}),
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 195, Aid: 5013, Type: 15, Name: "Đánh bại tứ ma"}),
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 196, Aid: 5013, Type: 0, Name: "Ác Thần"}),
	}
	creatureRows := []json.RawMessage{
		mustAchievementJSON(t, models.CreatureTemplate{ID: 9004, Name: "Ma Thần"}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement requirements: %v", err)
	}
	if err := manager.GetCache().LoadTable("TBL_CREATURE", creatureRows); err != nil {
		t.Fatalf("load creature table: %v", err)
	}

	repo := &achievementTestRepo{
		rows: []*domainachievement.Progress{
			{CharacterID: 99, AchievementID: 5001, Progress: 1, Target: 1, IsCompleted: true},
			{CharacterID: 99, AchievementID: 5002, Progress: 1, Target: 1, IsCompleted: true},
			{CharacterID: 99, AchievementID: 5003, Progress: 1, Target: 1, IsCompleted: true},
			{CharacterID: 99, AchievementID: 5006, Progress: 1, Target: 1, IsCompleted: true},
			{CharacterID: 99, AchievementID: 5007, Progress: 1, Target: 1, IsCompleted: true},
			{CharacterID: 99, AchievementID: 5008, Progress: 1, Target: 1, IsCompleted: true},
			{CharacterID: 99, AchievementID: 5009, Progress: 1, Target: 1, IsCompleted: true},
		},
		requirementRows: []*domainachievement.RequirementProgress{
			{CharacterID: 99, AchievementID: 5013, RequirementID: 196, Progress: 1, Target: 1, IsCompleted: true},
		},
	}
	notifier := &achievementTestNotifier{}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)

	if err := service.OnMonsterKilled(context.Background(), 99, 9004, 1); err != nil {
		t.Fatalf("OnMonsterKilled() error = %v", err)
	}
	var parent *domainachievement.Progress
	for _, row := range repo.rows {
		if row != nil && row.AchievementID == 5013 {
			parent = row
			break
		}
	}
	if parent == nil || !parent.IsCompleted || parent.Progress != 9 || parent.Target != 9 {
		t.Fatalf("grouped parent achievement = %#v, want completed 9/9", parent)
	}
	groupProgress := map[int64]*domainachievement.RequirementProgress{}
	for _, row := range repo.requirementRows {
		if row != nil {
			groupProgress[row.RequirementID] = row
		}
	}
	for _, id := range []int64{194, 195} {
		row := groupProgress[id]
		if row == nil || !row.IsCompleted || row.Progress != 4 || row.Target != 4 {
			t.Fatalf("group requirement %d = %#v, want completed 4/4", id, row)
		}
	}
	snapshot, err := service.LoadSnapshot(context.Background(), 99)
	if err != nil {
		t.Fatalf("LoadSnapshot() error = %v", err)
	}
	for _, id := range []string{"194", "195"} {
		value, ok := snapshot.AchieveReqLog[id].(map[string]interface{})
		if !ok || value["done"] != 4 || value["progress"] != 4 {
			t.Fatalf("group requirement %s snapshot = %#v, want 4/4", id, snapshot.AchieveReqLog[id])
		}
	}
}

func TestMonsterKilledSkipsBossAchievementsWithUnsupportedGroupedRequirements(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 5013, Type: 501, Enable: 1, Name: "Vượt Qua Tất Cả"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 324, Aid: 5013, Type: 15, Name: "Defeat four gods"}),
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 326, Aid: 5013, Type: 0, Name: "Ác Thần"}),
	}
	creatureRows := []json.RawMessage{
		mustAchievementJSON(t, models.CreatureTemplate{ID: 9003, Name: "Ác Thần"}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement requirements: %v", err)
	}
	if err := manager.GetCache().LoadTable("TBL_CREATURE", creatureRows); err != nil {
		t.Fatalf("load creature table: %v", err)
	}

	repo := &achievementTestRepo{}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	if err := service.OnMonsterKilled(context.Background(), 99, 9003, 1); err != nil {
		t.Fatalf("OnMonsterKilled() error = %v", err)
	}
	if len(repo.rows) != 0 {
		t.Fatalf("parent achievement progress = %#v, want no completion while grouped requirement is unsupported", repo.rows)
	}
	if len(repo.requirementRows) != 1 || repo.requirementRows[0].RequirementID != 326 || !repo.requirementRows[0].IsCompleted {
		t.Fatalf("direct boss requirement progress = %#v, want only direct requirement 326 completed", repo.requirementRows)
	}
}

func TestLevelUpUnlocksReachedLevelMilestone(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 1001, Award: 10, Type: 101, Enable: 1, Name: "Sơ Nhập Giang Hồ", Description: "Cấp độ người chơi đạt cấp 10"}),
		mustAchievementJSON(t, models.AchievementTemplate{ID: 1002, Award: 20, Type: 101, Enable: 1, Name: "Tài Năng Xuất Hiện", Description: "Cấp độ người chơi đạt cấp 50"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 1, Aid: 1001, Type: 4}),
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 2, Aid: 1002, Type: 4}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement requirements: %v", err)
	}

	repo := &achievementTestRepo{}
	notifier := &achievementTestNotifier{}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)

	if err := service.OnLevelUp(context.Background(), 99, 9, 10); err != nil {
		t.Fatalf("OnLevelUp() error = %v", err)
	}
	if len(repo.rows) != 2 {
		t.Fatalf("persisted level progress rows = %d, want 2", len(repo.rows))
	}
	var level10, level50 *domainachievement.Progress
	for _, row := range repo.rows {
		switch row.AchievementID {
		case 1001:
			level10 = row
		case 1002:
			level50 = row
		}
	}
	if level10 == nil || !level10.IsCompleted || level10.Progress != 10 {
		t.Fatalf("level 10 progress = %#v, want completed at 10", level10)
	}
	if level50 == nil || level50.IsCompleted || level50.Progress != 10 || level50.Target != 50 {
		t.Fatalf("level 50 progress = %#v, want 10/50 incomplete", level50)
	}
	if len(notifier.payloads) != 1 || !strings.Contains(notifier.payloads[0].(string), "Você desbloqueou a conquista") || !strings.Contains(notifier.payloads[0].(string), "Sơ Nhập Giang Hồ") {
		t.Fatalf("level unlock notifications = %#v", notifier.payloads)
	}
}

func TestBattleEndedTracksVictoryAchievement(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 4001, Award: 5, Type: 401, Enable: 1, Name: "Thắng Lợi"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 151, Aid: 4001, Type: 26, Name: "Số lần thắng lợi", Num: 2}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement requirements: %v", err)
	}

	repo := &achievementTestRepo{}
	notifier := &achievementTestNotifier{}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)

	if err := service.OnBattleEnded(context.Background(), 99, 3, false); err != nil {
		t.Fatalf("arena loss OnBattleEnded() error = %v", err)
	}
	if err := service.OnBattleEnded(context.Background(), 99, 1, true); err != nil {
		t.Fatalf("non-arena win OnBattleEnded() error = %v", err)
	}
	if len(repo.rows) != 0 {
		t.Fatalf("progress after loss/non-arena win = %d rows, want 0", len(repo.rows))
	}
	for i := 0; i < 2; i++ {
		if err := service.OnBattleEnded(context.Background(), 99, 3, true); err != nil {
			t.Fatalf("arena win %d OnBattleEnded() error = %v", i+1, err)
		}
	}
	if len(repo.rows) != 1 || !repo.rows[0].IsCompleted || repo.rows[0].Progress != 2 {
		t.Fatalf("persisted victory progress = %#v, want completed progress 2", repo.rows)
	}
	if len(notifier.payloads) != 1 || !strings.Contains(notifier.payloads[0].(string), "Você desbloqueou a conquista") || !strings.Contains(notifier.payloads[0].(string), "Thắng Lợi") {
		t.Fatalf("victory unlock notifications = %#v", notifier.payloads)
	}
}

func TestMonsterKilledUnlocksMatchingBossAchievement(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 5001, Award: 30, Type: 501, Enable: 1, Name: "Caçador de Chefes"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 190, Aid: 5001, Type: 0, Name: "Tà Thần", Num: 0}),
	}
	creatureRows := []json.RawMessage{
		mustAchievementJSON(t, models.CreatureTemplate{ID: 9001, Name: "Tà Thần"}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement requirements: %v", err)
	}
	if err := manager.GetCache().LoadTable("TBL_CREATURE", creatureRows); err != nil {
		t.Fatalf("load creature table: %v", err)
	}

	repo := &achievementTestRepo{}
	notifier := &achievementTestNotifier{}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)

	if err := service.OnMonsterKilled(context.Background(), 99, 9001, 1); err != nil {
		t.Fatalf("OnMonsterKilled() error = %v", err)
	}
	if len(repo.rows) != 1 || !repo.rows[0].IsCompleted || repo.rows[0].Progress != 1 {
		t.Fatalf("persisted boss progress = %#v, want completed progress 1", repo.rows)
	}
	if len(notifier.payloads) != 1 || !strings.Contains(notifier.payloads[0].(string), "Você desbloqueou a conquista") || !strings.Contains(notifier.payloads[0].(string), "Caçador de Chefes") {
		t.Fatalf("boss unlock notifications = %#v", notifier.payloads)
	}
}

func TestClaimRewardMarksCompletedAchievementClaimed(t *testing.T) {
	repo := &achievementTestRepo{rows: []*domainachievement.Progress{{
		ID:            1,
		CharacterID:   99,
		AchievementID: 1008,
		Progress:      1,
		Target:        1,
		IsCompleted:   true,
		IsClaimed:     false,
	}}}

	service := NewService(repo, zap.NewNop())
	result, err := service.ClaimReward(context.Background(), 99, 1008)
	if err != nil {
		t.Fatalf("ClaimReward() error = %v", err)
	}
	if result.AchievementID != 1008 {
		t.Fatalf("AchievementID = %d, want 1008", result.AchievementID)
	}
	if result.ClaimCount != 1 {
		t.Fatalf("ClaimCount = %d, want 1", result.ClaimCount)
	}
	if len(repo.claimedIDs) != 1 || repo.claimedIDs[0] != 1008 {
		t.Fatalf("claimedIDs = %#v, want [1008]", repo.claimedIDs)
	}
	if !repo.rows[0].IsClaimed {
		t.Fatalf("progress row should be marked claimed")
	}
}

func TestClaimRewardRejectsAlreadyClaimedAchievement(t *testing.T) {
	repo := &achievementTestRepo{rows: []*domainachievement.Progress{{
		ID:            1,
		CharacterID:   99,
		AchievementID: 1021,
		Progress:      1,
		Target:        1,
		IsCompleted:   true,
		IsClaimed:     true,
	}}}

	service := NewService(repo, zap.NewNop())
	_, err := service.ClaimReward(context.Background(), 99, 1021)
	if err == nil {
		t.Fatalf("ClaimReward() error = nil, want already claimed error")
	}
	if len(repo.claimedIDs) != 0 {
		t.Fatalf("claimedIDs = %#v, want empty", repo.claimedIDs)
	}
}

func mustAchievementJSON(t *testing.T, value interface{}) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	return data
}


func TestLevelUpParsesPortugueseAchievementDescriptions(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 1001, Type: 101, Enable: 1, Name: "Primeiros Passos", Description: "Nível do personagem atinge o nível 10"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 1, Aid: 1001, Type: 4, Name: "Nível"}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
		t.Fatalf("load achievement table: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
		t.Fatalf("load achievement requirements: %v", err)
	}
	repo := &achievementTestRepo{}
	notifier := &achievementTestNotifier{}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)

	if err := service.OnLevelUp(context.Background(), 99, 9, 10); err != nil {
		t.Fatalf("OnLevelUp() error = %v", err)
	}
	if len(repo.rows) != 1 || !repo.rows[0].IsCompleted || repo.rows[0].Progress != 10 || repo.rows[0].Target != 10 {
		t.Fatalf("persisted level achievement = %#v, want completed 10/10", repo.rows)
	}
	if len(notifier.payloads) != 1 || !strings.Contains(notifier.payloads[0].(string), "Você desbloqueou a conquista") || !strings.Contains(notifier.payloads[0].(string), "Primeiros Passos") {
		t.Fatalf("unlock notifications = %#v, want exactly one Portuguese announcement", notifier.payloads)
	}
}



func TestBlueAchievementBroadcastsGlobalAnnouncement(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 1001, Award: 5, Type: 101, Enable: 1, Color: 2, Name: "Talento em Ascensão", Description: "Personagem atinge o nível 10"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 1, Aid: 1001, Type: 4, Num: 10}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil { t.Fatalf("load achievement table: %v", err) }
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil { t.Fatalf("load achievement requirements: %v", err) }
	notifier := &achievementTestNotifier{}
	service := NewService(&achievementTestRepo{}, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)
	service.SetGlobalNotifier(notifier)
	service.SetCharacterNameResolver(achievementTestCharacterNames{name: "Sthellyn"})
	if err := service.OnLevelUp(context.Background(), 99, 9, 10); err != nil { t.Fatalf("OnLevelUp() error = %v", err) }
	if len(notifier.globalPayloads) != 1 { t.Fatalf("global announcements = %#v, want exactly one", notifier.globalPayloads) }
	if notifier.globalMethods[0] != "onSystemSay" { t.Fatalf("global method = %q, want onSystemSay", notifier.globalMethods[0]) }
	announcement, ok := notifier.globalPayloads[0].(string)
	if !ok {
		t.Fatalf("global announcement payload type = %T, want string", notifier.globalPayloads[0])
	}
	if !strings.Contains(announcement, "Parabéns! Sthellyn desbloqueou a conquista") ||
		!strings.Contains(announcement, `<a href="event:L_ACH|1001|Talento em Ascensão">[Talento em Ascensão]</a>`) {
		t.Fatalf("global announcement is missing the clickable achievement link: %s", announcement)
	}
	if len(notifier.methods) != 1 || notifier.methods[0] != "onSystemMidMsgOrNote" || notifier.characterIDs[0] != 99 {
		t.Fatalf("blue achievement should also send a private AVISO; methods = %#v", notifier.methods)
	}
	privateMessage, ok := notifier.payloads[0].(string)
	if !ok || !strings.Contains(privateMessage, `event:L_ACH|1001|Talento em Ascensão`) || !strings.Contains(privateMessage, "Você desbloqueou a conquista") {
		t.Fatalf("blue private AVISO does not match the required clickable format: %v", notifier.payloads[0])
	}
}

func TestGreenAchievementDoesNotBroadcastGlobally(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 1001, Type: 101, Enable: 1, Color: 1, Name: "Primeiros Passos", Description: "Personagem atinge o nível 10"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 1, Aid: 1001, Type: 4, Num: 10}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil { t.Fatalf("load achievement table: %v", err) }
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil { t.Fatalf("load achievement requirements: %v", err) }
	notifier := &achievementTestNotifier{}
	service := NewService(&achievementTestRepo{}, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)
	service.SetGlobalNotifier(notifier)
	service.SetCharacterNameResolver(achievementTestCharacterNames{name: "Sthellyn"})
	if err := service.OnLevelUp(context.Background(), 99, 9, 10); err != nil { t.Fatalf("OnLevelUp() error = %v", err) }
	if len(notifier.globalPayloads) != 0 { t.Fatalf("global announcements = %#v, want none for green achievements", notifier.globalPayloads) }
	if len(notifier.methods) != 1 || notifier.methods[0] != "onSystemMidMsgOrNote" || notifier.characterIDs[0] != 99 {
		t.Fatalf("green achievement should send exactly one private AVISO and no chat/global message; methods = %#v", notifier.methods)
	}
	localMessage, ok := notifier.payloads[0].(string)
	if !ok || !strings.Contains(localMessage, `event:L_ACH|1001|Primeiros Passos`) || !strings.Contains(localMessage, "Você desbloqueou a conquista") {
		t.Fatalf("green private AVISO does not match the required clickable format: %v", notifier.payloads[0])
	}
}


func TestWhiteAchievementAppearsOnlyInUnlockingPlayersChat(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	achievementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementTemplate{ID: 1002, Type: 101, Enable: 1, Color: 0, Name: "Primeiro Contato", Description: "Personagem atinge o nível 10"}),
	}
	requirementRows := []json.RawMessage{
		mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 2, Aid: 1002, Type: 4, Num: 10}),
	}
	if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil { t.Fatalf("load achievement table: %v", err) }
	if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil { t.Fatalf("load achievement requirements: %v", err) }
	notifier := &achievementTestNotifier{}
	service := NewService(&achievementTestRepo{}, zap.NewNop())
	service.SetGameDataManager(manager)
	service.SetNotifier(notifier)
	service.SetGlobalNotifier(notifier)
	if err := service.OnLevelUp(context.Background(), 100, 9, 10); err != nil { t.Fatalf("OnLevelUp() error = %v", err) }
	if len(notifier.globalPayloads) != 0 { t.Fatalf("white achievement must not be broadcast globally: %#v", notifier.globalPayloads) }
	if len(notifier.methods) != 1 || notifier.methods[0] != "onSystemMidMsgOrNote" || notifier.characterIDs[0] != 100 {
		t.Fatalf("white achievement should send exactly one private AVISO and no chat/global message; methods = %#v", notifier.methods)
	}
	privateMessage, ok := notifier.payloads[0].(string)
	if !ok || !strings.Contains(privateMessage, `event:L_ACH|1002|Primeiro Contato`) || !strings.Contains(privateMessage, "Você desbloqueou a conquista") {
		t.Fatalf("white private AVISO does not match the required clickable format: %v", notifier.payloads[0])
	}
}

func TestOnLoginAnnouncesOnlyNewRetroactiveUnlocks(t *testing.T) {
	repo := &achievementTestRepo{
		retroactiveUnlocks: []*domainachievement.RetroactiveUnlock{
			{AchievementID: 1001, Name: "Primeiros Passos"},
			{AchievementID: 1002, Name: "Talento em Ascensão"},
			{AchievementID: 0, Name: "Entrada inválida"},
			{AchievementID: 1003, Name: ""},
		},
	}
	notifier := &achievementTestNotifier{}
	service := NewService(repo, zap.NewNop())
	service.SetNotifier(notifier)

	if err := service.OnLogin(context.Background(), 99); err != nil {
		t.Fatalf("OnLogin() error = %v", err)
	}
	if repo.backfillCalls != 1 {
		t.Fatalf("backfill calls = %d, want 1", repo.backfillCalls)
	}
	if len(notifier.payloads) != 2 {
		t.Fatalf("announcements = %#v, want exactly two valid new unlocks", notifier.payloads)
	}
	if !strings.Contains(notifier.payloads[0].(string), "Você desbloqueou a conquista") || !strings.Contains(notifier.payloads[0].(string), "Primeiros Passos") ||
		!strings.Contains(notifier.payloads[1].(string), "Você desbloqueou a conquista") || !strings.Contains(notifier.payloads[1].(string), "Talento em Ascensão") {
		t.Fatalf("announcements = %#v", notifier.payloads)
	}
}

func TestOnLoginSkipsInvalidCharacter(t *testing.T) {
	repo := &achievementTestRepo{}
	service := NewService(repo, zap.NewNop())
	if err := service.OnLogin(context.Background(), 0); err != nil {
		t.Fatalf("OnLogin() error = %v", err)
	}
	if repo.backfillCalls != 0 {
		t.Fatalf("backfill calls = %d, want 0", repo.backfillCalls)
	}
}
