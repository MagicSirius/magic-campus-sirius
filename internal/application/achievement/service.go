// Open-sourced by BaoLT

// Achievement service loads client-facing progress snapshots and tracks event-driven progress.
package achievement

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	appevents "mcgame-server/internal/application/events"
	domainachievement "mcgame-server/internal/domain/achievement"
	domaincombat "mcgame-server/internal/domain/combat"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/presentation/rtmp/chatfmt"

	"go.uber.org/zap"
)

type CharacterNotifier interface {
	BroadcastToCharacter(characterID int64, method string, payload interface{}) error
}

type GlobalNotifier interface {
	BroadcastToAll(method string, payload interface{})
}

type CharacterNameResolver interface {
	FindByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
}

type Service struct {
	repo            domainachievement.Repository
	gameDataManager *gamedata.Manager
	notifier        CharacterNotifier
	globalNotifier  GlobalNotifier
	characterNames  CharacterNameResolver
	logger          *zap.Logger
	progressMu      sync.Mutex
	petRepo         domainpet.Repository
}

type ClaimResult struct {
	AchievementID int64
	ClaimCount    int
}

func NewService(repo domainachievement.Repository, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{repo: repo, logger: logger}
}

func (s *Service) SetGameDataManager(manager *gamedata.Manager) {
	s.gameDataManager = manager
}

func (s *Service) SetPetRepository(repo domainpet.Repository) {
	s.petRepo = repo
}

func (s *Service) SetNotifier(notifier CharacterNotifier) {
	s.notifier = notifier
}

func (s *Service) SetGlobalNotifier(notifier GlobalNotifier) {
	s.globalNotifier = notifier
}

func (s *Service) SetCharacterNameResolver(resolver CharacterNameResolver) {
	s.characterNames = resolver
}

func (s *Service) SetEventBus(bus *appevents.Bus) {
	if bus != nil {
		bus.Register(s)
	}
}

func (s *Service) LoadSnapshot(ctx context.Context, charID int64) (domainachievement.Snapshot, error) {
	snapshot := domainachievement.Snapshot{
		AchieveLog:          map[string]interface{}{},
		AchieveReqLog:       map[string]interface{}{},
		TakeAchieveAwardLog: map[string]interface{}{},
	}
	if s.repo == nil {
		return snapshot, nil
	}

	rows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return snapshot, err
	}
	requirementRows, err := s.repo.GetRequirementProgressByCharacter(ctx, charID)
	if err != nil {
		return snapshot, err
	}
	requirementProgressByID := make(map[int64]*domainachievement.RequirementProgress, len(requirementRows))
	for _, row := range requirementRows {
		if row != nil {
			requirementProgressByID[row.RequirementID] = row
		}
	}
	for _, progress := range rows {
		if progress == nil {
			continue
		}
		achievementKey := strconv.FormatInt(progress.AchievementID, 10)
		if progress.IsCompleted {
			snapshot.AchieveLog[achievementKey] = s.resolveCompletionTimestamp(progress)
			snapshot.AchievementPoints += s.resolveAchievementPoints(progress.AchievementID)
		}
		if progress.IsClaimed {
			snapshot.TakeAchieveAwardLog[achievementKey] = 1
		}

		requirements := s.requirementsFor(progress.AchievementID)
		if len(requirements) == 0 {
			target := s.resolveTarget(progress)
			current := progress.Progress
			if progress.IsCompleted && current < target {
				current = target
			}
			if current > 0 || target > 0 {
				snapshot.AchieveReqLog[achievementKey] = map[string]interface{}{"done": target, "progress": current}
			}
			continue
		}

		for _, requirement := range requirements {
			if requirement == nil {
				continue
			}
			target := int(requirement.Num)
			switch int(requirement.Type) {
			case 0:
				if target <= 0 && strings.TrimSpace(requirement.Name) != "" {
					target = 1
				}
			case 15:
				if childIDs, ok := groupedBossAchievementIDs(requirement.Name); ok {
					target = len(childIDs)
				}
			}
			current := 0
			if requirementProgress := requirementProgressByID[requirement.ID]; requirementProgress != nil {
				if requirementProgress.Target > 0 {
					target = requirementProgress.Target
				}
				current = requirementProgress.Progress
				if requirementProgress.IsCompleted && current < target {
					current = target
				}
			} else if len(requirements) == 1 {
				// Backward compatibility for progress saved before the
				// per-requirement table was introduced.
				current = progress.Progress
				if progress.Target > 0 {
					target = progress.Target
				}
				if progress.IsCompleted && current < target {
					current = target
				}
			}
			if current <= 0 && target <= 0 {
				continue
			}
			requirementKey := strconv.FormatInt(requirement.ID, 10)
			snapshot.AchieveReqLog[requirementKey] = map[string]interface{}{"done": target, "progress": current}
		}
	}
	return snapshot, nil
}

func (s *Service) ClaimReward(ctx context.Context, charID, achievementID int64) (ClaimResult, error) {
	result := ClaimResult{AchievementID: achievementID}
	if s.repo == nil {
		return result, fmt.Errorf("achievement repository not configured")
	}
	progressRows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return result, err
	}
	var progress *domainachievement.Progress
	for _, row := range progressRows {
		if row != nil && row.AchievementID == achievementID {
			progress = row
			break
		}
	}
	if progress == nil {
		return result, fmt.Errorf("achievement progress not found")
	}
	if !progress.IsCompleted {
		return result, fmt.Errorf("achievement is not completed")
	}
	if progress.IsClaimed {
		return result, fmt.Errorf("achievement reward already claimed")
	}
	updated, err := s.repo.MarkClaimed(ctx, charID, achievementID, time.Now().UTC())
	if err != nil {
		return result, err
	}
	if updated != nil && updated.IsClaimed {
		result.ClaimCount = 1
	}
	return result, nil
}

var levelRequirementPattern = regexp.MustCompile(`(?i)(?:cấp|nível|nivel)\s*(\d+)`)

// OnLevelUp tracks the character-level milestones in achievement type 101.
// The original catalogue stores the threshold in the Vietnamese description,
// while the linked requirement row (type 4) intentionally has no numeric value.
func (s *Service) OnLevelUp(ctx context.Context, charID int64, oldLevel, newLevel int) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 || newLevel <= oldLevel {
		return nil
	}

	s.progressMu.Lock()
	defer s.progressMu.Unlock()

	rows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return err
	}
	existingByID := make(map[int64]*domainachievement.Progress, len(rows))
	for _, row := range rows {
		if row != nil {
			existingByID[row.AchievementID] = row
		}
	}

	now := time.Now().UTC()
	for _, template := range s.gameDataManager.GetAllAchievements() {
		if template == nil || int(template.Enable) != 1 || int(template.Type) != 101 {
			continue
		}
		if len(s.requirementsFor(template.ID)) == 0 {
			continue
		}
		match := levelRequirementPattern.FindStringSubmatch(template.Description)
		if len(match) != 2 {
			continue
		}
		target, parseErr := strconv.Atoi(match[1])
		if parseErr != nil || target <= 0 {
			continue
		}

		current := existingByID[template.ID]
		if current != nil && current.IsCompleted {
			continue
		}
		next := &domainachievement.Progress{
			CharacterID: charID, AchievementID: template.ID, Progress: newLevel, Target: target,
		}
		if current != nil {
			next.ID = current.ID
			next.IsClaimed = current.IsClaimed
			next.ClaimedAt = current.ClaimedAt
			next.CompletedAt = current.CompletedAt
			if current.Progress > next.Progress {
				next.Progress = current.Progress
			}
		}
		unlocked := next.Progress >= target
		if unlocked {
			next.Progress = target
			next.IsCompleted = true
			next.CompletedAt = &now
		}
		if _, err := s.repo.UpsertProgress(ctx, next); err != nil {
			return fmt.Errorf("update level achievement %d at level %d: %w", template.ID, newLevel, err)
		}
		if unlocked {
			s.announceUnlock(ctx, charID, template.ID, template.Name)
		}
	}
	return nil
}

// OnBattleEnded tracks the catalogue's cumulative battle victories
// (achievement type 401, requirement type 26).
func (s *Service) OnBattleEnded(ctx context.Context, charID int64, battleType int, won bool) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 || !won || battleType != int(domaincombat.BattleTypeArena) {
		return nil
	}

	s.progressMu.Lock()
	defer s.progressMu.Unlock()

	rows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return err
	}
	existingByID := make(map[int64]*domainachievement.Progress, len(rows))
	for _, row := range rows {
		if row != nil {
			existingByID[row.AchievementID] = row
		}
	}

	now := time.Now().UTC()
	for _, template := range s.gameDataManager.GetAllAchievements() {
		if template == nil || int(template.Enable) != 1 || int(template.Type) != 401 {
			continue
		}
		target := 0
		for _, requirement := range s.requirementsFor(template.ID) {
			if requirement != nil && int(requirement.Type) == 26 &&
				strings.EqualFold(strings.TrimSpace(requirement.Name), "Số lần thắng lợi") &&
				int(requirement.Num) > target {
				target = int(requirement.Num)
			}
		}
		if target <= 0 {
			continue
		}

		current := existingByID[template.ID]
		if current != nil && current.IsCompleted {
			continue
		}
		next := &domainachievement.Progress{
			CharacterID: charID, AchievementID: template.ID, Progress: 1, Target: target,
		}
		if current != nil {
			next.ID = current.ID
			next.Progress = current.Progress + 1
			next.IsClaimed = current.IsClaimed
			next.ClaimedAt = current.ClaimedAt
			next.CompletedAt = current.CompletedAt
		}
		unlocked := next.Progress >= target
		if unlocked {
			next.Progress = target
			next.IsCompleted = true
			next.CompletedAt = &now
		}
		if _, err := s.repo.UpsertProgress(ctx, next); err != nil {
			return fmt.Errorf("update battle achievement %d after battle type %d: %w", template.ID, battleType, err)
		}
		if unlocked {
			s.announceUnlock(ctx, charID, template.ID, template.Name)
		}
	}
	return nil
}

// OnMonsterKilled completes boss-kill achievements whose requirement names the
// defeated creature (catalogue type 501, requirement type 0).
func (s *Service) OnMonsterKilled(ctx context.Context, charID, creatureID int64, count int) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 || creatureID <= 0 || count <= 0 {
		return nil
	}
	creature := s.gameDataManager.GetCreature(int(creatureID))
	if creature == nil || strings.TrimSpace(creature.Name) == "" {
		return nil
	}

	s.progressMu.Lock()
	defer s.progressMu.Unlock()

	rows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return err
	}
	existingByID := make(map[int64]*domainachievement.Progress, len(rows))
	for _, row := range rows {
		if row != nil {
			existingByID[row.AchievementID] = row
		}
	}
	requirementRows, err := s.repo.GetRequirementProgressByCharacter(ctx, charID)
	if err != nil {
		return err
	}
	requirementByID := make(map[int64]*domainachievement.RequirementProgress, len(requirementRows))
	for _, row := range requirementRows {
		if row != nil {
			requirementByID[row.RequirementID] = row
		}
	}

	now := time.Now().UTC()
	templates := s.gameDataManager.GetAllAchievements()

	// First update concrete boss requirements. Grouped requirements (type 15)
	// are evaluated in a second pass after all individual boss achievements
	// have been updated, so ordering in TBL_ACHIEVEMENT cannot affect results.
	for _, template := range templates {
		if template == nil || int(template.Enable) != 1 || int(template.Type) != 501 {
			continue
		}
		var matched []*models.AchievementRequireTemplate
		var directRequirements []*models.AchievementRequireTemplate
		for _, requirement := range s.requirementsFor(template.ID) {
			if requirement == nil || int(requirement.Type) != 0 || strings.TrimSpace(requirement.Name) == "" {
				continue
			}
			directRequirements = append(directRequirements, requirement)
			if strings.EqualFold(strings.TrimSpace(requirement.Name), strings.TrimSpace(creature.Name)) {
				matched = append(matched, requirement)
			}
		}
		if len(matched) == 0 {
			continue
		}
		currentAchievement := existingByID[template.ID]
		if currentAchievement != nil && currentAchievement.IsCompleted {
			continue
		}
		for _, requirement := range matched {
			target := int(requirement.Num)
			if target <= 0 {
				target = 1
			}
			current := requirementByID[requirement.ID]
			next := &domainachievement.RequirementProgress{
				CharacterID: charID, AchievementID: template.ID, RequirementID: requirement.ID,
				Progress: count, Target: target,
			}
			if current != nil {
				next.Progress = current.Progress + count
				next.IsCompleted = current.IsCompleted
				next.CompletedAt = current.CompletedAt
			}
			if next.Progress >= target {
				next.Progress = target
				next.IsCompleted = true
				if next.CompletedAt == nil {
					next.CompletedAt = &now
				}
			}
			if _, err := s.repo.UpsertRequirementProgress(ctx, next); err != nil {
				return fmt.Errorf("update boss requirement %d for achievement %d: %w", requirement.ID, template.ID, err)
			}
			requirementByID[requirement.ID] = next
		}

		// Parent achievements with grouped requirements are aggregated in the
		// second pass, after their prerequisite achievements have been updated.
		hasGroupedRequirements := false
		for _, requirement := range s.requirementsFor(template.ID) {
			if requirement != nil && int(requirement.Type) == 15 {
				hasGroupedRequirements = true
				break
			}
		}
		if hasGroupedRequirements {
			continue
		}

		// Keep the individual achievement aggregate in sync.
		totalProgress, totalTarget := 0, 0
		allCompleted := len(directRequirements) > 0
		for _, requirement := range directRequirements {
			target := int(requirement.Num)
			if target <= 0 {
				target = 1
			}
			totalTarget += target
			current := requirementByID[requirement.ID]
			if current == nil {
				allCompleted = false
				continue
			}
			totalProgress += current.Progress
			if !current.IsCompleted {
				allCompleted = false
			}
		}
		if currentAchievement == nil && totalProgress == 0 {
			continue
		}
		nextAchievement := &domainachievement.Progress{
			CharacterID: charID, AchievementID: template.ID, Progress: totalProgress,
			Target: totalTarget, IsCompleted: allCompleted,
		}
		if currentAchievement != nil {
			nextAchievement.ID = currentAchievement.ID
			nextAchievement.IsClaimed = currentAchievement.IsClaimed
			nextAchievement.ClaimedAt = currentAchievement.ClaimedAt
			nextAchievement.CompletedAt = currentAchievement.CompletedAt
		}
		if allCompleted && nextAchievement.CompletedAt == nil {
			nextAchievement.CompletedAt = &now
		}
		updated, err := s.repo.UpsertProgress(ctx, nextAchievement)
		if err != nil {
			return fmt.Errorf("update boss achievement %d after creature %d: %w", template.ID, creatureID, err)
		}
		existingByID[template.ID] = updated
		if allCompleted && (currentAchievement == nil || !currentAchievement.IsCompleted) {
			s.announceUnlock(ctx, charID, template.ID, template.Name)
		}
	}

	// Second pass resolves grouped requirements from their prerequisite
	// achievement records. Only the two groups present in the source catalog
	// are supported here; unknown type-15 labels remain incomplete.
	for _, template := range templates {
		if template == nil || int(template.Enable) != 1 || int(template.Type) != 501 {
			continue
		}
		requirements := s.requirementsFor(template.ID)
		hasGroupedRequirements := false
		for _, requirement := range requirements {
			if requirement != nil && int(requirement.Type) == 15 {
				hasGroupedRequirements = true
				break
			}
		}
		if !hasGroupedRequirements {
			continue
		}
		type requirementState struct {
			template *models.AchievementRequireTemplate
			progress int
			target   int
			done     bool
		}
		states := make([]requirementState, 0, len(requirements))
		supported := true
		hasProgress := false
		totalProgress, totalTarget := 0, 0
		allCompleted := true
		for _, requirement := range requirements {
			if requirement == nil {
				supported = false
				break
			}
			state := requirementState{template: requirement}
			switch int(requirement.Type) {
			case 0:
				state.target = int(requirement.Num)
				if state.target <= 0 {
					state.target = 1
				}
				if current := requirementByID[requirement.ID]; current != nil {
					state.progress = current.Progress
					state.done = current.IsCompleted
				}
			case 15:
				childIDs, ok := groupedBossAchievementIDs(requirement.Name)
				if !ok || len(childIDs) == 0 {
					supported = false
					break
				}
				state.target = len(childIDs)
				state.done = true
				for _, childID := range childIDs {
					child := existingByID[childID]
					if child != nil && child.IsCompleted {
						state.progress++
					} else {
						state.done = false
					}
				}
				if state.progress > 0 {
					hasProgress = true
				}
				if state.done {
					state.progress = state.target
				}
				current := requirementByID[requirement.ID]
				next := &domainachievement.RequirementProgress{
					CharacterID: charID, AchievementID: template.ID, RequirementID: requirement.ID,
					Progress: state.progress, Target: state.target, IsCompleted: state.done,
				}
				if current != nil && current.IsCompleted && !state.done {
					// Completion is monotonic: a previously completed prerequisite
					// group must not regress if its source row later changes.
					next.Progress = current.Progress
					next.IsCompleted = true
					next.CompletedAt = current.CompletedAt
					state.progress, state.done = next.Progress, next.IsCompleted
				}
				if state.done && next.CompletedAt == nil {
					next.CompletedAt = &now
				}
				if current == nil || current.Progress != next.Progress || current.IsCompleted != next.IsCompleted {
					if _, err := s.repo.UpsertRequirementProgress(ctx, next); err != nil {
						return fmt.Errorf("update grouped boss requirement %d for achievement %d: %w", requirement.ID, template.ID, err)
					}
					requirementByID[requirement.ID] = next
				}
			default:
				supported = false
			}
			if !supported {
				break
			}
			totalProgress += state.progress
			totalTarget += state.target
			if !state.done {
				allCompleted = false
			}
			if state.progress > 0 {
				hasProgress = true
			}
			states = append(states, state)
		}
		if !supported || len(states) != len(requirements) {
			continue
		}
		currentAchievement := existingByID[template.ID]
		if currentAchievement != nil && currentAchievement.IsCompleted {
			continue
		}
		if currentAchievement == nil && !hasProgress {
			continue
		}
		nextAchievement := &domainachievement.Progress{
			CharacterID: charID, AchievementID: template.ID, Progress: totalProgress,
			Target: totalTarget, IsCompleted: allCompleted,
		}
		if currentAchievement != nil {
			nextAchievement.ID = currentAchievement.ID
			nextAchievement.IsClaimed = currentAchievement.IsClaimed
			nextAchievement.ClaimedAt = currentAchievement.ClaimedAt
			nextAchievement.CompletedAt = currentAchievement.CompletedAt
		}
		if allCompleted && nextAchievement.CompletedAt == nil {
			nextAchievement.CompletedAt = &now
		}
		updated, err := s.repo.UpsertProgress(ctx, nextAchievement)
		if err != nil {
			return fmt.Errorf("update grouped boss achievement %d after creature %d: %w", template.ID, creatureID, err)
		}
		existingByID[template.ID] = updated
		if allCompleted && (currentAchievement == nil || !currentAchievement.IsCompleted) {
			s.announceUnlock(ctx, charID, template.ID, template.Name)
		}
	}
	return nil
}

func groupedBossAchievementIDs(name string) ([]int64, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "đánh bại tứ thần":
		return []int64{5001, 5002, 5003, 5004}, true
	case "đánh bại tứ ma":
		return []int64{5006, 5007, 5008, 5009}, true
	default:
		return nil, false
	}
}

// OnQuestFinished tracks cumulative mission achievements (catalogue type 504,
// requirement type 1). Completion is persisted before the client is notified.
func (s *Service) OnQuestFinished(ctx context.Context, charID, questID int64) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 {
		return nil
	}

	s.progressMu.Lock()
	defer s.progressMu.Unlock()

	rows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return err
	}
	existingByID := make(map[int64]*domainachievement.Progress, len(rows))
	for _, row := range rows {
		if row != nil {
			existingByID[row.AchievementID] = row
		}
	}

	now := time.Now().UTC()
	for _, template := range s.gameDataManager.GetAllAchievements() {
		if template == nil || int(template.Enable) != 1 || int(template.Type) != 504 {
			continue
		}
		target := 0
		for _, requirement := range s.requirementsFor(template.ID) {
			if requirement != nil && int(requirement.Type) == 1 && strings.EqualFold(strings.TrimSpace(requirement.Name), "Số lượng nhiệm vụ hoàn thành") && int(requirement.Num) > target {
				target = int(requirement.Num)
			}
		}
		if target <= 0 {
			continue
		}

		current := existingByID[template.ID]
		if current != nil && current.IsCompleted {
			continue
		}
		next := &domainachievement.Progress{
			CharacterID: charID, AchievementID: template.ID, Progress: 1, Target: target,
		}
		if current != nil {
			next.ID = current.ID
			next.Progress = current.Progress + 1
			next.IsClaimed = current.IsClaimed
			next.ClaimedAt = current.ClaimedAt
			next.CompletedAt = current.CompletedAt
		}

		unlocked := next.Progress >= target
		if unlocked {
			next.Progress = target
			next.IsCompleted = true
			next.CompletedAt = &now
		}
		if _, err := s.repo.UpsertProgress(ctx, next); err != nil {
			return fmt.Errorf("update quest achievement %d after quest %d: %w", template.ID, questID, err)
		}
		if unlocked {
			s.announceUnlock(ctx, charID, template.ID, template.Name)
		}
	}
	return nil
}

// OnPetContracted refreshes the owned-species collection achievement from persisted pets.
// The source catalogue requirement "Số lượng pet" counts distinct creature templates,
// not duplicate copies of the same species.
func (s *Service) OnPetContracted(ctx context.Context, charID int64) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || s.petRepo == nil || charID <= 0 {
		return nil
	}
	pets, err := s.petRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return fmt.Errorf("load pets for collection achievements: %w", err)
	}
	species := make(map[int]struct{}, len(pets))
	for _, pet := range pets {
		if pet != nil && pet.TemplateID > 0 {
			species[pet.TemplateID] = struct{}{}
		}
	}

	s.progressMu.Lock()
	defer s.progressMu.Unlock()
	rows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return err
	}
	existingByID := make(map[int64]*domainachievement.Progress, len(rows))
	for _, row := range rows {
		if row != nil {
			existingByID[row.AchievementID] = row
		}
	}
	now := time.Now().UTC()
	for _, template := range s.gameDataManager.GetAllAchievements() {
		if template == nil || int(template.Enable) != 1 || int(template.Type) != 201 {
			continue
		}
		target := 0
		for _, requirement := range s.requirementsFor(template.ID) {
			if requirement != nil && int(requirement.Type) == 2 && strings.EqualFold(strings.TrimSpace(requirement.Name), "Số lượng pet") && int(requirement.Num) > target {
				target = int(requirement.Num)
			}
		}
		if target <= 0 {
			continue
		}
		current := existingByID[template.ID]
		if current != nil && current.IsCompleted {
			continue
		}
		progress := len(species)
		if progress > target {
			progress = target
		}
		next := &domainachievement.Progress{CharacterID: charID, AchievementID: template.ID, Progress: progress, Target: target}
		if current != nil {
			next.ID = current.ID
			next.IsClaimed = current.IsClaimed
			next.ClaimedAt = current.ClaimedAt
			next.CompletedAt = current.CompletedAt
			if current.Progress > next.Progress {
				next.Progress = current.Progress
			}
		}
		unlocked := next.Progress >= target
		if unlocked {
			next.Progress = target
			next.IsCompleted = true
			next.CompletedAt = &now
		}
		if _, err := s.repo.UpsertProgress(ctx, next); err != nil {
			return fmt.Errorf("update pet collection achievement %d: %w", template.ID, err)
		}
		if unlocked && (current == nil || !current.IsCompleted) {
			s.announceUnlock(ctx, charID, template.ID, template.Name)
		}
	}
	return nil
}

// OnLogin performs an idempotent backfill from facts already persisted for the character.
// It only completes achievements whose full supported requirement set is proven by database records.
func (s *Service) OnLogin(ctx context.Context, charID int64) error {
	if s == nil || s.repo == nil || charID <= 0 {
		return nil
	}
	unlocks, err := s.repo.BackfillCharacter(ctx, charID)
	if err != nil {
		return fmt.Errorf("backfill retroactive achievements for character %d: %w", charID, err)
	}
	for _, unlock := range unlocks {
		if unlock != nil && unlock.AchievementID > 0 && strings.TrimSpace(unlock.Name) != "" {
			s.announceUnlock(ctx, charID, unlock.AchievementID, unlock.Name)
		}
	}
	return nil
}

func (s *Service) requirementsFor(achievementID int64) []*models.AchievementRequireTemplate {
	if s.gameDataManager == nil {
		return nil
	}
	return s.gameDataManager.GetAchievementRequiresByAchievementID(int(achievementID))
}

func (s *Service) resolveTarget(progress *domainachievement.Progress) int {
	if progress == nil {
		return 0
	}
	if progress.Target > 0 {
		return progress.Target
	}
	target := 0
	for _, requirement := range s.requirementsFor(progress.AchievementID) {
		if requirement != nil && int(requirement.Num) > target {
			target = int(requirement.Num)
		}
	}
	if target > 0 {
		return target
	}
	return progress.Progress
}

func (s *Service) announceUnlock(ctx context.Context, charID, achievementID int64, achievementName string) {
	if achievementName == "" {
		return
	}
	if s.notifier != nil {
		message := "Conquista desbloqueada: " + achievementName
		if err := s.notifier.BroadcastToCharacter(charID, "onSystemMidMsgOrNote", message); err != nil {
			s.logger.Warn("Failed to send private achievement notice",
				zap.Int64("character_id", charID),
				zap.Int64("achievement_id", achievementID),
				zap.Error(err))
		}
	}
	if s.gameDataManager == nil {
		return
	}
	template := s.gameDataManager.GetAchievement(int(achievementID))
	if template == nil {
		return
	}

	linkColor := ""
	switch int(template.Color) {
	case 0:
		linkColor = "#FFFFFF"
	case 1:
		linkColor = "#00FF00"
	case 2:
		linkColor = "#0066FF"
	case 3:
		linkColor = "#FF00FF"
	case 4:
		linkColor = "#FFFF00"
	}
	achievementLink := chatfmt.FormatLink(chatfmt.Link{
		Type:    chatfmt.LinkTypeAchievement,
		ID:      achievementID,
		Name:    achievementName,
		Display: achievementName,
		Color:   linkColor,
	})
	if achievementLink == "" {
		achievementLink = achievementName
	}

	// White and green achievements are shown only to the player who unlocked them.
	if int(template.Color) < 2 {
		if s.notifier != nil {
			localMessage := fmt.Sprintf("Parabéns! Você desbloqueou a conquista %s!", achievementLink)
			if err := s.notifier.BroadcastToCharacter(charID, "onSystemSay", localMessage); err != nil {
				s.logger.Warn("Failed to send private achievement chat message",
					zap.Int64("character_id", charID),
					zap.Int64("achievement_id", achievementID),
					zap.Error(err))
			}
		}
		return
	}

	if s.globalNotifier == nil {
		return
	}
	playerName := fmt.Sprintf("Jogador %d", charID)
	if s.characterNames != nil {
		if character, err := s.characterNames.FindByID(ctx, charID); err == nil &&
			character != nil && strings.TrimSpace(character.Name) != "" {
			playerName = strings.TrimSpace(character.Name)
		}
	}
	globalMessage := fmt.Sprintf("Parabéns! %s desbloqueou a conquista %s!", playerName, achievementLink)
	s.globalNotifier.BroadcastToAll("onSystemSay", globalMessage)
}

func (s *Service) resolveCompletionTimestamp(progress *domainachievement.Progress) int64 {
	if progress != nil && progress.CompletedAt != nil {
		timestamp := progress.CompletedAt.UnixMilli()
		if timestamp > 999999 {
			return timestamp
		}
	}
	return 1000000
}

func (s *Service) resolveAchievementPoints(achievementID int64) int {
	if s.gameDataManager == nil {
		return 0
	}
	template := s.gameDataManager.GetAchievement(int(achievementID))
	if template == nil {
		return 0
	}
	return int(template.Award)
}
