package adminhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

var staffPermissionCatalog = map[string]bool{
	"players.read": true, "players.ban": true, "players.unban": true,
	"tickets.read": true, "tickets.reply": true,
}

type staffRoleItem struct {
	AccountID string `json:"accountId"`
	Username string `json:"username"`
	Role string `json:"role"`
	Permissions []string `json:"permissions"`
	UpdatedAt string `json:"updatedAt"`
}

type staffRolePayload struct {
	Username string `json:"username"`
	Role string `json:"role"`
	Permissions []string `json:"permissions"`
}

// SetStaffRoleDB wires the auth database pool used for server-side role checks.
func (s *Server) SetStaffRoleDB(pool *pgxpool.Pool) { s.staffRoleDB = pool }

func (s *Server) bearerSession(r *http.Request) string {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(value) > 7 && strings.EqualFold(value[:7], "Bearer ") {
		return strings.TrimSpace(value[7:])
	}
	return strings.TrimSpace(r.Header.Get("X-Sirius-Session"))
}

func (s *Server) currentPortalAccount(r *http.Request) (string, string, error) {
	if s.authService == nil { return "", "", pgx.ErrNoRows }
	token := s.bearerSession(r)
	if len(token) != 64 { return "", "", pgx.ErrNoRows }
	session, err := s.authService.ValidateSession(r.Context(), token)
	if err != nil || session == nil { return "", "", pgx.ErrNoRows }
	return session.AccountID.String(), session.Username, nil
}

func (s *Server) accountRole(ctx context.Context, accountID string) (string, []string, error) {
	if s.staffRoleDB == nil { return "", nil, pgx.ErrNoRows }
	var role string
	var permissions []string
	err := s.staffRoleDB.QueryRow(ctx,
		`SELECT role, permissions FROM public.account_staff_roles WHERE account_id = $1`, accountID,
	).Scan(&role, &permissions)
	if err == pgx.ErrNoRows { return "player", []string{}, nil }
	return role, permissions, err
}

func (s *Server) handlePortalMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		s.writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false})
		return
	}
	accountID, username, err := s.currentPortalAccount(r)
	if err != nil {
		s.writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "message": "Sessão inválida."})
		return
	}
	if s.staffRoleDB == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "message": "Controle de cargos ainda não configurado."})
		return
	}
	role, permissions, err := s.accountRole(r.Context(), accountID)
	if err != nil {
		s.logger.Error("portal role lookup failed", zap.Error(err))
		s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "accountId": accountID, "username": username, "role": role, "permissions": permissions})
}

func (s *Server) requireADM(w http.ResponseWriter, r *http.Request) (string, bool) {
	accountID, _, err := s.currentPortalAccount(r)
	if err != nil {
		s.writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "message": "Sessão inválida."})
		return "", false
	}
	if s.staffRoleDB == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "message": "Controle de cargos ainda não configurado."})
		return "", false
	}
	role, _, err := s.accountRole(r.Context(), accountID)
	if err != nil || role != "adm" {
		s.writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "message": "Apenas ADM pode administrar cargos e permissões."})
		return "", false
	}
	return accountID, true
}

func (s *Server) handleStaffRoles(w http.ResponseWriter, r *http.Request) {
	actorID, ok := s.requireADM(w, r)
	if !ok { return }
	switch r.Method {
	case http.MethodGet:
		rows, err := s.staffRoleDB.Query(r.Context(), `
			SELECT r.account_id::text, a.username, r.role, r.permissions, r.updated_at
			FROM public.account_staff_roles r
			JOIN public.accounts a ON a.id = r.account_id
			ORDER BY CASE r.role WHEN 'adm' THEN 0 ELSE 1 END, lower(a.username)`)
		if err != nil {
			s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false})
			return
		}
		defer rows.Close()
		items := make([]staffRoleItem, 0)
		for rows.Next() {
			var item staffRoleItem
			var updated time.Time
			if err := rows.Scan(&item.AccountID, &item.Username, &item.Role, &item.Permissions, &updated); err != nil {
				s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false})
				return
			}
			item.UpdatedAt = updated.UTC().Format(time.RFC3339)
			items = append(items, item)
		}
		if rows.Err() != nil {
			s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false})
			return
		}
		s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
	case http.MethodPut:
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		var input staffRolePayload
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			s.writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Dados inválidos."})
			return
		}
		input.Username = strings.TrimSpace(input.Username)
		input.Role = strings.ToLower(strings.TrimSpace(input.Role))
		if input.Username == "" || (input.Role != "staff" && input.Role != "none") {
			s.writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Informe usuário e cargo staff ou none."})
			return
		}
		permissions := append([]string(nil), input.Permissions...)
		for _, permission := range permissions {
			if !staffPermissionCatalog[permission] {
				s.writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Permissão desconhecida: " + permission})
				return
			}
		}
		sort.Strings(permissions)
		for i := 1; i < len(permissions); i++ {
			if permissions[i] == permissions[i-1] {
				s.writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Permissões duplicadas."})
				return
			}
		}
		tx, err := s.staffRoleDB.Begin(r.Context())
		if err != nil {
			s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false})
			return
		}
		defer tx.Rollback(r.Context())
		var targetID string
		err = tx.QueryRow(r.Context(), `SELECT id::text FROM public.accounts WHERE lower(username) = lower($1) FOR UPDATE`, input.Username).Scan(&targetID)
		if err != nil {
			s.writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "message": "Conta não encontrada."})
			return
		}
		if targetID == actorID {
			s.writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "message": "ADM não pode alterar o próprio cargo."})
			return
		}
		var oldRole string
		var oldPermissions []string
		err = tx.QueryRow(r.Context(), `SELECT role, permissions FROM public.account_staff_roles WHERE account_id = $1 FOR UPDATE`, targetID).Scan(&oldRole, &oldPermissions)
		if err == pgx.ErrNoRows {
			oldRole, oldPermissions = "", []string{}
		} else if err != nil {
			s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false})
			return
		}
		if oldRole == "adm" {
			s.writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "message": "Cargo ADM não pode ser alterado por esta operação."})
			return
		}
		newPermissions := permissions
		if input.Role == "none" {
			newPermissions = []string{}
			_, err = tx.Exec(r.Context(), `DELETE FROM public.account_staff_roles WHERE account_id = $1`, targetID)
		} else {
			_, err = tx.Exec(r.Context(), `
				INSERT INTO public.account_staff_roles (account_id, role, permissions, updated_at)
				VALUES ($1, 'staff', $2, now())
				ON CONFLICT (account_id) DO UPDATE
				SET role = 'staff', permissions = EXCLUDED.permissions, updated_at = now()`, targetID, newPermissions)
		}
		if err != nil {
			s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "message": "Não foi possível salvar o cargo."})
			return
		}
		action := "staff_updated"
		if oldRole == "" && input.Role == "staff" { action = "staff_granted" }
		if input.Role == "none" { action = "staff_removed" }
		_, err = tx.Exec(r.Context(), `
			INSERT INTO public.staff_role_audit
			(actor_account_id, target_account_id, action, old_role, new_role, old_permissions, new_permissions)
			VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, 'none'), $6, $7)`,
			actorID, targetID, action, oldRole, input.Role, oldPermissions, newPermissions)
		if err != nil {
			s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false})
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			s.writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false})
			return
		}
		s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Cargo e permissões atualizados."})
	default:
		w.Header().Set("Allow", "GET, PUT")
		s.writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false})
	}
}
