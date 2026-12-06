package rtmp

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeWebSocketMessageConn struct {
	mu       sync.Mutex
	messages [][]byte
	closed   bool
	writeErr error
}

func (f *fakeWebSocketMessageConn) WriteMessage(_ int, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed { return errors.New("closed") }
	if f.writeErr != nil { return f.writeErr }
	f.messages = append(f.messages, append([]byte(nil), data...))
	return nil
}
func (f *fakeWebSocketMessageConn) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func TestWebSocketTransportWritesVersionedCallbacksAndResults(t *testing.T) {
	conn := &fakeWebSocketMessageConn{}
	transport, err := NewWebSocketTransport(conn)
	if err != nil { t.Fatal(err) }
	defer transport.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := transport.WriteCommandSync(ctx, "onLineList", []interface{}{"v1"}); err != nil { t.Fatal(err) }
	if err := transport.WriteResult(ctx, 9, map[string]interface{}{"ok": true}); err != nil { t.Fatal(err) }

	conn.mu.Lock()
	defer conn.mu.Unlock()
	if len(conn.messages) != 2 { t.Fatalf("expected 2 messages, got %d", len(conn.messages)) }
	var first, second WebSocketEnvelope
	if err := json.Unmarshal(conn.messages[0], &first); err != nil { t.Fatal(err) }
	if err := json.Unmarshal(conn.messages[1], &second); err != nil { t.Fatal(err) }
	if first.Version != 1 || first.Type != "callback" || first.Method != "onLineList" { t.Fatalf("unexpected callback: %#v", first) }
	if second.Version != 1 || second.Type != "rpc.result" || second.TransactionID != 9 { t.Fatalf("unexpected result: %#v", second) }
}

func TestDecodeWebSocketEnvelopeValidatesVersionAndType(t *testing.T) {
	valid, err := DecodeWebSocketEnvelope([]byte(`{"version":1,"type":"rpc","method":"sendCharList"}`))
	if err != nil || valid.Type != "rpc" { t.Fatalf("valid envelope rejected: %#v, %v", valid, err) }
	for _, payload := range [][]byte{
		[]byte(`{"version":2,"type":"rpc"}`),
		[]byte(`{"version":1}`),
		[]byte("{"),
	} {
		if _, err := DecodeWebSocketEnvelope(payload); err == nil { t.Fatalf("expected invalid envelope rejection: %s", payload) }
	}
}

func TestWebSocketTransportRejectsWritesAfterClose(t *testing.T) {
	conn := &fakeWebSocketMessageConn{}
	transport, err := NewWebSocketTransport(conn)
	if err != nil { t.Fatal(err) }
	if err := transport.Close(); err != nil { t.Fatal(err) }
	if err := transport.WriteCommand(context.Background(), "callback", nil); err == nil {
		t.Fatal("expected closed transport to reject writes")
	}
}
