package rtmp

import (
	"errors"
	"fmt"
)

// WebSocketBootstrapRequest carries the credentials and server-resolved line
// selection needed to initialize the two logical connections. The caller must
// resolve LineID from trusted server configuration before invoking Bootstrap.
type WebSocketBootstrapRequest struct {
	Global GlobalBootstrapRequest
	Scene  SceneBootstrapRequest
}

// Bootstrap authenticates the global connection first, then the scene
// connection. Any partial failure closes the owner so no orphan logical
// connection remains registered. Line authorization remains the responsibility
// of the HTTP gateway's server-side line resolver.
func (s *WebSocketSession) Bootstrap(req WebSocketBootstrapRequest) error {
	if s == nil || s.Global == nil || s.Scene == nil {
		return errors.New("websocket logical connections are unavailable")
	}
	tokenBootstrap := req.Global.BySession == "sirius_token" && req.Scene.BySession == "sirius_token"
	if req.Global.Password == "" || req.Scene.Password == "" ||
		req.Global.Password != req.Scene.Password ||
		(!tokenBootstrap && (req.Global.Username == "" || req.Scene.Username == "" || req.Global.Username != req.Scene.Username)) {
		_ = s.Close()
		return errors.New("global and scene bootstrap credentials must match")
	}
	if req.Global.ConnectType != req.Scene.ConnectType ||
		req.Global.Time != req.Scene.Time ||
		req.Global.BySession != req.Scene.BySession {
		_ = s.Close()
		return errors.New("global and scene bootstrap proof fields must match")
	}

	if err := s.Global.BootstrapGlobal(req.Global); err != nil {
		_ = s.Close()
		return fmt.Errorf("global bootstrap failed: %w", err)
	}

	// The scene connection is authenticated independently by the existing
	// handler; compare server-derived account IDs before accepting the session.
	if err := s.Scene.BootstrapScene(req.Scene); err != nil {
		_ = s.Close()
		return fmt.Errorf("scene bootstrap failed: %w", err)
	}
	globalState := s.Global.GetSession()
	sceneState := s.Scene.GetSession()
	if globalState == nil || sceneState == nil ||
		globalState.AccountID == "" || globalState.AccountID != sceneState.AccountID {
		_ = s.Close()
		return errors.New("global and scene authentication resolved to different accounts")
	}
	return nil
}
