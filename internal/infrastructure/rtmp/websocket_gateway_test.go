package rtmp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"mcgame-server/internal/infrastructure/config"
	"go.uber.org/zap"
)

func TestNewWebSocketGatewayRequiresExplicitOriginAndRouter(t *testing.T) {
	server := NewServer(config.RTMPConfig{}, zap.NewNop(), NewRPCDispatcher(zap.NewNop()))
	router := NewWebSocketRPCRouter(NewWebSocketRPCPolicy(nil, nil))
	if _, err := NewWebSocketGateway(server, WebSocketOriginPolicy{}, 1, router, zap.NewNop()); err == nil {
		t.Fatal("empty origin allow-list must be rejected")
	}
	if _, err := NewWebSocketGateway(server, WebSocketOriginPolicy{Allowed: []string{"https://game.example.com"}}, 1, nil, zap.NewNop()); err == nil {
		t.Fatal("missing RPC router must be rejected")
	}
	if _, err := NewWebSocketGateway(server, WebSocketOriginPolicy{Allowed: []string{"https://game.example.com"}}, -1, router, zap.NewNop()); err == nil {
		t.Fatal("negative server line must be rejected")
	}
}

func TestWebSocketGatewayRejectsUntrustedOriginBeforeUpgrade(t *testing.T) {
	server := NewServer(config.RTMPConfig{}, zap.NewNop(), NewRPCDispatcher(zap.NewNop()))
	router := NewWebSocketRPCRouter(NewWebSocketRPCPolicy(nil, nil))
	gateway, err := NewWebSocketGateway(server, WebSocketOriginPolicy{Allowed: []string{"https://game.example.com"}}, 1, router, zap.NewNop())
	if err != nil { t.Fatal(err) }

	req := httptest.NewRequest(http.MethodGet, "/gateway", nil)
	req.Header.Set("Origin", "https://attacker.example")
	rec := httptest.NewRecorder()
	gateway.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden { t.Fatalf("expected 403, got %d", rec.Code) }
	if server.ConnectionCount() != 0 { t.Fatal("rejected origin must not allocate game connections") }
}

func TestWebSocketGatewayRejectsMissingOrigin(t *testing.T) {
	server := NewServer(config.RTMPConfig{}, zap.NewNop(), NewRPCDispatcher(zap.NewNop()))
	router := NewWebSocketRPCRouter(NewWebSocketRPCPolicy(nil, nil))
	gateway, err := NewWebSocketGateway(server, WebSocketOriginPolicy{Allowed: []string{"https://game.example.com"}}, 1, router, zap.NewNop())
	if err != nil { t.Fatal(err) }

	req := httptest.NewRequest(http.MethodGet, "/gateway", nil)
	rec := httptest.NewRecorder()
	gateway.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden { t.Fatalf("expected 403 for missing Origin, got %d", rec.Code) }
}
