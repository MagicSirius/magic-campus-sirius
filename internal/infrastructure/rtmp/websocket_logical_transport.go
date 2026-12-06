package rtmp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
)

// WebSocketLogicalTransport scopes messages on one physical WebSocket to one
// logical game connection (global or scene). Closing this view does not close
// the shared socket; the owning WebSocket session closes the root transport
// only after both logical Connections have been removed.
type WebSocketLogicalTransport struct {
	root *WebSocketTransport
	role string
	requestMu sync.Mutex
	requestIDs map[int64]string
}

func NewWebSocketLogicalTransport(root *WebSocketTransport, role string) (*WebSocketLogicalTransport, error) {
	if root == nil {
		return nil, errors.New("root WebSocket transport is nil")
	}
	if role != "global" && role != "scene" {
		return nil, fmt.Errorf("unsupported logical WebSocket role %q", role)
	}
	return &WebSocketLogicalTransport{root: root, role: role, requestIDs: make(map[int64]string)}, nil
}

func (t *WebSocketLogicalTransport) Kind() string { return "websocket-json-v1/" + t.role }

// Close intentionally does not close the physical WebSocket. The session owner
// controls the lifetime of the shared socket and both logical game connections.
func (t *WebSocketLogicalTransport) Close() error { return nil }

func (t *WebSocketLogicalTransport) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	return t.write(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "callback", Method: method, Payload: args}, false)
}

func (t *WebSocketLogicalTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.write(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "callback", Method: method, Payload: args}, true)
}

func (t *WebSocketLogicalTransport) WriteResult(ctx context.Context, txID int64, result interface{}) error {
	return t.write(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "rpc.result", RequestID: t.takeRequestID(txID), TransactionID: txID, Payload: result}, true)
}

func (t *WebSocketLogicalTransport) WriteError(ctx context.Context, txID int64, err error) error {
	message := "request failed"
	if err != nil { message = err.Error() }
	return t.write(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "rpc.error", RequestID: t.takeRequestID(txID), TransactionID: txID, Error: message}, true)
}

func (t *WebSocketLogicalTransport) registerRequest(txID int64, requestID string) {
	if t == nil || txID <= 0 || requestID == "" { return }
	t.requestMu.Lock()
	t.requestIDs[txID] = requestID
	t.requestMu.Unlock()
}

func (t *WebSocketLogicalTransport) takeRequestID(txID int64) string {
	if t == nil || txID <= 0 { return "" }
	t.requestMu.Lock()
	defer t.requestMu.Unlock()
	requestID := t.requestIDs[txID]
	delete(t.requestIDs, txID)
	return requestID
}

func (t *WebSocketLogicalTransport) clearRequest(txID int64) {
	if t == nil || txID <= 0 { return }
	t.requestMu.Lock()
	delete(t.requestIDs, txID)
	t.requestMu.Unlock()
}

func (t *WebSocketLogicalTransport) write(ctx context.Context, envelope WebSocketEnvelope, wait bool) error {
	if t == nil || t.root == nil { return io.ErrClosedPipe }
	envelope.Connection = t.role
	return t.root.enqueue(ctx, envelope, wait)
}

var _ Transport = (*WebSocketLogicalTransport)(nil)
