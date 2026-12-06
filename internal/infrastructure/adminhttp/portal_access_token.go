package adminhttp

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"go.uber.org/zap"
)

func hashPortalAccessToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// handleCreatePortalAccessToken creates or resets the account's permanent
// game link. The raw token is returned only once; only its digest is persisted.
func (s *Server) handleCreatePortalAccessToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		s.writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "message": "Método não permitido."})
		return
	}
	accountID, username, err := s.currentPortalAccount(r)
	if err != nil {
		s.writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "message": "Entre novamente no portal para continuar."})
		return
	}
	if s.staffRoleDB == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "message": "Armazenamento de acesso ainda não configurado."})
		return
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		s.logger.Error("portal access token generation failed", zap.Error(err))
		s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": "Não foi possível gerar o link agora."})
		return
	}
	token := hex.EncodeToString(raw)
	_, err = s.staffRoleDB.Exec(r.Context(),
		`UPDATE public.accounts SET portal_access_token_hash = $1 WHERE id = $2`,
		hashPortalAccessToken(token), accountID,
	)
	if err != nil {
		s.logger.Error("portal access token persistence failed", zap.String("username", username), zap.Error(err))
		s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": "Não foi possível salvar o link. Verifique a migração do portal."})
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	s.writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"username": username,
		"accessToken": token,
		"playUrl": "/s/sv/play.html?user=" + token + "&isExpand=true",
		"message": "Link permanente criado. O link anterior foi invalidado.",
	})
}
