package rtmp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/net/websocket"
	"go.uber.org/zap"
)

const (
	webSocketAuthFrameType = "auth"
	webSocketAuthTokenMax  = 4096
)

// WebSocketGateway serves the browser transport. The line ID is resolved by
// server configuration and never accepted from the browser authentication frame.
type WebSocketGateway struct {
	server  *Server
	origins WebSocketOriginPolicy
	lineID  int
	router  *WebSocketRPCRouter
	logger  *zap.Logger
}

type webSocketAuthFrame struct {
	Version int    `json:"version"`
	Type    string `json:"type"`
	Token   string `json:"token"`
}

type webSocketConnAdapter struct {
	conn *websocket.Conn
}

func (a *webSocketConnAdapter) WriteMessage(messageType int, data []byte) error {
	if a == nil || a.conn == nil {
		return errors.New("websocket connection is unavailable")
	}
	if messageType != webSocketTextMessage {
		return errors.New("only text WebSocket messages are supported")
	}
	a.conn.PayloadType = websocket.TextFrame
	return websocket.Message.Send(a.conn, data)
}

func (a *webSocketConnAdapter) Close() error {
	if a == nil || a.conn == nil {
		return nil
	}
	return a.conn.Close()
}

func NewWebSocketGateway(server *Server, origins WebSocketOriginPolicy, lineID int, router *WebSocketRPCRouter, logger *zap.Logger) (*WebSocketGateway, error) {
	if server == nil {
		return nil, errors.New("game server is required")
	}
	if lineID < 0 {
		return nil, errors.New("server-resolved line ID must not be negative")
	}
	if len(origins.Allowed) == 0 {
		return nil, errors.New("at least one explicit WebSocket Origin is required")
	}
	if router == nil {
		return nil, errors.New("WebSocket RPC router is required")
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &WebSocketGateway{server: server, origins: origins, lineID: lineID, router: router, logger: logger}, nil
}

func (g *WebSocketGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if g == nil {
		http.Error(w, "WebSocket gateway unavailable", http.StatusServiceUnavailable)
		return
	}
	origin := r.Header.Get("Origin")
	if !g.origins.Allows(origin) {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return
	}
	server := websocket.Server{
		Handshake: func(config *websocket.Config, req *http.Request) error {
			if !g.origins.Allows(req.Header.Get("Origin")) {
				return fmt.Errorf("origin not allowed")
			}
			return nil
		},
		Handler: websocket.Handler(g.handleConnection),
	}
	server.ServeHTTP(w, r)
}

func (g *WebSocketGateway) handleConnection(ws *websocket.Conn) {
	if ws == nil {
		return
	}
	defer ws.Close()
	ws.PayloadType = websocket.TextFrame
	ws.MaxPayloadBytes = webSocketMaxEnvelopeSize

	var authPayload []byte
	if err := websocket.Message.Receive(ws, &authPayload); err != nil {
		g.logger.Debug("WebSocket auth frame rejected", zap.Error(err))
		return
	}
	if len(authPayload) == 0 || len(authPayload) > webSocketMaxEnvelopeSize {
		g.writeProtocolError(ws, "invalid authentication frame")
		return
	}
	var auth webSocketAuthFrame
	if err := json.Unmarshal(authPayload, &auth); err != nil {
		g.writeProtocolError(ws, "invalid authentication frame")
		return
	}
	if auth.Version != WebSocketProtocolVersion || auth.Type != webSocketAuthFrameType ||
		auth.Token == "" || len(auth.Token) > webSocketAuthTokenMax {
		g.writeProtocolError(ws, "invalid authentication frame")
		return
	}

	session, err := g.server.NewWebSocketSession(&webSocketConnAdapter{conn: ws})
	if err != nil {
		g.logger.Warn("WebSocket session allocation failed", zap.Error(err))
		g.writeProtocolError(ws, "session unavailable")
		return
	}
	defer session.Close()

	bootstrap := WebSocketBootstrapRequest{
		Global: GlobalBootstrapRequest{
			ConnectType: "G",
			Password:    auth.Token,
			BySession:   "sirius_token",
		},
		Scene: SceneBootstrapRequest{
			ConnectType: "G",
			Password:    auth.Token,
			BySession:   "sirius_token",
			LineID:      g.lineID,
		},
	}
	if err := session.Bootstrap(bootstrap); err != nil {
		g.logger.Info("WebSocket token bootstrap rejected", zap.Error(err))
		g.writeSessionProtocolError(session, "authentication failed")
		return
	}

	_ = session.Global.SendCallback("onWebSocketReady", map[string]interface{}{"version": WebSocketProtocolVersion})
	for {
		var payload []byte
		if err := websocket.Message.Receive(ws, &payload); err != nil {
			return
		}
		if len(payload) == 0 || len(payload) > webSocketMaxEnvelopeSize {
			g.writeSessionProtocolError(session, "invalid request")
			return
		}
		req, args, err := DecodeWebSocketRPCRequest(payload)
		if err != nil {
			g.writeSessionProtocolError(session, "invalid request")
			return
		}
		if err := g.router.Route(session, req, args); err != nil {
			g.logger.Debug("WebSocket RPC rejected", zap.String("method", req.Method), zap.Error(err))
			g.writeSessionRPCError(session, req.Connection, req.RequestID, req.TransactionID, "request not permitted")
		}
	}
}

func (g *WebSocketGateway) writeProtocolError(ws *websocket.Conn, message string) {
	data, _ := json.Marshal(WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "error", Error: message})
	_ = websocket.Message.Send(ws, data)
}

func (g *WebSocketGateway) writeSessionProtocolError(session *WebSocketSession, message string) {
	if session == nil || session.Global == nil {
		return
	}
	transport, ok := session.Global.GetTransport().(*WebSocketLogicalTransport)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), WebSocketWriteTimeout())
	defer cancel()
	_ = transport.write(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "error", Error: message}, true)
}

func (g *WebSocketGateway) writeSessionRPCError(session *WebSocketSession, role, requestID string, txID int64, message string) {
	if session == nil {
		return
	}
	var conn *Connection
	if role == "scene" {
		conn = session.Scene
	} else {
		conn = session.Global
	}
	if conn == nil {
		return
	}
	transport, ok := conn.GetTransport().(*WebSocketLogicalTransport)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), WebSocketWriteTimeout())
	defer cancel()
	_ = transport.write(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "rpc.error", RequestID: requestID, TransactionID: txID, Error: message}, true)
}
