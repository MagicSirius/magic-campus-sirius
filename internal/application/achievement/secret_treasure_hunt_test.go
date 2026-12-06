package achievement

import (
    "context"
    "encoding/json"
    "testing"

    domainachievement "mcgame-server/internal/domain/achievement"
    "mcgame-server/internal/gamedata"
    "mcgame-server/internal/gamedata/models"

    "go.uber.org/zap"
)

func loadSecretTreasureHuntAchievementFixtures(t *testing.T) *gamedata.Manager {
    t.Helper()
    manager := gamedata.NewManager(nil, zap.NewNop())
    achievementRows := []json.RawMessage{
        mustAchievementJSON(t, models.AchievementTemplate{ID: 6401, Type: 507, Enable: 1, Name: "Novato Audaz", Description: "Top 10 em pontos de recompensa do evento Aventura no Reino Secreto"}),
        mustAchievementJSON(t, models.AchievementTemplate{ID: 6402, Type: 507, Enable: 1, Name: "Guerreiro Destemido", Description: "3º lugar em pontos de recompensa do evento Aventura no Reino Secreto"}),
        mustAchievementJSON(t, models.AchievementTemplate{ID: 6403, Type: 507, Enable: 1, Name: "Elite Audaz", Description: "2º lugar em pontos de recompensa do evento Aventura no Reino Secreto"}),
        mustAchievementJSON(t, models.AchievementTemplate{ID: 6404, Type: 507, Enable: 1, Name: "Rei da Aventura", Description: "1º lugar em pontos de recompensa do evento Aventura no Reino Secreto"}),
        mustAchievementJSON(t, models.AchievementTemplate{ID: 6405, Type: 507, Enable: 1, Name: "Aventura Veloz", Description: "Completar 1 partida de Aventura no Reino Secreto em 30 minutos"}),
        mustAchievementJSON(t, models.AchievementTemplate{ID: 6406, Type: 507, Enable: 1, Name: "Aventura Expressa", Description: "Completar 1 partida de Aventura no Reino Secreto em 20 minutos"}),
        mustAchievementJSON(t, models.AchievementTemplate{ID: 6407, Type: 507, Enable: 1, Name: "Extremamente Perigoso", Description: "Completar 1 partida de Aventura no Reino Secreto em 10 minutos"}),
        mustAchievementJSON(t, models.AchievementTemplate{ID: 6408, Type: 507, Enable: 1, Name: "Vento a Favor", Description: "Completar 1 partida de Aventura no Reino Secreto em 5 minutos"}),
    }
    requirementRows := []json.RawMessage{
        mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 726, Aid: 6401, Type: 60}),
        mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 727, Aid: 6402, Type: 60}),
        mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 728, Aid: 6403, Type: 60}),
        mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 729, Aid: 6404, Type: 60}),
        mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 730, Aid: 6405, Type: 59}),
        mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 731, Aid: 6406, Type: 59}),
        mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 732, Aid: 6407, Type: 59}),
        mustAchievementJSON(t, models.AchievementRequireTemplate{ID: 733, Aid: 6408, Type: 59}),
    }
    if err := manager.GetCache().LoadTable(models.TableAchievement, achievementRows); err != nil {
        t.Fatalf("load achievement table: %v", err)
    }
    if err := manager.GetCache().LoadTable(models.TableAchievementRequire, requirementRows); err != nil {
        t.Fatalf("load achievement requirements: %v", err)
    }
    return manager
}

func completedAchievementIDs(rows []*domainachievement.Progress) map[int64]bool {
    result := make(map[int64]bool)
    for _, row := range rows {
        if row != nil && row.IsCompleted {
            result[row.AchievementID] = true
        }
    }
    return result
}

func TestSecretTreasureHuntScoreRankUnlocksMatchingPlacementAchievements(t *testing.T) {
    repo := &achievementTestRepo{}
    notifier := &achievementTestNotifier{}
    service := NewService(repo, zap.NewNop())
    service.SetGameDataManager(loadSecretTreasureHuntAchievementFixtures(t))
    service.SetNotifier(notifier)

    if err := service.OnSecretTreasureHuntScoreRanked(context.Background(), 99, 3); err != nil {
        t.Fatalf("OnSecretTreasureHuntScoreRanked() error = %v", err)
    }
    got := completedAchievementIDs(repo.rows)
    for _, id := range []int64{6401, 6402} {
        if !got[id] {
            t.Errorf("achievement %d not completed for rank 3", id)
        }
    }
    for _, id := range []int64{6403, 6404, 6405, 6406, 6407, 6408} {
        if got[id] {
            t.Errorf("achievement %d unexpectedly completed for rank 3", id)
        }
    }
    if len(notifier.payloads) != 2 {
        t.Fatalf("unlock notifications = %d, want 2", len(notifier.payloads))
    }

    if err := service.OnSecretTreasureHuntScoreRanked(context.Background(), 99, 3); err != nil {
        t.Fatalf("duplicate OnSecretTreasureHuntScoreRanked() error = %v", err)
    }
    if len(notifier.payloads) != 2 {
        t.Fatalf("duplicate rank event emitted %d notifications, want 2 total", len(notifier.payloads))
    }
}

func TestSecretTreasureHuntFinishTimeUnlocksAllMetThresholds(t *testing.T) {
    repo := &achievementTestRepo{}
    notifier := &achievementTestNotifier{}
    service := NewService(repo, zap.NewNop())
    service.SetGameDataManager(loadSecretTreasureHuntAchievementFixtures(t))
    service.SetNotifier(notifier)

    if err := service.OnSecretTreasureHuntFinished(context.Background(), 99, 6*60); err != nil {
        t.Fatalf("OnSecretTreasureHuntFinished() error = %v", err)
    }
    got := completedAchievementIDs(repo.rows)
    for _, id := range []int64{6405, 6406, 6407} {
        if !got[id] {
            t.Errorf("achievement %d not completed for 6-minute run", id)
        }
    }
    if got[6408] {
        t.Error("5-minute achievement unexpectedly completed for 6-minute run")
    }
    if len(repo.requirementRows) != 3 {
        t.Fatalf("requirement progress rows = %d, want 3", len(repo.requirementRows))
    }
    if len(notifier.payloads) != 3 {
        t.Fatalf("unlock notifications = %d, want 3", len(notifier.payloads))
    }
}

func TestSecretTreasureHuntRejectsInvalidRankAndElapsedTime(t *testing.T) {
    service := NewService(&achievementTestRepo{}, zap.NewNop())
    service.SetGameDataManager(loadSecretTreasureHuntAchievementFixtures(t))
    if err := service.OnSecretTreasureHuntScoreRanked(context.Background(), 99, 0); err == nil {
        t.Fatal("rank 0 should be rejected")
    }
    if err := service.OnSecretTreasureHuntFinished(context.Background(), 99, 0); err == nil {
        t.Fatal("zero elapsed time should be rejected")
    }
}
