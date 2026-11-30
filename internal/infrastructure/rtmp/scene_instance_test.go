package rtmp

import (
	"testing"

	"go.uber.org/zap"
)

func newSceneTestConnection(id uint32) *Connection {
	return NewConnection(id, nil, nil, zap.NewNop())
}

func TestSceneManagerKeepsDungeonInstancesIsolated(t *testing.T) {
	manager := NewSceneManager()
	partyA1 := newSceneTestConnection(1)
	partyA2 := newSceneTestConnection(2)
	partyB1 := newSceneTestConnection(3)
	public := newSceneTestConnection(4)

	manager.AddToInstance(1, 517, 1001, partyA1)
	manager.AddToInstance(1, 517, 1001, partyA2)
	manager.AddToInstance(1, 517, 2002, partyB1)
	manager.AddToScene(1, 517, public)

	if got := manager.GetInstancePlayerCount(1, 517, 1001); got != 2 {
		t.Fatalf("party A instance count = %d, want 2", got)
	}
	if got := manager.GetInstancePlayerCount(1, 517, 2002); got != 1 {
		t.Fatalf("party B instance count = %d, want 1", got)
	}
	if got := manager.GetScenePlayerCount(1, 517); got != 1 {
		t.Fatalf("public map room count = %d, want 1", got)
	}

	partyAConnections := manager.GetInstanceConnections(1, 517, 1001, 0)
	if len(partyAConnections) != 2 {
		t.Fatalf("party A connections = %d, want 2", len(partyAConnections))
	}
	for _, conn := range partyAConnections {
		if conn.ID == partyB1.ID || conn.ID == public.ID {
			t.Fatalf("connection %d leaked into party A instance", conn.ID)
		}
	}
	if got := partyA1.GetSceneInstanceID(); got != 1001 {
		t.Fatalf("connection instance id = %d, want 1001", got)
	}
}

func TestSceneManagerMovesConnectionBetweenFloorsWithinInstance(t *testing.T) {
	manager := NewSceneManager()
	conn := newSceneTestConnection(10)
	manager.AddToInstance(2, 517, 9001, conn)

	manager.MoveToInstance(2, 517, 518, 9001, conn)

	if got := manager.GetInstancePlayerCount(2, 517, 9001); got != 0 {
		t.Fatalf("old floor count = %d, want 0", got)
	}
	if got := manager.GetInstancePlayerCount(2, 518, 9001); got != 1 {
		t.Fatalf("new floor count = %d, want 1", got)
	}
	if got := manager.GetInstancePlayerCount(2, 518, 9002); got != 0 {
		t.Fatalf("different instance count = %d, want 0", got)
	}
	if got := conn.GetSceneInstanceID(); got != 9001 {
		t.Fatalf("connection lost instance id: got %d, want 9001", got)
	}
}

func TestSceneManagerRejectsInvalidInstanceIDs(t *testing.T) {
	manager := NewSceneManager()
	conn := newSceneTestConnection(20)

	manager.AddToInstance(1, 517, 0, conn)
	manager.AddToInstance(1, 517, -1, conn)

	if got := manager.GetInstancePlayerCount(1, 517, 0); got != 0 {
		t.Fatalf("invalid instance count = %d, want 0", got)
	}
	if got := conn.GetSceneInstanceID(); got != 0 {
		t.Fatalf("invalid instance changed connection state to %d", got)
	}
}
