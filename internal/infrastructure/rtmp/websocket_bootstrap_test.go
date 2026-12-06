package rtmp

import (
	"errors"
	"testing"

	"mcgame-server/internal/infrastructure/config"
	pkgerrors "mcgame-server/pkg/errors"
	"go.uber.org/zap"
)

func TestWebSocketSessionBootstrapAuthenticatesBothLogicalConnections(t *testing.T) {
	logger := zap.NewNop()
	dispatcher := NewRPCDispatcher(logger)
	dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		ctx.Connection.SetSession("session", "account-1", "player")
		return nil, nil
	})
	server := NewServer(config.RTMPConfig{}, logger, dispatcher)
	session, err := server.NewWebSocketSession(&fakeWebSocketMessageConn{})
	if err != nil { t.Fatal(err) }
	defer session.Close()

	req := WebSocketBootstrapRequest{
		Global: GlobalBootstrapRequest{ConnectType:"G", Username:"player", Password:"secret", Time:"1700000000", BySession:"false"},
		Scene: SceneBootstrapRequest{ConnectType:"G", Username:"player", Password:"secret", Time:"1700000000", BySession:"false", LineID:1},
	}
	if err := session.Bootstrap(req); err != nil { t.Fatalf("Bootstrap failed: %v", err) }
	if session.Global.GetSession().AccountID != "account-1" || session.Scene.GetSession().AccountID != "account-1" {
		t.Fatal("both logical connections must resolve to the same server-authenticated account")
	}
}

func TestWebSocketSessionBootstrapClosesBothConnectionsOnSceneFailure(t *testing.T) {
	logger := zap.NewNop()
	dispatcher := NewRPCDispatcher(logger)
	calls := 0
	dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		calls++
		if calls == 1 {
			ctx.Connection.SetSession("global-session", "account-1", "player")
			return nil, nil
		}
		return nil, pkgerrors.ErrInvalidCredentials
	})
	server := NewServer(config.RTMPConfig{}, logger, dispatcher)
	session, err := server.NewWebSocketSession(&fakeWebSocketMessageConn{})
	if err != nil { t.Fatal(err) }

	req := WebSocketBootstrapRequest{
		Global: GlobalBootstrapRequest{ConnectType:"G", Username:"player", Password:"secret", Time:"1700000000", BySession:"false"},
		Scene: SceneBootstrapRequest{ConnectType:"G", Username:"player", Password:"secret", Time:"1700000000", BySession:"false", LineID:1},
	}
	if err := session.Bootstrap(req); err == nil { t.Fatal("expected scene authentication failure") }
	if got := server.ConnectionCount(); got != 0 { t.Fatalf("expected failed bootstrap to remove both connections, got %d", got) }
	if err := session.Close(); err != nil { t.Fatalf("close after failed bootstrap must be idempotent: %v", err) }
}

func TestWebSocketSessionBootstrapRejectsMismatchedCredentialsBeforeAuth(t *testing.T) {
	logger := zap.NewNop()
	dispatcher := NewRPCDispatcher(logger)
	called := false
	dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) { called = true; return nil, errors.New("unexpected") })
	server := NewServer(config.RTMPConfig{}, logger, dispatcher)
	session, err := server.NewWebSocketSession(&fakeWebSocketMessageConn{})
	if err != nil { t.Fatal(err) }

	req := WebSocketBootstrapRequest{
		Global: GlobalBootstrapRequest{ConnectType:"G", Username:"player", Password:"secret", Time:"t", BySession:"false"},
		Scene: SceneBootstrapRequest{ConnectType:"G", Username:"other", Password:"secret", Time:"t", BySession:"false", LineID:1},
	}
	if err := session.Bootstrap(req); err == nil { t.Fatal("expected mismatched credentials to be rejected") }
	if called { t.Fatal("authentication must not run for mismatched credentials") }
	if got := server.ConnectionCount(); got != 0 { t.Fatalf("expected allocated connections cleaned up, got %d", got) }
}
