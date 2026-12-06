package rtmp

import (
	"errors"
	"sync"
)

// WebSocketSession owns the physical browser socket and the two logical game
// connections (global and scene) multiplexed over it. The owner is the only
// component allowed to close the root transport.
type WebSocketSession struct {
	server *Server
	root *WebSocketTransport
	Global *Connection
	Scene *Connection
	closeOnce sync.Once
	closeErr error
}

func (s *Server) NewWebSocketSession(socket WebSocketMessageConn) (*WebSocketSession, error) {
	if s == nil {
		return nil, errors.New("RTMP game server is nil")
	}
	root, err := NewWebSocketTransport(socket)
	if err != nil {
		return nil, err
	}
	globalTransport, err := NewWebSocketLogicalTransport(root, "global")
	if err != nil {
		_ = root.Close()
		return nil, err
	}
	sceneTransport, err := NewWebSocketLogicalTransport(root, "scene")
	if err != nil {
		_ = root.Close()
		return nil, err
	}

	global := s.AllocateConnection()
	global.SetTransport(globalTransport)
	scene := s.AllocateConnection()
	scene.SetTransport(sceneTransport)

	return &WebSocketSession{
		server: s,
		root: root,
		Global: global,
		Scene: scene,
	}, nil
}

// Close is idempotent. Both logical connections are removed through the same
// server cleanup path used by RTMP before the shared socket is closed.
func (s *WebSocketSession) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		if s.Global != nil {
			s.Global.Close()
			s.server.RemoveConnection(s.Global.ID)
		}
		if s.Scene != nil {
			s.Scene.Close()
			s.server.RemoveConnection(s.Scene.ID)
		}
		if s.root != nil {
			s.closeErr = s.root.Close()
		}
	})
	return s.closeErr
}
