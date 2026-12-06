package rtmp

import (
	"errors"
	"testing"

	pkgerrors "mcgame-server/pkg/errors"
	"go.uber.org/zap/zaptest"
)

func newBootstrapTestConnection(t *testing.T) (*Connection, *RPCDispatcher) {
	t.Helper()
	logger := zaptest.NewLogger(t)
	dispatcher := NewRPCDispatcher(logger)
	return NewConnection(700, nil, dispatcher, logger), dispatcher
}

func TestBootstrapGlobal_UsesSharedAuthenticationAndInitializesOnlineList(t *testing.T) {
	conn, dispatcher := newBootstrapTestConnection(t)
	defer conn.Close()

	var got []interface{}
	dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		got = append([]interface{}{}, args...)
		ctx.Connection.SetSession("session-1", "account-1", "player")
		return nil, nil
	})

	err := conn.BootstrapGlobal(GlobalBootstrapRequest{
		ConnectType: "G", Username: "player", Password: "secret",
		Time: "1700000000", BySession: "false", Hash: "proof",
	})
	if err != nil {
		t.Fatalf("BootstrapGlobal returned error: %v", err)
	}
	if len(got) != 6 || got[0] != "G" || got[1] != "player" || got[2] != "secret" || got[5] != "proof" {
		t.Fatalf("unexpected onConnectAuth arguments: %#v", got)
	}
	session := conn.GetSession()
	if session.AccountID != "account-1" || session.AppName != "tcn" {
		t.Fatalf("unexpected logical session: %#v", session)
	}
	if !session.NeedOnLineList || session.OnLineListConfirmed || session.OnLineListStop == nil {
		t.Fatal("global online-list retry state was not initialized")
	}
}

func TestBootstrapGlobal_RejectsMissingCredentials(t *testing.T) {
	conn, _ := newBootstrapTestConnection(t)
	err := conn.BootstrapGlobal(GlobalBootstrapRequest{Username: "player"})
	if err == nil {
		t.Fatal("expected missing credentials to be rejected")
	}
	conn.Close()
}

func TestBootstrapGlobal_MapsAuthenticationFailure(t *testing.T) {
	conn, dispatcher := newBootstrapTestConnection(t)
	dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		return nil, pkgerrors.ErrInvalidCredentials
	})
	err := conn.BootstrapGlobal(GlobalBootstrapRequest{ConnectType: "G", Username: "player", Password: "wrong"})
	if err == nil {
		t.Fatal("expected authentication error")
	}
	var closeErr *ConnectionCloseError
	if !errors.As(err, &closeErr) || closeErr.ApplicationCode() != ErrLoginFailed {
		t.Fatalf("expected login-failed close error, got %#v", err)
	}
	conn.Close()
}

func TestBootstrapScene_UsesServerLineContextAndSharedAuthentication(t *testing.T) {
	conn, dispatcher := newBootstrapTestConnection(t)
	defer conn.Close()

	var got []interface{}
	dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		got = append([]interface{}{}, args...)
		ctx.Connection.SetSession("session-2", "account-2", "player")
		return nil, nil
	})
	if err := conn.BootstrapScene(SceneBootstrapRequest{
		ConnectType: "G", Username: "player", Password: "secret",
		Time: "1700000000", BySession: "false", LineID: 2,
	}); err != nil {
		t.Fatalf("BootstrapScene returned error: %v", err)
	}
	if len(got) != 6 || got[0] != "G" || got[5] != "" {
		t.Fatalf("unexpected scene authentication arguments: %#v", got)
	}
	if conn.GetAppName() != "line/2" || conn.GetChannelID() != 2 {
		t.Fatalf("server line context not applied: app=%q channel=%d", conn.GetAppName(), conn.GetChannelID())
	}
}

func TestBootstrapScene_RejectsNegativeLine(t *testing.T) {
	conn, _ := newBootstrapTestConnection(t)
	err := conn.BootstrapScene(SceneBootstrapRequest{Username: "player", Password: "secret", LineID: -1})
	if err == nil {
		t.Fatal("expected invalid line to be rejected")
	}
	conn.Close()
}
