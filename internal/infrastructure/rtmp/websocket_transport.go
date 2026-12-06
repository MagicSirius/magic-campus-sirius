package rtmp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	WebSocketProtocolVersion = 1
	webSocketWriteQueueSize  = 128
	webSocketMaxEnvelopeSize = 1 << 20
)

// WebSocketMessageConn is deliberately smaller than a concrete WebSocket
// library connection. The HTTP adapter owns handshake, Origin validation,
// read deadlines, ping/pong and frame-size enforcement; this transport owns
// ordered, bounded outbound game messages.
type WebSocketMessageConn interface {
	WriteMessage(messageType int, data []byte) error
	Close() error
}

const webSocketTextMessage = 1

type WebSocketEnvelope struct {
	Version       int         `json:"version"`
	Type          string      `json:"type"`
	Connection    string      `json:"connection,omitempty"`
	RequestID     string      `json:"requestId,omitempty"`
	Method        string      `json:"method,omitempty"`
	TransactionID int64       `json:"transactionId,omitempty"`
	Payload       interface{} `json:"payload,omitempty"`
	Error         string      `json:"error,omitempty"`
}

type websocketWrite struct {
	ctx     context.Context
	payload []byte
	result  chan error
}

// WebSocketTransport implements the existing Transport contract. A single
// writer goroutine serializes every envelope, preserving callback order and
// bounding memory under slow browser clients.
type WebSocketTransport struct {
	conn      WebSocketMessageConn
	queue     chan websocketWrite
	done      chan struct{}
	closeOnce sync.Once
	mu        sync.RWMutex
	closed    bool
}

func NewWebSocketTransport(conn WebSocketMessageConn) (*WebSocketTransport, error) {
	if conn == nil {
		return nil, errors.New("websocket message connection is nil")
	}
	t := &WebSocketTransport{
		conn: conn,
		queue: make(chan websocketWrite, webSocketWriteQueueSize),
		done: make(chan struct{}),
	}
	go t.writeLoop()
	return t, nil
}

func (t *WebSocketTransport) Kind() string { return "websocket-json-v1" }

func (t *WebSocketTransport) Close() error {
	var closeErr error
	t.closeOnce.Do(func() {
		t.mu.Lock()
		t.closed = true
		t.mu.Unlock()
		close(t.done)
		closeErr = t.conn.Close()
	})
	return closeErr
}

func (t *WebSocketTransport) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	return t.enqueue(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "callback", Method: method, Payload: args}, false)
}

func (t *WebSocketTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.enqueue(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "callback", Method: method, Payload: args}, true)
}

func (t *WebSocketTransport) WriteResult(ctx context.Context, txID int64, result interface{}) error {
	return t.enqueue(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "rpc.result", TransactionID: txID, Payload: result}, true)
}

func (t *WebSocketTransport) WriteError(ctx context.Context, txID int64, err error) error {
	message := "request failed"
	if err != nil {
		message = err.Error()
	}
	return t.enqueue(ctx, WebSocketEnvelope{Version: WebSocketProtocolVersion, Type: "rpc.error", TransactionID: txID, Error: message}, true)
}

func (t *WebSocketTransport) enqueue(ctx context.Context, envelope WebSocketEnvelope, wait bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("marshal websocket envelope: %w", err)
	}
	if len(payload) > webSocketMaxEnvelopeSize {
		return fmt.Errorf("websocket envelope exceeds %d bytes", webSocketMaxEnvelopeSize)
	}
	var result chan error
	if wait {
		result = make(chan error, 1)
	}
	item := websocketWrite{ctx: ctx, payload: payload, result: result}

	t.mu.RLock()
	closed := t.closed
	t.mu.RUnlock()
	if closed {
		return errors.New("websocket transport closed")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.done:
		return errors.New("websocket transport closed")
	case t.queue <- item:
	default:
		return errors.New("websocket outbound queue is full")
	}
	if !wait {
		return nil
	}
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-t.done:
		return errors.New("websocket transport closed")
	}
}

func (t *WebSocketTransport) writeLoop() {
	for {
		select {
		case <-t.done:
			return
		case item := <-t.queue:
			if err := item.ctx.Err(); err != nil {
				if item.result != nil { item.result <- err }
				continue
			}
			err := t.conn.WriteMessage(webSocketTextMessage, item.payload)
			if item.result != nil { item.result <- err }
			if err != nil {
				_ = t.Close()
				return
			}
		}
	}
}

// DecodeWebSocketEnvelope validates the versioned JSON envelope before an
// inbound adapter routes a request to a logical Connection. Method authorization
// and authentication remain responsibilities of the gateway/router.
func DecodeWebSocketEnvelope(data []byte) (WebSocketEnvelope, error) {
	if len(data) == 0 || len(data) > webSocketMaxEnvelopeSize {
		return WebSocketEnvelope{}, fmt.Errorf("invalid websocket envelope size")
	}
	var envelope WebSocketEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return WebSocketEnvelope{}, fmt.Errorf("invalid websocket envelope: %w", err)
	}
	if envelope.Version != WebSocketProtocolVersion {
		return WebSocketEnvelope{}, fmt.Errorf("unsupported websocket protocol version: %d", envelope.Version)
	}
	if envelope.Type == "" {
		return WebSocketEnvelope{}, errors.New("websocket envelope type is required")
	}
	return envelope, nil
}

// Keep the write timeout policy close to the transport implementation.
func WebSocketWriteTimeout() time.Duration { return 5 * time.Second }
