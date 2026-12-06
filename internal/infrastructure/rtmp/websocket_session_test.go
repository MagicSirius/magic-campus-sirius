package rtmp

import (
	"testing"

	"mcgame-server/internal/infrastructure/config"
	"go.uber.org/zap"
)

func TestWebSocketSessionOwnsAndCleansBothLogicalConnections(t *testing.T) {
	server := NewServer(config.RTMPConfig{}, zap.NewNop(), NewRPCDispatcher(zap.NewNop()))
	socket := &fakeWebSocketMessageConn{}

	session, err := server.NewWebSocketSession(socket)
	if err != nil {
		t.Fatalf("NewWebSocketSession returned error: %v", err)
	}
	if session.Global == nil || session.Scene == nil {
		t.Fatal("expected both logical connections")
	}
	if session.Global.ID == session.Scene.ID {
		t.Fatal("global and scene connections must have distinct IDs")
	}
	if server.ConnectionCount() != 2 {
		t.Fatalf("expected two registered connections, got %d", server.ConnectionCount())
	}
	if session.Global.GetTransport().Kind() != "websocket-json-v1/global" {
		t.Fatalf("unexpected global transport: %s", session.Global.GetTransport().Kind())
	}
	if session.Scene.GetTransport().Kind() != "websocket-json-v1/scene" {
		t.Fatalf("unexpected scene transport: %s", session.Scene.GetTransport().Kind())
	}

	if err := session.Close(); err != nil {
		t.Fatalf("session close returned error: %v", err)
	}
	if err := session.Close(); err != nil {
		t.Fatalf("second session close should be idempotent: %v", err)
	}
	if got := server.ConnectionCount(); got != 0 {
		t.Fatalf("expected both connections removed, got %d", got)
	}
	socket.mu.Lock()
	defer socket.mu.Unlock()
	if !socket.closed {
		t.Fatal("expected physical WebSocket to close after logical connections")
	}
}
