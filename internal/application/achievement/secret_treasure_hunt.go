package achievement

import (
    "context"
    "fmt"
    "regexp"
    "strconv"
    "strings"
    "time"

    domainachievement "mcgame-server/internal/domain/achievement"
    "mcgame-server/internal/gamedata/models"
)

var (
    sthTopRankPattern = regexp.MustCompile(`(?i)top\s+(\d+)`)
    sthPlaceRankPattern = regexp.MustCompile(`(?i)(\d+)\s*[ºª°]?\s* lugar`)
    sthMinutesPattern = regexp.MustCompile(`(?i)em\s+(\d+)\s+minutos?`)
)

// OnSecretTreasureHuntScoreRanked unlocks catalogue type-507 achievements
// whose sole requirement is type 60 (a placement in the score leaderboard).
// Call this only after a server-authoritative period has been finalized.
func (s *Service) OnSecretTreasureHuntScoreRanked(ctx context.Context, charID int64, rank int) error {
    if rank <= 0 {
        return fmt.Errorf("secret treasure hunt: invalid score rank")
    }
    return s.updateSecretTreasureHuntAchievement(ctx, charID, 60, rank)
}

// OnSecretTreasureHuntFinished unlocks catalogue type-507 achievements
// whose sole requirement is type 59 (finish within the stated number of minutes).
// Call this only with a server-measured duration after a verified run completion.
func (s *Service) OnSecretTreasureHuntFinished(ctx context.Context, charID int64, elapsedSeconds int) error {
    if elapsedSeconds <= 0 {
        return fmt.Errorf("secret treasure hunt: invalid elapsed time")
    }
    return s.updateSecretTreasureHuntAchievement(ctx, charID, 59, elapsedSeconds)
}

func secretTreasureHuntAchievementThreshold(description string, requirementType int) (int, bool) {
    var pattern *regexp.Regexp
    switch requirementType {
    case 60:
        if match := sthTopRankPattern.FindStringSubmatch(description); len(match) == 2 {
            value, err := strconv.Atoi(match[1])
            return value, err == nil && value > 0
        }
        pattern = sthPlaceRankPattern
    case 59:
        pattern = sthMinutesPattern
    default:
        return 0, false
    }
    match := pattern.FindStringSubmatch(description)
    if len(match) != 2 {
        return 0, false
    }
    value, err := strconv.Atoi(match[1])
    return value, err == nil && value > 0
}

func (s *Service) updateSecretTreasureHuntAchievement(ctx context.Context, charID int64, requirementType, value int) error {
    if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 {
        return nil
    }

    s.progressMu.Lock()
    defer s.progressMu.Unlock()

    rows, err := s.repo.GetProgressByCharacter(ctx, charID)
    if err != nil {
        return fmt.Errorf("load Secret Treasure Hunt achievement progress: %w", err)
    }
    existingByID := make(map[int64]*domainachievement.Progress, len(rows))
    for _, row := range rows {
        if row != nil {
            existingByID[row.AchievementID] = row
        }
    }

    requirementRows, err := s.repo.GetRequirementProgressByCharacter(ctx, charID)
    if err != nil {
        return fmt.Errorf("load Secret Treasure Hunt requirement progress: %w", err)
    }
    requirementByID := make(map[int64]*domainachievement.RequirementProgress, len(requirementRows))
    for _, row := range requirementRows {
        if row != nil {
            requirementByID[row.RequirementID] = row
        }
    }

    now := time.Now().UTC()
    for _, template := range s.gameDataManager.GetAllAchievements() {
        if template == nil || int(template.Enable) != 1 || int(template.Type) != 507 {
            continue
        }
        requirements := s.requirementsFor(template.ID)
        // The recovered Sirius catalogue has one requirement per STH achievement.
        // Skip unknown/multi-requirement templates rather than guessing AND/OR semantics.
        if len(requirements) != 1 || requirements[0] == nil || int(requirements[0].Type) != requirementType {
            continue
        }
        requirement := requirements[0]
        threshold, ok := secretTreasureHuntAchievementThreshold(template.Description, requirementType)
        if !ok {
            continue
        }

        qualifies := false
        switch requirementType {
        case 60:
            if strings.Contains(strings.ToLower(template.Description), "top") {
                qualifies = value <= threshold
            } else {
                qualifies = value == threshold
            }
        case 59:
            qualifies = value <= threshold*60
        }
        if !qualifies {
            continue
        }

        current := existingByID[template.ID]
        if current != nil && current.IsCompleted {
            continue
        }

        currentRequirement := requirementByID[int64(requirement.ID)]
        nextRequirement := &domainachievement.RequirementProgress{
            CharacterID: charID, AchievementID: template.ID, RequirementID: int64(requirement.ID),
            Progress: 1, Target: 1, IsCompleted: true, CompletedAt: &now,
        }
        if currentRequirement != nil {
            nextRequirement.Progress = currentRequirement.Progress
            nextRequirement.Target = currentRequirement.Target
            nextRequirement.IsCompleted = currentRequirement.IsCompleted
            nextRequirement.CompletedAt = currentRequirement.CompletedAt
            if !nextRequirement.IsCompleted {
                nextRequirement.Progress = 1
                nextRequirement.Target = 1
                nextRequirement.IsCompleted = true
                nextRequirement.CompletedAt = &now
            }
        }
        if nextRequirement.Target <= 0 {
            nextRequirement.Target = 1
        }
        if nextRequirement.Progress <= 0 {
            nextRequirement.Progress = 1
        }
        if nextRequirement.CompletedAt == nil {
            nextRequirement.CompletedAt = &now
        }
        if _, err := s.repo.UpsertRequirementProgress(ctx, nextRequirement); err != nil {
            return fmt.Errorf("update Secret Treasure Hunt requirement %d: %w", requirement.ID, err)
        }

        next := &domainachievement.Progress{
            CharacterID: charID, AchievementID: template.ID, Progress: 1, Target: 1,
            IsCompleted: true, CompletedAt: &now,
        }
        if current != nil {
            next.ID = current.ID
            next.IsClaimed = current.IsClaimed
            next.ClaimedAt = current.ClaimedAt
            if current.CompletedAt != nil {
                next.CompletedAt = current.CompletedAt
            }
        }
        updated, err := s.repo.UpsertProgress(ctx, next)
        if err != nil {
            return fmt.Errorf("update Secret Treasure Hunt achievement %d: %w", template.ID, err)
        }
        existingByID[template.ID] = updated
        if current == nil || !current.IsCompleted {
            s.announceUnlock(ctx, charID, template.ID, template.Name)
        }
    }
    return nil
}

