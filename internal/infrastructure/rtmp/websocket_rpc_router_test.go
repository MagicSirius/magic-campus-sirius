package rtmp

import (
	"testing"

	"mcgame-server/internal/infrastructure/config"
	"go.uber.org/zap"
)

func TestWebSocketRPCRouterRequiresRoleAllowListAndAuthenticatedSession(t *testing.T) {
	logger := zap.NewNop()
	dispatcher := NewRPCDispatcher(logger)
	called := false
	dispatcher.Register("getLineInfo", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		called = true
		return nil, nil
	})
	server := NewServer(config.RTMPConfig{}, logger, dispatcher)
	socket := &fakeWebSocketMessageConn{}
	session, err := server.NewWebSocketSession(socket)
	if err != nil { t.Fatal(err) }
	defer session.Close()

	router := NewWebSocketRPCRouter(NewWebSocketRPCPolicy([]string{"getLineInfo"}, []string{"sceneLogin"}))
	req := WebSocketRPCRequest{Version: 1, Type: "rpc", Connection: "global", RequestID: "1", Method: "getLineInfo"}
	if err := router.Route(session, req, nil); err == nil { t.Fatal("unauthenticated request must be rejected") }

	session.Global.SetSession("s1", "account-1", "")
	session.Scene.SetSession("s2", "account-1", "")
	if err := router.Route(session, req, nil); err != nil { t.Fatalf("allowed authenticated RPC rejected: %v", err) }
	if !called { t.Fatal("allowed RPC handler was not called") }

	req.Method = "chatGM"
	if err := router.Route(session, req, nil); err == nil { t.Fatal("method outside allow-list must be rejected") }
	req.Method = "onConnectAuth"
	if err := router.Route(session, req, nil); err == nil { t.Fatal("bootstrap RPC must not be callable from browser messages") }
}

func TestWebSocketRPCRouterEnforcesLogicalRoleAndAccountIsolation(t *testing.T) {
	logger := zap.NewNop()
	dispatcher := NewRPCDispatcher(logger)
	called := false
	dispatcher.Register("sceneLogin", func(ctx *RPCContext, args []interface{}) (interface{}, error) { called = true; return nil, nil })
	server := NewServer(config.RTMPConfig{}, logger, dispatcher)
	session, err := server.NewWebSocketSession(&fakeWebSocketMessageConn{})
	if err != nil { t.Fatal(err) }
	defer session.Close()
	session.Global.SetSession("s1", "account-1", "")
	session.Scene.SetSession("s2", "account-2", "")

	router := NewWebSocketRPCRouter(NewWebSocketRPCPolicy(nil, []string{"sceneLogin"}))
	req := WebSocketRPCRequest{Version: 1, Type: "rpc", Connection: "global", RequestID: "2", Method: "sceneLogin"}
	if err := router.Route(session, req, nil); err == nil { t.Fatal("scene-only method must not be allowed on global connection") }
	req.Connection = "scene"
	if err := router.Route(session, req, nil); err == nil { t.Fatal("scene connection for a different account must be rejected") }
	if called { t.Fatal("rejected RPC must not invoke handler") }
}


func TestWebSocketRPCRouterAllowsCharacterSelectionOnlyOnAuthenticatedScene(t *testing.T) {
	logger := zap.NewNop()
	dispatcher := NewRPCDispatcher(logger)
	called := false
	dispatcher.Register("chooseCharactor", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		called = true
		if len(args) != 1 || args[0] != float64(42) {
			t.Fatalf("unexpected chooseCharactor args: %#v", args)
		}
		return nil, nil
	})
	server := NewServer(config.RTMPConfig{}, logger, dispatcher)
	session, err := server.NewWebSocketSession(&fakeWebSocketMessageConn{})
	if err != nil { t.Fatal(err) }
	defer session.Close()
	session.Global.SetSession("global-session", "account-1", "player")
	session.Scene.SetSession("scene-session", "account-1", "player")

	router := NewWebSocketRPCRouter(NewWebSocketRPCPolicy(nil, []string{"chooseCharactor"}))
	req := WebSocketRPCRequest{Version: 1, Type: "rpc", Connection: "scene", RequestID: "select-1", Method: "chooseCharactor"}
	if err := router.Route(session, req, []interface{}{float64(42)}); err != nil {
		t.Fatalf("authenticated scene character selection rejected: %v", err)
	}
	if !called { t.Fatal("chooseCharactor handler was not invoked") }

	req.Connection = "global"
	if err := router.Route(session, req, []interface{}{float64(42)}); err == nil {
		t.Fatal("chooseCharactor must be rejected on global connection")
	}
}

func TestWebSocketRPCRouterBlocksAuthenticationBootstrapMethods(t *testing.T) {
	server := NewServer(config.RTMPConfig{}, zap.NewNop(), NewRPCDispatcher(zap.NewNop()))
	session, err := server.NewWebSocketSession(&fakeWebSocketMessageConn{})
	if err != nil { t.Fatal(err) }
	defer session.Close()
	session.Global.SetSession("global-session", "account-1", "player")
	session.Scene.SetSession("scene-session", "account-1", "player")
	router := NewWebSocketRPCRouter(NewWebSocketRPCPolicy([]string{"onConnectAuth", "sendCharList", "icl"}, []string{"onConnectAuth", "sendCharList", "icl"}))
	for _, method := range []string{"onConnectAuth", "sendCharList", "icl"} {
		req := WebSocketRPCRequest{Version: 1, Type: "rpc", Connection: "global", RequestID: method, Method: method}
		if err := router.Route(session, req, nil); err == nil {
			t.Errorf("bootstrap method %q must be blocked even if configured", method)
		}
	}
}
