package rtmp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

const (
	WebSocketMaxMethodLength = 128
	WebSocketMaxRequestIDLength = 128
	WebSocketMaxArguments = 128
)

// WebSocketOriginPolicy is an explicit allow-list. Empty allow-lists reject
// browser origins; wildcard origins are intentionally unsupported.
type WebSocketOriginPolicy struct {
	Allowed []string
}

func (p WebSocketOriginPolicy) Allows(origin string) bool {
	if origin == "" || len(p.Allowed) == 0 {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return false
	}
	candidate := strings.ToLower(u.Scheme + "://" + u.Host)
	for _, allowed := range p.Allowed {
		a, err := url.Parse(allowed)
		if err != nil || a.Host == "" || a.User != nil || (a.Scheme != "https" && a.Scheme != "http") {
			continue
		}
		if strings.ToLower(a.Scheme+"://"+a.Host) == candidate {
			return true
		}
	}
	return false
}

// WebSocketRPCRequest is the only accepted inbound application message in v1.
// Connection is restricted to the two logical roles and never maps to an
// arbitrary server connection ID.
type WebSocketRPCRequest struct {
	Version int `json:"version"`
	Type string `json:"type"`
	Connection string `json:"connection"`
	RequestID string `json:"requestId"`
	Method string `json:"method"`
	TransactionID int64 `json:"transactionId,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

func DecodeWebSocketRPCRequest(data []byte) (WebSocketRPCRequest, []interface{}, error) {
	if len(data) == 0 || len(data) > webSocketMaxEnvelopeSize {
		return WebSocketRPCRequest{}, nil, errors.New("invalid websocket message size")
	}
	var req WebSocketRPCRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return req, nil, fmt.Errorf("invalid websocket request: %w", err)
	}
	if req.Version != WebSocketProtocolVersion {
		return req, nil, fmt.Errorf("unsupported websocket protocol version: %d", req.Version)
	}
	if req.Type != "rpc" {
		return req, nil, fmt.Errorf("unsupported inbound message type %q", req.Type)
	}
	if req.Connection != "global" && req.Connection != "scene" {
		return req, nil, errors.New("connection must be global or scene")
	}
	if req.RequestID == "" || len(req.RequestID) > WebSocketMaxRequestIDLength {
		return req, nil, errors.New("invalid requestId")
	}
	if req.Method == "" || len(req.Method) > WebSocketMaxMethodLength {
		return req, nil, errors.New("invalid RPC method")
	}
	if req.TransactionID < 0 {
		return req, nil, errors.New("invalid transactionId")
	}
	if len(req.Payload) == 0 {
		return req, nil, errors.New("RPC payload is required")
	}
	var args []interface{}
	if err := json.Unmarshal(req.Payload, &args); err != nil {
		return req, nil, errors.New("RPC payload must be a positional argument array")
	}
	if len(args) > WebSocketMaxArguments {
		return req, nil, errors.New("too many RPC arguments")
	}
	return req, args, nil
}

// NormalizeWebSocketHost validates an explicitly configured public host.
// It is intended for configuration validation, not for trusting Host headers.
func NormalizeWebSocketHost(host string) (string, error) {
	host = strings.TrimSpace(host)
	if host == "" || strings.ContainsAny(host, "/?#@") {
		return "", errors.New("invalid websocket host")
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		if h == "" { return "", errors.New("invalid websocket host") }
		return strings.ToLower(host), nil
	}
	if strings.Contains(host, ":") && net.ParseIP(strings.Trim(host, "[]")) == nil {
		return "", errors.New("invalid websocket host")
	}
	return strings.ToLower(host), nil
}
