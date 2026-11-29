// Open-sourced by BaoLT

package quest

import (
	"context"
	"encoding/json"
	"testing"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func newLoopBossTestNPCManager(t *testing.T, npcs []models.NpcTemplate) *gamedata.Manager {
	t.Helper()
	manager := gamedata.NewManager(nil, zap.NewNop())
	rows := make([]json.RawMessage, 0, len(npcs))
	for _, n := range npcs {
		rows = append(rows, mustQuestJSON(t, n))
	}
	if len(rows) > 0 {
		if err := manager.GetCache().LoadTable(models.TableNpc, rows); err != nil {
			t.Fatalf("load npc table: %v", err)
		}
	}
	return manager
}

func TestSummonLoopBoss_Gates(t *testing.T) {
	logger := zap.NewNop()
	npcTpl := models.NpcTemplate{ID: 1143, Name: "Phi Tac", Type: 19, PosX: 500, PosY: 600, ResCode: 12345}
	manager := newLoopBossTestNPCManager(t, []models.NpcTemplate{npcTpl})

	newSvc := func() (*Service, *fakeLoopRepo, *questTestQuestRepo) {
		questRepo := newQuestTestQuestRepo()
		loopRepo := newFakeLoopRepo()
		svc := NewService(questRepo, logger)
		svc.SetGameDataManager(manager)
		svc.SetLoopRepository(loopRepo)
		return svc, loopRepo, questRepo
	}

	t.Run("no_active_round_rejects", func(t *testing.T) {
		svc, _, _ := newSvc()
		if _, err := svc.SummonLoopBoss(context.Background(), 1, 2263, 3, 100, 100); err == nil {
			t.Fatalf("expected rejection with no active loop round")
		}
	})

	t.Run("wrong_active_round_rejects", func(t *testing.T) {
		svc, loopRepo, _ := newSvc()
		loopRepo.states[1] = map[int]*domainquest.LoopState{
			4: {CharacterID: 1, LoopID: 4, Active: true, ActiveQuestID: 9999},
		}
		if _, err := svc.SummonLoopBoss(context.Background(), 1, 2263, 3, 100, 100); err == nil {
			t.Fatalf("expected rejection when the active round does not pair with item 2263's quest")
		}
	})

	t.Run("objective_complete_rejects", func(t *testing.T) {
		svc, loopRepo, questRepo := newSvc()
		loopRepo.states[1] = map[int]*domainquest.LoopState{
			4: {CharacterID: 1, LoopID: 4, Active: true, ActiveQuestID: 4671},
		}
		progress := domainquest.NewQuestProgress(1, 4671, []domainquest.Objective{
			{Type: domainquest.ObjectiveKillMonster, Target: 775, Required: 1, Current: 1},
		})
		if err := questRepo.Save(context.Background(), progress); err != nil {
			t.Fatalf("save progress: %v", err)
		}
		if _, err := svc.SummonLoopBoss(context.Background(), 1, 2263, 3, 100, 100); err == nil {
			t.Fatalf("expected rejection once the round's kill objective is already complete")
		}
	})

	t.Run("happy_path_registers_summon_at_offset_position", func(t *testing.T) {
		svc, loopRepo, questRepo := newSvc()
		loopRepo.states[1] = map[int]*domainquest.LoopState{
			4: {CharacterID: 1, LoopID: 4, Active: true, ActiveQuestID: 4671},
		}
		progress := domainquest.NewQuestProgress(1, 4671, []domainquest.Objective{
			{Type: domainquest.ObjectiveKillMonster, Target: 775, Required: 1, Current: 0},
		})
		if err := questRepo.Save(context.Background(), progress); err != nil {
			t.Fatalf("save progress: %v", err)
		}

		summon, err := svc.SummonLoopBoss(context.Background(), 1, 2263, 3, 100, 100)
		if err != nil {
			t.Fatalf("SummonLoopBoss: %v", err)
		}
		if summon.NpcID != 1143 || summon.QuestID != 4671 || summon.MapID != 3 || summon.X != 180 || summon.Y != 100 {
			t.Fatalf("unexpected summon %+v", summon)
		}
	})
}

func TestActiveLoopBossForScene(t *testing.T) {
	logger := zap.NewNop()
	npcTplSummon := models.NpcTemplate{ID: 1143, Name: "Phi Tac", Type: 19, PosX: 500, PosY: 600, ResCode: 111}
	npcTplMapMode := models.NpcTemplate{ID: 2169, Name: "Vien Co Cu Thu", Type: 10, PosX: 1422, PosY: 578, ResCode: 222}
	manager := newLoopBossTestNPCManager(t, []models.NpcTemplate{npcTplSummon, npcTplMapMode})

	t.Run("summon_mode_returns_entry_only_on_registered_map", func(t *testing.T) {
		questRepo := newQuestTestQuestRepo()
		loopRepo := newFakeLoopRepo()
		svc := NewService(questRepo, logger)
		svc.SetGameDataManager(manager)
		svc.SetLoopRepository(loopRepo)

		loopRepo.states[1] = map[int]*domainquest.LoopState{
			4: {CharacterID: 1, LoopID: 4, Active: true, ActiveQuestID: 4671},
		}
		progress := domainquest.NewQuestProgress(1, 4671, []domainquest.Objective{
			{Type: domainquest.ObjectiveKillMonster, Target: 775, Required: 1, Current: 0},
		})
		if err := questRepo.Save(context.Background(), progress); err != nil {
			t.Fatalf("save progress: %v", err)
		}
		if _, err := svc.SummonLoopBoss(context.Background(), 1, 2263, 3, 100, 100); err != nil {
			t.Fatalf("SummonLoopBoss: %v", err)
		}

		entries := svc.ActiveLoopBossForScene(context.Background(), 1, 3)
		if len(entries) != 1 || entries[0].NpcID != 1143 || entries[0].PosX != 180 || entries[0].PosY != 100 {
			t.Fatalf("unexpected scene entries on registered map: %#v", entries)
		}

		if entries := svc.ActiveLoopBossForScene(context.Background(), 1, 99); len(entries) != 0 {
			t.Fatalf("expected no entries on an unregistered map, got %#v", entries)
		}
	})

	t.Run("map_mode_returns_entry_only_on_allowed_maps", func(t *testing.T) {
		questRepo := newQuestTestQuestRepo()
		loopRepo := newFakeLoopRepo()
		svc := NewService(questRepo, logger)
		svc.SetGameDataManager(manager)
		svc.SetLoopRepository(loopRepo)

		loopRepo.states[1] = map[int]*domainquest.LoopState{
			16: {CharacterID: 1, LoopID: 16, Active: true, ActiveQuestID: 7669},
		}
		progress := domainquest.NewQuestProgress(1, 7669, []domainquest.Objective{
			{Type: domainquest.ObjectiveKillMonster, Target: 1876, Required: 1, Current: 0},
		})
		if err := questRepo.Save(context.Background(), progress); err != nil {
			t.Fatalf("save progress: %v", err)
		}

		entries := svc.ActiveLoopBossForScene(context.Background(), 1, 27)
		if len(entries) != 1 || entries[0].NpcID != 2169 || entries[0].PosX != 1422 || entries[0].PosY != 578 {
			t.Fatalf("unexpected scene entries on allowed map: %#v", entries)
		}
		if entries := svc.ActiveLoopBossForScene(context.Background(), 1, 10); len(entries) != 0 {
			t.Fatalf("expected no entries on a map outside spec.Maps, got %#v", entries)
		}
	})

	t.Run("objective_complete_excludes_boss", func(t *testing.T) {
		questRepo := newQuestTestQuestRepo()
		loopRepo := newFakeLoopRepo()
		svc := NewService(questRepo, logger)
		svc.SetGameDataManager(manager)
		svc.SetLoopRepository(loopRepo)

		loopRepo.states[1] = map[int]*domainquest.LoopState{
			16: {CharacterID: 1, LoopID: 16, Active: true, ActiveQuestID: 7669},
		}
		progress := domainquest.NewQuestProgress(1, 7669, []domainquest.Objective{
			{Type: domainquest.ObjectiveKillMonster, Target: 1876, Required: 1, Current: 1},
		})
		if err := questRepo.Save(context.Background(), progress); err != nil {
			t.Fatalf("save progress: %v", err)
		}

		if entries := svc.ActiveLoopBossForScene(context.Background(), 1, 27); len(entries) != 0 {
			t.Fatalf("expected the boss to be excluded once its kill objective is complete, got %#v", entries)
		}
	})
}


func TestLoopBossSpec_200RoundPairs(t *testing.T) {
	cases := []struct {
		questID int
		npcID   int
		mapID   int
	}{
		{14001, 475, 3}, {14002, 473, 2}, {14003, 572, 2},
		{14004, 478, 15}, {14005, 487, 17}, {14006, 488, 17},
		{14007, 451, 26}, {14008, 460, 40}, {14009, 461, 40},
		{14010, 599, 41}, {14011, 512, 34}, {14012, 486, 33},
	}
	svc := NewService(newQuestTestQuestRepo(), zap.NewNop())
	for _, tc := range cases {
		spec, ok := svc.LoopBossSpec(tc.questID)
		if !ok { t.Fatalf("quest %d has no loop boss spec", tc.questID) }
		if spec.NpcID != tc.npcID || spec.ItemID != 0 || len(spec.Maps) != 1 || spec.Maps[0] != tc.mapID {
			t.Fatalf("quest %d spec = %+v, want NPC %d on map %d", tc.questID, spec, tc.npcID, tc.mapID)
		}
		if got, ok := svc.LoopBossNpcQuest(tc.npcID); !ok || got != tc.questID {
			t.Fatalf("NPC %d maps to quest %d (ok=%v), want %d", tc.npcID, got, ok, tc.questID)
		}
	}
}

func TestLoopChildIsFightable_AcceptsPairedBossWithoutMapSpawn(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	questTpl := models.QuestTemplate{ID: 14001, Type: 7}
	requireTpl := models.QuestRequireTemplate{ID: 1, Qid: 14001, Kind: 2, Type: 12, ItemID: 556, Num: 1}
	if err := manager.GetCache().LoadTable(models.TableQuest, []json.RawMessage{mustQuestJSON(t, questTpl)}); err != nil {
		t.Fatalf("load quest: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableQuestRequire, []json.RawMessage{mustQuestJSON(t, requireTpl)}); err != nil {
		t.Fatalf("load requirements: %v", err)
	}
	svc := NewService(newQuestTestQuestRepo(), zap.NewNop())
	svc.SetGameDataManager(manager)
	if manager.CreatureHasMapSpawn(556) {
		t.Fatalf("test fixture unexpectedly has a map spawn for creature 556")
	}
	if !svc.loopChildIsFightable(manager.GetQuest(14001)) {
		t.Fatalf("paired 200 Vòng boss round 14001 should be fightable without a map spawn")
	}
}


func TestLoopBossSpec_SpiritualityCultivationRounds(t *testing.T) {
	cases := []struct {
		questID int
		npcID   int
	}{
		{7661, 1158}, {7662, 1159}, {7663, 1160}, {7664, 1161}, {7665, 1162},
	}
	svc := NewService(newQuestTestQuestRepo(), zap.NewNop())
	for _, tc := range cases {
		spec, ok := svc.LoopBossSpec(tc.questID)
		if !ok {
			t.Fatalf("quest %d has no Spirituality boss pairing", tc.questID)
		}
		if spec.NpcID != tc.npcID || spec.ItemID != 0 || len(spec.Maps) != 1 || spec.Maps[0] != 200 {
			t.Fatalf("quest %d spec = %+v, want NPC %d on map 200", tc.questID, spec, tc.npcID)
		}
		if got, ok := svc.LoopBossNpcQuest(tc.npcID); !ok || got != tc.questID {
			t.Fatalf("NPC %d maps to quest %d (ok=%v), want %d", tc.npcID, got, ok, tc.questID)
		}
	}
}

func TestLoopChildIsFightable_AcceptsSpiritualityBossWithoutMapSpawn(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	questTpl := models.QuestTemplate{ID: 7661, Type: 7, SubType: "7-7"}
	requireTpl := models.QuestRequireTemplate{ID: 1, Qid: 7661, Kind: 2, Type: 12, ItemID: 801, Num: 1}
	if err := manager.GetCache().LoadTable(models.TableQuest, []json.RawMessage{mustQuestJSON(t, questTpl)}); err != nil {
		t.Fatalf("load quest: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableQuestRequire, []json.RawMessage{mustQuestJSON(t, requireTpl)}); err != nil {
		t.Fatalf("load requirements: %v", err)
	}
	svc := NewService(newQuestTestQuestRepo(), zap.NewNop())
	svc.SetGameDataManager(manager)
	if manager.CreatureHasMapSpawn(801) {
		t.Fatalf("test fixture unexpectedly has a map spawn for creature 801")
	}
	if !svc.loopChildIsFightable(manager.GetQuest(7661)) {
		t.Fatalf("paired Spirituality boss round 7661 should be fightable without a normal map spawn")
	}
}

func TestActiveLoopBossForScene_SpiritualityBossRound(t *testing.T) {
	npc := models.NpcTemplate{ID: 1158, Name: "Thượng Cổ Ma Thần", Type: 10, PosX: 1000, PosY: 1000, ResCode: 2060090200019}
	manager := newLoopBossTestNPCManager(t, []models.NpcTemplate{npc})
	questRepo := newQuestTestQuestRepo()
	loopRepo := newFakeLoopRepo()
	svc := NewService(questRepo, zap.NewNop())
	svc.SetGameDataManager(manager)
	svc.SetLoopRepository(loopRepo)
	loopRepo.states[1] = map[int]*domainquest.LoopState{
		7: {CharacterID: 1, LoopID: 7, Active: true, ActiveQuestID: 7661},
	}
	progress := domainquest.NewQuestProgress(1, 7661, []domainquest.Objective{
		{Type: domainquest.ObjectiveKillMonster, Target: 801, Required: 1, Current: 0},
	})
	if err := questRepo.Save(context.Background(), progress); err != nil {
		t.Fatalf("save progress: %v", err)
	}
	entries := svc.ActiveLoopBossForScene(context.Background(), 1, 200)
	if len(entries) != 1 || entries[0].NpcID != 1158 || entries[0].PosX != 1000 || entries[0].PosY != 1000 {
		t.Fatalf("unexpected Spirituality boss scene entries: %#v", entries)
	}
	if entries := svc.ActiveLoopBossForScene(context.Background(), 1, 199); len(entries) != 0 {
		t.Fatalf("expected no Spirituality boss outside map 200, got %#v", entries)
	}
}
