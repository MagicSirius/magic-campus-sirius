package rtmp

import "testing"

func TestDecodeWebSocketRPCRequestAcceptsOnlyVersionedPositionalRPC(t *testing.T) {
	raw := []byte(`{"version":1,"type":"rpc","connection":"global","requestId":"req-1","method":"getLineInfo","transactionId":4,"payload":["arg",7]}`)
	req, args, err := DecodeWebSocketRPCRequest(raw)
	if err != nil { t.Fatal(err) }
	if req.Connection != "global" || req.Method != "getLineInfo" || req.TransactionID != 4 { t.Fatalf("unexpected request: %#v", req) }
	if len(args) != 2 || args[0] != "arg" || args[1] != float64(7) { t.Fatalf("unexpected args: %#v", args) }
}

func TestDecodeWebSocketRPCRequestRejectsInvalidShapes(t *testing.T) {
	cases := []string{
		`{"version":2,"type":"rpc","connection":"global","requestId":"r","method":"x","payload":[]}`,
		`{"version":1,"type":"callback","connection":"global","requestId":"r","method":"x","payload":[]}`,
		`{"version":1,"type":"rpc","connection":"admin","requestId":"r","method":"x","payload":[]}`,
		`{"version":1,"type":"rpc","connection":"scene","method":"x","payload":[]}`,
		`{"version":1,"type":"rpc","connection":"scene","requestId":"r","method":"","payload":[]}`,
		`{"version":1,"type":"rpc","connection":"scene","requestId":"r","method":"x","payload":{}}`,
		`{"version":1,"type":"rpc","connection":"scene","requestId":"r","method":"x","transactionId":-1,"payload":[]}`,
	}
	for _, raw := range cases {
		if _, _, err := DecodeWebSocketRPCRequest([]byte(raw)); err == nil { t.Errorf("expected rejection for %s", raw) }
	}
}

func TestWebSocketOriginPolicyRequiresExactConfiguredOrigin(t *testing.T) {
	policy := WebSocketOriginPolicy{Allowed: []string{"https://game.example.com", "http://localhost:8080"}}
	for _, origin := range []string{"https://game.example.com", "http://localhost:8080"} {
		if !policy.Allows(origin) { t.Errorf("expected origin allowed: %s", origin) }
	}
	for _, origin := range []string{"", "https://evil.example.com", "https://game.example.com.evil.test", "null", "*", "javascript://game.example.com"} {
		if policy.Allows(origin) { t.Errorf("expected origin rejected: %s", origin) }
	}
	if (WebSocketOriginPolicy{}).Allows("https://game.example.com") { t.Fatal("empty allow-list must reject all origins") }
}

func TestNormalizeWebSocketHost(t *testing.T) {
	got, err := NormalizeWebSocketHost("Game.Example.com:443")
	if err != nil || got != "game.example.com:443" { t.Fatalf("unexpected normalized host %q, %v", got, err) }
	for _, host := range []string{"", "https://example.com", "user@example.com", "example.com/path"} {
		if _, err := NormalizeWebSocketHost(host); err == nil { t.Errorf("expected invalid host rejection: %q", host) }
	}
}
