// Open-sourced by BaoLT

// Scene service handles map and environment use cases.
// Manages NPCs, scene items, teleportation, and character positioning.
// Integrates with game data for map bounds and safe point lookups.
package scene

import (
	"context"
	"strconv"
	"sync"
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/title"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/npc"
	"mcgame-server/internal/domain/sceneitem"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type Service struct {
	charRepo       character.Repository
	npcRepo        npc.Repository
	sceneItemRepo  sceneitem.Repository
	titleRepo      title.Repository
	appearanceRepo interface {
		BuildCharacterAppearance(ctx context.Context, charID int64, gender int) appitem.CharacterAppearance
		ApplyDressStateToAppearance(appearance appitem.CharacterAppearance, gender int, dressInfo string, dressHidden bool) appitem.CharacterAppearance
		ApplyCharacterElementState(ctx context.Context, char *character.Character)
		ApplyCharacterMakerSetState(ctx context.Context, char *character.Character)
		ApplyCharacterStarSetState(ctx context.Context, char *character.Character)
	}
	mountAppearanceProvider interface {
		ActiveMountDress(ctx context.Context, charID int64) (int, bool, error)
		DressResCode(dressID int) int64
	}
	prsAppearanceProvider interface {
		EquippedFormID(context.Context, int64) (int, error)
	}
	decoAppearanceProvider interface {
		DecoInfoWire(context.Context, int64) (map[string]interface{}, error)
	}
	gameDataManager *gamedata.Manager
	logger          *zap.Logger

	flyingMu         sync.RWMutex
	flyingCharacters map[int64]bool
}

func NewService(
	charRepo character.Repository,
	npcRepo npc.Repository,
	sceneItemRepo sceneitem.Repository,
	titleRepo title.Repository,
	logger *zap.Logger,
) *Service {
	return &Service{
		charRepo:         charRepo,
		npcRepo:          npcRepo,
		sceneItemRepo:    sceneItemRepo,
		titleRepo:        titleRepo,
		logger:           logger,
		flyingCharacters: make(map[int64]bool),
	}
}

// setFlyingState tracks transient flight animation state for players currently
// represented in scene payloads. Reconnecting starts grounded by design.
func (s *Service) setFlyingState(characterID int64, flying bool) bool {
	s.flyingMu.Lock()
	defer s.flyingMu.Unlock()
	if s.flyingCharacters == nil {
		s.flyingCharacters = make(map[int64]bool)
	}
	wasFlying := s.flyingCharacters[characterID]
	if wasFlying == flying {
		return false
	}
	if flying {
		s.flyingCharacters[characterID] = true
	} else {
		delete(s.flyingCharacters, characterID)
	}
	return true
}

func (s *Service) isCharacterFlying(characterID int64) bool {
	s.flyingMu.RLock()
	defer s.flyingMu.RUnlock()
	return s.flyingCharacters[characterID]
}

func (s *Service) SetGameDataManager(manager *gamedata.Manager) {
	s.gameDataManager = manager
}

func (s *Service) SetAppearanceProvider(provider interface {
	BuildCharacterAppearance(ctx context.Context, charID int64, gender int) appitem.CharacterAppearance
	ApplyDressStateToAppearance(appearance appitem.CharacterAppearance, gender int, dressInfo string, dressHidden bool) appitem.CharacterAppearance
	ApplyCharacterElementState(ctx context.Context, char *character.Character)
	ApplyCharacterMakerSetState(ctx context.Context, char *character.Character)
	ApplyCharacterStarSetState(ctx context.Context, char *character.Character)
}) {
	s.appearanceRepo = provider
}

// SetMountAppearanceProvider supplies the active mount dress used in scene player payloads.
func (s *Service) SetMountAppearanceProvider(provider interface {
	ActiveMountDress(ctx context.Context, charID int64) (int, bool, error)
	DressResCode(dressID int) int64
}) {
	s.mountAppearanceProvider = provider
}

func (s *Service) GetNearbyCharacters(ctx context.Context, mapID int, excludeCharID int64) ([]*character.Character, error) {
	chars, err := s.charRepo.FindByMapID(ctx, mapID)
	if err != nil {
		return nil, err
	}

	result := make([]*character.Character, 0, len(chars))
	for _, c := range chars {
		if c.ID != excludeCharID {
			result = append(result, c)
		}
	}

	return result, nil
}

func (s *Service) GetMapNPCs(ctx context.Context, mapID int) ([]*npc.NPC, error) {
	npcs, err := s.npcRepo.FindByMapID(ctx, mapID)
	if err != nil {
		return nil, err
	}

	return npcs, nil
}

func (s *Service) GetMapItems(ctx context.Context, mapID int) ([]*sceneitem.SceneItem, error) {
	items, err := s.sceneItemRepo.FindByMapID(ctx, mapID)
	if err != nil {
		return nil, err
	}

	s.logger.Debug("Retrieved map items",
		zap.Int("map_id", mapID),
		zap.Int("count", len(items)))

	return items, nil
}

type SafePoint struct {
	MapID int
	X     int
	Y     int
}

var fallbackSafePoints = map[int]SafePoint{
	1: {MapID: 1, X: 100, Y: 100},
}

func (s *Service) GetSafePoint(mapID int) (x, y int) {
	if s.gameDataManager != nil {
		mapData := s.gameDataManager.GetMap(mapID)
		if mapData != nil {
			safeX := int(mapData.SafeX)
			safeY := int(mapData.SafeY)
			if safeX > 0 || safeY > 0 {
				s.logger.Debug("Using TBL_MAP safe point",
					zap.Int("map_id", mapID),
					zap.Int("safe_x", safeX),
					zap.Int("safe_y", safeY))
				return safeX, safeY
			}
		}
	}

	if sp, ok := fallbackSafePoints[mapID]; ok {
		return sp.X, sp.Y
	}

	return 100, 100
}

func (s *Service) GetMapBounds(mapID int) (width, height int) {
	if s.gameDataManager != nil {
		mapData := s.gameDataManager.GetMap(mapID)
		if mapData != nil {
			w := int(mapData.Width)
			h := int(mapData.Height)
			if w > 0 && h > 0 {
				return w, h
			}
		}
	}
	return 10000, 10000
}

func (s *Service) ValidateTeleport(mapID, targetX, targetY int) bool {
	if targetX < 0 || targetY < 0 {
		return false
	}

	if mapID <= 0 {
		return false
	}

	width, height := s.GetMapBounds(mapID)
	if targetX > width || targetY > height {
		s.logger.Debug("Teleport rejected: out of bounds",
			zap.Int("map_id", mapID),
			zap.Int("target_x", targetX),
			zap.Int("target_y", targetY),
			zap.Int("max_x", width),
			zap.Int("max_y", height))
		return false
	}

	return true
}

func (s *Service) DropItem(ctx context.Context, templateID, mapID, posX, posY, stackCount int, ownerID int64) (*sceneitem.SceneItem, error) {
	item := sceneitem.NewSceneItem(templateID, mapID, posX, posY, stackCount, &ownerID)

	if err := s.sceneItemRepo.Create(ctx, item); err != nil {
		return nil, err
	}

	s.logger.Info("Item dropped",
		zap.Int64("item_id", item.ID),
		zap.Int("template_id", templateID),
		zap.Int("map_id", mapID),
		zap.Int64("owner_id", ownerID))

	return item, nil
}

func (s *Service) PickupItem(ctx context.Context, itemID int64, charID int64) (*sceneitem.SceneItem, error) {
	item, err := s.sceneItemRepo.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	if !item.CanPickup(charID) {
		return nil, nil
	}

	if item.IsExpired() {
		_ = s.sceneItemRepo.Delete(ctx, itemID)
		return nil, nil
	}

	if err := s.sceneItemRepo.Delete(ctx, itemID); err != nil {
		return nil, err
	}

	s.logger.Info("Item picked up",
		zap.Int64("item_id", itemID),
		zap.Int("template_id", item.TemplateID),
		zap.Int64("character_id", charID))

	return item, nil
}

func (s *Service) CleanupExpiredItems(ctx context.Context) (int64, error) {
	count, err := s.sceneItemRepo.DeleteExpired(ctx)
	if err != nil {
		return 0, err
	}

	if count > 0 {
		s.logger.Info("Cleaned up expired items", zap.Int64("count", count))
	}

	return count, nil
}

type TeleportDestination struct {
	MapID int
	X     int
	Y     int
}

func (s *Service) GetTeleportDestination(sourceGateID int) (*TeleportDestination, error) {
	if s.gameDataManager == nil {
		s.logger.Warn("Game data manager not set, cannot lookup teleport destination")
		return nil, nil
	}

	sourceGate := s.gameDataManager.GetSceneItemInstance(sourceGateID)
	if sourceGate == nil {
		s.logger.Warn("Source gate not found",
			zap.Int("source_gate_id", sourceGateID))
		return nil, nil
	}

	// Use From field to find the destination gate (From points to the destination gate ID)
	destGateID := int(sourceGate.From)
	if destGateID == 0 {
		destGateID = restoredWorldPortalDestination(sourceGateID, int(sourceGate.PosMapID))
	}
	if destGateID == 0 {
		s.logger.Warn("Missing 'from' field in source gate",
			zap.Int("source_gate_id", sourceGateID))
		return nil, nil
	}

	destGate := s.gameDataManager.GetSceneItemInstance(destGateID)
	if destGate == nil {
		s.logger.Warn("Destination gate not found",
			zap.Int("source_gate_id", sourceGateID),
			zap.Int("dest_gate_id", destGateID))
		return nil, nil
	}

	destMapID := int(destGate.PosMapID)
	if destMapID == 0 {
		s.logger.Error("Invalid destination map ID in gate",
			zap.Int("dest_gate_id", destGateID),
			zap.Int("pos_map_id", destMapID))
		return nil, nil
	}

	destX := int(destGate.PosX)
	destY := int(destGate.PosY)

	s.logger.Debug("Looked up teleport destination",
		zap.Int("source_gate_id", sourceGateID),
		zap.Int("dest_gate_id", destGateID),
		zap.Int("dest_map", destMapID),
		zap.Int("dest_x", destX),
		zap.Int("dest_y", destY))

	mapData := s.gameDataManager.GetMap(destMapID)
	if mapData == nil || mapData.Width <= 0 || mapData.Height <= 0 {
		s.logger.Warn("Portal destination map unavailable", zap.Int("map_id", destMapID))
		return nil, nil
	}
	return &TeleportDestination{
		MapID: destMapID,
		X:     portalArrivalCoordinate(destX, int(mapData.Width)),
		Y:     portalArrivalCoordinate(destY, int(mapData.Height)),
	}, nil
}

// portalArrivalCoordinate offsets arrivals inward without leaving map bounds.
func portalArrivalCoordinate(position, limit int) int {
	target := position + 100
	if target >= limit {
		target = position - 100
	}
	if target < 0 {
		return 0
	}
	if target >= limit {
		return limit - 1
	}
	return target
}

func (s *Service) PortalBelongsToMap(gateID, mapID int) bool {
	if s.gameDataManager == nil || mapID <= 0 {
		return false
	}
	gate := s.gameDataManager.GetSceneItemInstance(gateID)
	return gate != nil && int(gate.PosMapID) == mapID
}

type NPCClientData struct {
	InstanceID int
	NID        int
	X          int
	Y          int
	Name       string
	ResCode    int64
	Type       int
}

func (s *Service) GetCharacterForClient(char *character.Character) map[string]interface{} {
	if s.appearanceRepo != nil {
		ctx := context.Background()
		s.appearanceRepo.ApplyCharacterElementState(ctx, char)
		s.appearanceRepo.ApplyCharacterMakerSetState(ctx, char)
		s.appearanceRepo.ApplyCharacterStarSetState(ctx, char)
	}

	var resCode, iconCode int64

	if s.gameDataManager != nil {
		classData := s.gameDataManager.GetClass(char.ClassID)
		if classData != nil {
			if char.Gender == 1 {
				resCode = int64(classData.ResCodeFemale)
				iconCode = int64(classData.IconCodeFemale)
			} else {
				resCode = int64(classData.ResCodeMale)
				iconCode = int64(classData.IconCodeMale)
			}
		}
	}
	if provider, ok := s.appearanceRepo.(interface {
		ResolveCharacterBodyResCode(context.Context, *character.Character) int64
	}); ok {
		if body := provider.ResolveCharacterBodyResCode(context.Background(), char); body > 0 {
			resCode = body
		}
	}
	if transformedResCode, ok := char.ActivePMTransformResCode(time.Now()); ok {
		resCode = transformedResCode
	}

	var titleID, specialTitleID int
	if s.titleRepo != nil {
		t, err := s.titleRepo.GetActiveTitle(context.Background(), char.ID)
		if err == nil {
			titleID = t
		}
		st, err := s.titleRepo.GetActiveSpecialTitle(context.Background(), char.ID)
		if err == nil {
			specialTitleID = st
		}
	}

	appearance := appitem.CharacterAppearance{}
	if s.appearanceRepo != nil {
		appearance = s.appearanceRepo.BuildCharacterAppearance(context.Background(), char.ID, char.Gender)
		appearance = s.appearanceRepo.ApplyDressStateToAppearance(appearance, char.Gender, char.DressInfo, appitem.DressHiddenFromCharacter(char))
	}
	if _, ok := char.ActivePMTransformResCode(time.Now()); ok {
		appearance.DressResCode = 0
	}

	dressResCode := int64(-2)
	if appearance.DressResCode > 0 {
		dressResCode = appearance.DressResCode
	}

	var mountResCode int64
	if s.mountAppearanceProvider != nil {
		if mountDressID, active, err := s.mountAppearanceProvider.ActiveMountDress(context.Background(), char.ID); err != nil {
			if s.logger != nil {
				s.logger.Warn("failed to resolve active mount appearance for scene player", zap.Int64("char_id", char.ID), zap.Error(err))
			}
		} else if active {
			mountResCode = s.mountAppearanceProvider.DressResCode(mountDressID)
		}
	}

	prsUseID := 0
	if s.prsAppearanceProvider != nil {
		id, err := s.prsAppearanceProvider.EquippedFormID(context.Background(), char.ID)
		if err == nil {
			prsUseID = id
		} else if s.logger != nil {
			s.logger.Warn("failed to resolve PRS scene appearance", zap.Int64("char_id", char.ID), zap.Error(err))
		}
	}

	decoInfo := map[string]interface{}{}

	if s.decoAppearanceProvider != nil {
		data, err := s.decoAppearanceProvider.DecoInfoWire(
			context.Background(), char.ID,
		)
		if err == nil && data != nil {
			for key, value := range data {
				row, ok := value.(map[string]interface{})
				if !ok {
					continue
				}

				copyRow := make(map[string]interface{}, len(row))
				for k, v := range row {
					copyRow[k] = v
				}

				if copyRow["isShow"] == "0" {
					copyRow["did"] = "0"
				}

				decoInfo[key] = copyRow
			}
		} else if err != nil && s.logger != nil {
			s.logger.Warn("failed to resolve relic appearance",
				zap.Int64("char_id", char.ID),
				zap.Error(err))
		}
	}

	result := map[string]interface{}{
		"id":                char.ID,
		"name":              char.Name,
		"classId":           strconv.Itoa(char.ClassID),
		"gender":            strconv.Itoa(char.Gender),
		"level":             char.Level,
		"pmLevel":           char.CurrentPMLevel(time.Now()),
		"ee":                char.Ee,
		"ef":                char.Ef,
		"en":                char.En,
		"iconCode":          strconv.FormatInt(iconCode, 10),
		"resCode":           strconv.FormatInt(resCode, 10),
		"posX":              strconv.Itoa(char.PosX),
		"posY":              strconv.Itoa(char.PosY),
		"posMapId":          strconv.Itoa(char.MapID),
		"posDir":            strconv.Itoa(char.Direction),
		"vipT":              -1,
		"SpeT":              0,
		"actT":              specialTitleID,
		"t":                 titleID,
		"exp":               strconv.FormatInt(char.CumulativeExpCapped(), 10),
		"expRe":             strconv.FormatInt(char.RebirthExp, 10),
		"honor":             strconv.Itoa(char.Honor),
		"colorCode":         "1",
		"isFlying":          s.isCharacterFlying(char.ID),
		"doubleFly":         false,
		"broT":              "",
		"ct":                "",
		"decoInfo":          decoInfo,
		"fairy":             nil,
		"inGroup":           false,
		"leagueIcon":        nil,
		"prsUseId":          prsUseID,
		"showPetId":         int64(-1),
		"showPetObj":        nil,
		"wp":                "0",
		"star":              appearance.Star,
		"makerActive":       char.MakerActive,
		"qualityType":       char.QualityType,
		"starType":          char.StarType,
		"dressResCode":      dressResCode,
		"flyerResCode":      "0",
		"flyerFrontResCode": "0",
		"wingResCode":       0,
		"mountResCode":      mountResCode,
	}

	if appearance.WeaponResCode > 0 {
		result["wp"] = strconv.FormatInt(appearance.WeaponResCode, 10)
	}
	if appearance.FlyerResCode > 0 {
		result["flyerResCode"] = strconv.FormatInt(appearance.FlyerResCode, 10)
	}
	if appearance.FlyerFrontResCode > 0 {
		result["flyerFrontResCode"] = strconv.FormatInt(appearance.FlyerFrontResCode, 10)
	}
	if appearance.WingResCode > 0 {
		result["wingResCode"] = int(appearance.WingResCode)
	}
	if appearance.EquiptList != nil {
		result["equiptList"] = appearance.EquiptList
	}

	return result
}

func (s *Service) GetMapNPCsForClient(ctx context.Context, mapID int) ([]NPCClientData, error) {
	if s.gameDataManager == nil {
		s.logger.Warn("Game data manager not set, cannot load NPCs")
		return nil, nil
	}

	npcTemplates := s.gameDataManager.GetNPCsByMapID(mapID)
	now := time.Now()

	result := make([]NPCClientData, 0, len(npcTemplates))
	filtered := 0
	for _, npc := range npcTemplates {
		// Filter by time range - skip NPCs outside their display window
		if !npc.IsActiveAt(now) {
			filtered++
			continue
		}

		posX := int(npc.PosX)
		posY := int(npc.PosY)
		resCode := int64(npc.ResCode)
		npcID := npc.GetID()

		data := NPCClientData{
			InstanceID: npcID,
			NID:        npcID,
			X:          posX,
			Y:          posY,
			Name:       localizedAbyssNPCName(npcID, npc.Name),
			ResCode:    resCode,
			Type:       int(npc.Type),
		}

		result = append(result, data)
	}

	return result, nil
}

// BeginFlyingResult contains the result of beginning flying
type BeginFlyingResult struct {
	CharacterID int64
	Changed     bool
}

// BeginFlying handles the request to start flying for a character
func (s *Service) BeginFlying(ctx context.Context, characterID int64) (*BeginFlyingResult, error) {
	// Verify character exists
	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil {
		s.logger.Warn("Character not found for beginFlying",
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Character beginning to fly",
		zap.Int64("character_id", characterID),
		zap.String("character_name", char.Name),
		zap.Int("map_id", char.MapID))
	changed := s.setFlyingState(characterID, true)

	return &BeginFlyingResult{
		CharacterID: characterID,
		Changed:     changed,
	}, nil
}

// StopFlyingResult contains the result of stopping flying
type StopFlyingResult struct {
	CharacterID int64
	Changed     bool
}

// StopFlying handles the request to stop flying for a character
func (s *Service) StopFlying(ctx context.Context, characterID int64) (*StopFlyingResult, error) {
	// Verify character exists
	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil {
		s.logger.Warn("Character not found for stopFlying",
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Character stopping flying",
		zap.Int64("character_id", characterID),
		zap.String("character_name", char.Name),
		zap.Int("map_id", char.MapID))
	changed := s.setFlyingState(characterID, false)

	return &StopFlyingResult{
		CharacterID: characterID,
		Changed:     changed,
	}, nil
}

func (s *Service) SetPRSAppearanceProvider(provider interface {
	EquippedFormID(context.Context, int64) (int, error)
}) {
	s.prsAppearanceProvider = provider
}

func (s *Service) SetDecoAppearanceProvider(provider interface {
	DecoInfoWire(context.Context, int64) (map[string]interface{}, error)
}) {
	s.decoAppearanceProvider = provider
}
