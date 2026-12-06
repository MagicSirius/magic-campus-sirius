package rtmp

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"
)

type logicalMuxFakeConn struct {
	mu sync.Mutex
	messages [][]byte
	closed bool
}
func (f *logicalMuxFakeConn) WriteMessage(_ int, b []byte) error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.messages = append(f.messages, append([]byte(nil), b...))
	return nil
}
func (f *logicalMuxFakeConn) Close() error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.closed = true
	return nil
}

func TestWebSocketLogicalTransportsMultiplexRolesOnSharedSocket(t *testing.T) {
	socket := &logicalMuxFakeConn{}
	root, err := NewWebSocketTransport(socket)
	if err != nil { t.Fatal(err) }
	defer root.Close()
	global, err := NewWebSocketLogicalTransport(root, "global")
	if err != nil { t.Fatal(err) }
	scene, err := NewWebSocketLogicalTransport(root, "scene")
	if err != nil { t.Fatal(err) }

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := global.WriteCommandSync(ctx, "onLineList", []interface{}{}); err != nil { t.Fatal(err) }
	if err := scene.WriteCommandSync(ctx, "onCharList", []interface{}{}); err != nil { t.Fatal(err) }

	socket.mu.Lock()
	defer socket.mu.Unlock()
	if len(socket.messages) != 2 { t.Fatalf("expected two messages, got %d", len(socket.messages)) }
	var first, second WebSocketEnvelope
	if err := json.Unmarshal(socket.messages[0], &first); err != nil { t.Fatal(err) }
	if err := json.Unmarshal(socket.messages[1], &second); err != nil { t.Fatal(err) }
	if first.Connection != "global" || first.Method != "onLineList" { t.Fatalf("unexpected global message: %#v", first) }
	if second.Connection != "scene" || second.Method != "onCharList" { t.Fatalf("unexpected scene message: %#v", second) }

	if err := global.Close(); err != nil { t.Fatal(err) }
	if socket.closed { t.Fatal("closing a logical transport must not close shared socket") }
}
