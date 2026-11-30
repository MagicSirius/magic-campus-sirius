// Open-sourced by BaoLT

// Scene manager for multiplayer room tracking with channel isolation.
// Each channel (line) is isolated - players on different channels cannot see each other.
// Each map within a channel is a room. Thread-safe with RWMutex for concurrent access.
package rtmp

import (
	"sync"

	"go.uber.org/zap"
)

type sceneInstanceKey struct {
	channelID  int
	mapID      int
	instanceID int64
}

type SceneManager struct {
	mu        sync.RWMutex
	channels  map[int]map[int]map[uint32]*Connection
	instances map[sceneInstanceKey]map[uint32]*Connection
	logger    *zap.Logger
}

func NewSceneManager() *SceneManager {
	return &SceneManager{
		channels:  make(map[int]map[int]map[uint32]*Connection),
		instances: make(map[sceneInstanceKey]map[uint32]*Connection),
		logger:    zap.NewNop(),
	}
}

func (sm *SceneManager) SetLogger(logger *zap.Logger) {
	sm.logger = logger
}

func (sm *SceneManager) AddToScene(channelID, mapID int, conn *Connection) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.channels[channelID] == nil {
		sm.channels[channelID] = make(map[int]map[uint32]*Connection)
	}
	if sm.channels[channelID][mapID] == nil {
		sm.channels[channelID][mapID] = make(map[uint32]*Connection)
	}
	sm.channels[channelID][mapID][conn.ID] = conn

	sm.logger.Info("Player joined room",
		zap.Int("channel_id", channelID),
		zap.Int("room_id", mapID),
		zap.Uint32("conn_id", conn.ID),
		zap.Int("room_size", len(sm.channels[channelID][mapID])))
}

func (sm *SceneManager) RemoveFromScene(channelID, mapID int, connID uint32) {
	var instanceConn *Connection
	sm.mu.Lock()
	wasSize := 0
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[mapID]; ok {
			wasSize = len(room)
			instanceConn = room[connID]
			delete(room, connID)
			if len(room) == 0 {
				delete(channel, mapID)
			}
			if len(channel) == 0 {
				delete(sm.channels, channelID)
			}
		}
	}
	// Disconnects must also release any private instance membership.
	for key, room := range sm.instances {
		if key.channelID != channelID {
			continue
		}
		if conn := room[connID]; conn != nil {
			instanceConn = conn
			delete(room, connID)
			if len(room) == 0 {
				delete(sm.instances, key)
			}
		}
	}
	nowSize := 0
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[mapID]; ok {
			nowSize = len(room)
		}
	}
	sm.mu.Unlock()
	if instanceConn != nil {
		instanceConn.ClearSceneInstanceID()
	}
	sm.logger.Info("Player left room",
		zap.Int("channel_id", channelID),
		zap.Int("room_id", mapID),
		zap.Uint32("conn_id", connID),
		zap.Int("room_was", wasSize),
		zap.Int("room_now", nowSize))
}

func (sm *SceneManager) MoveToScene(channelID, oldMapID, newMapID int, conn *Connection) {
	if conn == nil {
		return
	}
	sm.mu.Lock()
	oldRoomSize := 0
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[oldMapID]; ok {
			oldRoomSize = len(room)
			delete(room, conn.ID)
			if len(room) == 0 {
				delete(channel, oldMapID)
			}
			if len(channel) == 0 {
				delete(sm.channels, channelID)
			}
		}
	}
	// A generic world-map transition exits a private instance. Dungeon floor
	// transitions must use MoveToInstance instead.
	instanceID := conn.GetSceneInstanceID()
	if instanceID > 0 {
		key := sceneInstanceKey{channelID: channelID, mapID: oldMapID, instanceID: instanceID}
		if room := sm.instances[key]; room != nil {
			delete(room, conn.ID)
			if len(room) == 0 {
				delete(sm.instances, key)
			}
		}
	}
	if sm.channels[channelID] == nil {
		sm.channels[channelID] = make(map[int]map[uint32]*Connection)
	}
	if sm.channels[channelID][newMapID] == nil {
		sm.channels[channelID][newMapID] = make(map[uint32]*Connection)
	}
	sm.channels[channelID][newMapID][conn.ID] = conn
	newRoomSize := len(sm.channels[channelID][newMapID])
	remainingInOld := 0
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[oldMapID]; ok {
			remainingInOld = len(room)
		}
	}
	sm.mu.Unlock()
	if instanceID > 0 {
		conn.ClearSceneInstanceID()
	}
	sm.logger.Info("Player moved between rooms",
		zap.Uint32("conn_id", conn.ID),
		zap.Int("channel_id", channelID),
		zap.Int("old_room_id", oldMapID),
		zap.Int("new_room_id", newMapID),
		zap.Int("old_room_was", oldRoomSize),
		zap.Int("old_room_now", remainingInOld),
		zap.Int("new_room_size", newRoomSize))
}

func (sm *SceneManager) GetSceneConnections(channelID, mapID int, excludeConnID uint32) []*Connection {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	var room map[uint32]*Connection
	if channel, ok := sm.channels[channelID]; ok {
		room = channel[mapID]
	}

	if room == nil {
		return nil
	}

	result := make([]*Connection, 0, len(room))
	for connID, conn := range room {
		if excludeConnID == 0 || connID != excludeConnID {
			result = append(result, conn)
		}
	}
	return result
}

func (sm *SceneManager) BroadcastToScene(channelID, mapID int, excludeConnID uint32, callback string, args ...any) {
	conns := sm.GetSceneConnections(channelID, mapID, excludeConnID)


	for _, conn := range conns {
		if err := conn.SendCallback(callback, args...); err != nil {
			sm.logger.Error("Failed to send callback",
				zap.Uint32("conn_id", conn.ID),
				zap.String("callback", callback),
				zap.Error(err))
		}
	}
}

func (sm *SceneManager) GetScenePlayerCount(channelID, mapID int) int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[mapID]; ok {
			return len(room)
		}
	}
	return 0
}

func (sm *SceneManager) GetConnectionRoom(channelID int, connID uint32) int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if channel, ok := sm.channels[channelID]; ok {
		for mapID, room := range channel {
			if _, exists := room[connID]; exists {
				return mapID
			}
		}
	}
	return 0
}

func (sm *SceneManager) IsConnectionInRoom(channelID, mapID int, connID uint32) bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[mapID]; ok {
			_, exists := room[connID]
			return exists
		}
	}
	return false
}

// GetSceneCharacterIDs returns a set of character IDs currently in the specified channel+room.
// This is used to filter database queries to only include players in the same channel.
func (sm *SceneManager) GetSceneCharacterIDs(channelID, mapID int) map[int64]struct{} {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make(map[int64]struct{})
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[mapID]; ok {
			for _, conn := range room {
				if charID := conn.GetCharacterID(); charID > 0 {
					result[charID] = struct{}{}
				}
			}
		}
	}
	return result
}


// AddToInstance registers a connection in a private room for a specific map.
// The public map room remains untouched; callers must explicitly opt into
// instance-aware scene operations for dungeon traffic.
func (sm *SceneManager) AddToInstance(channelID, mapID int, instanceID int64, conn *Connection) {
	if sm == nil || conn == nil || instanceID <= 0 {
		return
	}
	key := sceneInstanceKey{channelID: channelID, mapID: mapID, instanceID: instanceID}
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.instances == nil {
		sm.instances = make(map[sceneInstanceKey]map[uint32]*Connection)
	}
	if sm.instances[key] == nil {
		sm.instances[key] = make(map[uint32]*Connection)
	}
	sm.instances[key][conn.ID] = conn
	conn.SetSceneInstanceID(instanceID)
}

func (sm *SceneManager) RemoveFromInstance(channelID, mapID int, instanceID int64, connID uint32) {
	if sm == nil || instanceID <= 0 {
		return
	}
	key := sceneInstanceKey{channelID: channelID, mapID: mapID, instanceID: instanceID}
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if room := sm.instances[key]; room != nil {
		delete(room, connID)
		if len(room) == 0 {
			delete(sm.instances, key)
		}
	}
}

func (sm *SceneManager) MoveToInstance(channelID, oldMapID, newMapID int, instanceID int64, conn *Connection) {
	if sm == nil || conn == nil || instanceID <= 0 {
		return
	}
	_, characterID := conn.GetSceneInfo()
	sm.RemoveFromInstance(channelID, oldMapID, instanceID, conn.ID)
	conn.SetSceneInfo(newMapID, characterID)
	sm.AddToInstance(channelID, newMapID, instanceID, conn)
}

func (sm *SceneManager) GetInstanceConnections(channelID, mapID int, instanceID int64, excludeConnID uint32) []*Connection {
	if sm == nil || instanceID <= 0 {
		return nil
	}
	key := sceneInstanceKey{channelID: channelID, mapID: mapID, instanceID: instanceID}
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	room := sm.instances[key]
	result := make([]*Connection, 0, len(room))
	for connID, conn := range room {
		if excludeConnID == 0 || connID != excludeConnID {
			result = append(result, conn)
		}
	}
	return result
}

func (sm *SceneManager) BroadcastToInstance(channelID, mapID int, instanceID int64, excludeConnID uint32, callback string, args ...any) {
	for _, conn := range sm.GetInstanceConnections(channelID, mapID, instanceID, excludeConnID) {
		if err := conn.SendCallback(callback, args...); err != nil {
			sm.logger.Error("Failed to send instance callback",
				zap.Uint32("conn_id", conn.ID),
				zap.Int("channel_id", channelID),
				zap.Int("map_id", mapID),
				zap.Int64("instance_id", instanceID),
				zap.String("callback", callback),
				zap.Error(err))
		}
	}
}

func (sm *SceneManager) GetInstancePlayerCount(channelID, mapID int, instanceID int64) int {
	return len(sm.GetInstanceConnections(channelID, mapID, instanceID, 0))
}


// EnterInstance moves a connection out of every public room in its channel
// and into the requested private room. It is the only supported way to begin
// an instance session; AddToInstance is retained for low-level setup/tests.
func (sm *SceneManager) EnterInstance(channelID, mapID int, instanceID int64, conn *Connection) {
	if sm == nil || conn == nil || instanceID <= 0 || mapID <= 0 {
		return
	}
	_, charID := conn.GetSceneInfo()
	sm.mu.Lock()
	for roomMapID, room := range sm.channels[channelID] {
		delete(room, conn.ID)
		if len(room) == 0 {
			delete(sm.channels[channelID], roomMapID)
		}
	}
	for key, room := range sm.instances {
		if key.channelID == channelID {
			delete(room, conn.ID)
			if len(room) == 0 {
				delete(sm.instances, key)
			}
		}
	}
	key := sceneInstanceKey{channelID: channelID, mapID: mapID, instanceID: instanceID}
	if sm.instances == nil {
		sm.instances = make(map[sceneInstanceKey]map[uint32]*Connection)
	}
	if sm.instances[key] == nil {
		sm.instances[key] = make(map[uint32]*Connection)
	}
	sm.instances[key][conn.ID] = conn
	sm.mu.Unlock()
	conn.SetSceneInfo(mapID, charID)
	conn.SetSceneInstanceID(instanceID)
}

// LeaveInstance removes a connection from its private room and places it in
// a public map room. The caller is responsible for sending scene callbacks.
func (sm *SceneManager) LeaveInstance(channelID, oldMapID, publicMapID int, conn *Connection) {
	if sm == nil || conn == nil || publicMapID <= 0 {
		return
	}
	instanceID := conn.GetSceneInstanceID()
	_, charID := conn.GetSceneInfo()
	if instanceID > 0 {
		sm.RemoveFromInstance(channelID, oldMapID, instanceID, conn.ID)
	}
	conn.ClearSceneInstanceID()
	conn.SetSceneInfo(publicMapID, charID)
	sm.AddToScene(channelID, publicMapID, conn)
}

// GetInstanceCharacterIDs returns only characters in one private room.
func (sm *SceneManager) GetInstanceCharacterIDs(channelID, mapID int, instanceID int64) map[int64]struct{} {
	result := make(map[int64]struct{})
	for _, conn := range sm.GetInstanceConnections(channelID, mapID, instanceID, 0) {
		if charID := conn.GetCharacterID(); charID > 0 {
			result[charID] = struct{}{}
		}
	}
	return result
}

// GetSceneCharacterIDsForConnection respects the caller's private instance.
func (sm *SceneManager) GetSceneCharacterIDsForConnection(conn *Connection, channelID, mapID int) map[int64]struct{} {
	if conn != nil && conn.GetSceneInstanceID() > 0 {
		return sm.GetInstanceCharacterIDs(channelID, mapID, conn.GetSceneInstanceID())
	}
	return sm.GetSceneCharacterIDs(channelID, mapID)
}

// BroadcastToConnectionScene sends to the caller's private instance when
// present, otherwise to the normal public map room.
func (sm *SceneManager) BroadcastToConnectionScene(conn *Connection, channelID, mapID int, excludeConnID uint32, callback string, args ...any) {
	if conn != nil && conn.GetSceneInstanceID() > 0 {
		sm.BroadcastToInstance(channelID, mapID, conn.GetSceneInstanceID(), excludeConnID, callback, args...)
		return
	}
	sm.BroadcastToScene(channelID, mapID, excludeConnID, callback, args...)
}
