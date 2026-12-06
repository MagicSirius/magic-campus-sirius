package rtmp

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/infrastructure/config"
	"go.uber.org/zap"
)

func TestGatewayPostAuthErrorsUseSharedSerializedTransport(t *testing.T) {
	socket := &fakeWebSocketMessageConn{}
	server := NewServer(config.RTMPConfig{}, zap.NewNop(), NewRPCDispatcher(zap.NewNop()))
	session, err := server.NewWebSocketSession(socket)
	if err != nil { t.Fatal(err) }
	defer session.Close()

	gateway := &WebSocketGateway{}
	gateway.writeSessionProtocolError(session, "invalid request")
	gateway.writeSessionRPCError(session, "scene", "blocked-request", 17, "request not permitted")

	socket.mu.Lock()
	messages := append([][]byte(nil), socket.messages...)
	socket.mu.Unlock()
	if len(messages) != 2 { t.Fatalf("expected 2 serialized messages, got %d", len(messages)) }

	var protocolErr, rpcErr WebSocketEnvelope
	if err := json.Unmarshal(messages[0], &protocolErr); err != nil { t.Fatal(err) }
	if err := json.Unmarshal(messages[1], &rpcErr); err != nil { t.Fatal(err) }
	if protocolErr.Type != "error" || protocolErr.Error != "invalid request" {
		t.Fatalf("unexpected protocol error envelope: %#v", protocolErr)
	}
	if rpcErr.Type != "rpc.error" || rpcErr.Connection != "scene" || rpcErr.RequestID != "blocked-request" || rpcErr.TransactionID != 17 {
		t.Fatalf("unexpected RPC error envelope: %#v", rpcErr)
	}
}
