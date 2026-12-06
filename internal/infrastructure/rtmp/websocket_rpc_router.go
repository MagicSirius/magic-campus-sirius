package rtmp

import (
	"errors"
	"fmt"
)

// WebSocketRPCPolicy is intentionally explicit: no registered game RPC is
// exposed to browsers unless it is listed for that logical connection role.
type WebSocketRPCPolicy struct {
	Global map[string]struct{}
	Scene  map[string]struct{}
}

func NewWebSocketRPCPolicy(globalMethods, sceneMethods []string) WebSocketRPCPolicy {
	p := WebSocketRPCPolicy{Global: make(map[string]struct{}, len(globalMethods)), Scene: make(map[string]struct{}, len(sceneMethods))}
	for _, method := range globalMethods {
		if method != "" { p.Global[method] = struct{}{} }
	}
	for _, method := range sceneMethods {
		if method != "" { p.Scene[method] = struct{}{} }
	}
	return p
}

func (p WebSocketRPCPolicy) Allows(role, method string) bool {
	var methods map[string]struct{}
	switch role {
	case "global":
		methods = p.Global
	case "scene":
		methods = p.Scene
	default:
		return false
	}
	_, ok := methods[method]
	return ok
}

// WebSocketRPCRouter routes a validated inbound request only to the logical
// connection selected by its role. Authentication is checked from the
// server-populated SessionContext, never from browser-supplied identifiers.
type WebSocketRPCRouter struct {
	policy WebSocketRPCPolicy
}

func NewWebSocketRPCRouter(policy WebSocketRPCPolicy) *WebSocketRPCRouter {
	return &WebSocketRPCRouter{policy: policy}
}

func (r *WebSocketRPCRouter) Route(session *WebSocketSession, req WebSocketRPCRequest, args []interface{}) error {
	if r == nil || session == nil {
		return errors.New("websocket session is unavailable")
	}
	if req.Type != "rpc" || req.Version != WebSocketProtocolVersion {
		return errors.New("unsupported websocket request")
	}
	if !r.policy.Allows(req.Connection, req.Method) {
		return fmt.Errorf("RPC method %q is not allowed for %s connection", req.Method, req.Connection)
	}

	var conn *Connection
	switch req.Connection {
	case "global":
		conn = session.Global
	case "scene":
		conn = session.Scene
	default:
		return errors.New("invalid logical connection role")
	}
	if conn == nil {
		return errors.New("logical connection is unavailable")
	}
	state := conn.GetSession()
	if state == nil || state.AccountID == "" {
		return errors.New("authentication required")
	}
	if req.Connection == "scene" && (session.Global == nil || session.Global.GetSession() == nil || state.AccountID != session.Global.GetSession().AccountID) {
		return errors.New("scene account does not match authenticated global account")
	}
	switch req.Method {
	case "onConnectAuth", "sendCharList", "icl":
		return errors.New("authentication and character-list bootstrap methods cannot be invoked through browser RPC")
	case "getLineInfo":
		if req.Connection != "global" {
			return errors.New("getLineInfo is only available on the global connection")
		}
	case "chooseCharactor":
		if req.Connection != "scene" {
			return errors.New("chooseCharactor is only available on the scene connection")
		}
	}
transport, ok := conn.GetTransport().(*WebSocketLogicalTransport)
	if !ok {
		return errors.New("logical connection transport is unavailable")
	}
	transport.registerRequest(req.TransactionID, req.RequestID)
	defer transport.clearRequest(req.TransactionID)
	return conn.HandleRPCRequest(req.Method, req.TransactionID, args)
}
