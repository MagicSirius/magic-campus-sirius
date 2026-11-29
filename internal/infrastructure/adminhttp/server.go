// Open-sourced by BaoLT

// Admin HTTP server exposes read/write endpoints for the web dashboard.
package adminhttp

import (
	"context"
	"crypto/subtle"
	"crypto/md5"
	"encoding/hex"
	"regexp"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	appactivity "mcgame-server/internal/application/activity"
	appauth "mcgame-server/internal/application/auth"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/social"
	"mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
)

type SessionProvider interface {
	GetOnlineSessionSnapshots() []rtmp.OnlineSessionSnapshot
	GetConnectionByCharacterID(characterID string) *rtmp.Connection
	BroadcastToAll(method string, data interface{})
}

type HotStateProvider interface {
	GetHotState(charID int64) *cache.PlayerHotState
}

type CharacterProvider interface {
	FindByID(ctx context.Context, id int64) (*character.Character, error)
}

type CharacterUpdater interface {
	Update(ctx context.Context, char *character.Character) error
}

type PlayerTransporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type CharacterCacheUpdater interface {
	UpdateCachedCharacter(charID int64, fn func(*character.Character)) *character.Character
}

type ItemProvider interface {
	FindByCharacterID(ctx context.Context, charID int64) ([]*item.Item, error)
	FindByCharacterAndSlotType(ctx context.Context, charID int64, slotType item.SlotType) ([]*item.Item, error)
	Create(ctx context.Context, it *item.Item) error
	Update(ctx context.Context, it *item.Item) error
	UpdateStack(ctx context.Context, id int64, stackCount int) error
	Delete(ctx context.Context, id int64) error
}

type ItemFinder interface {
	FindByID(ctx context.Context, id int64) (*item.Item, error)
}

type ItemTemplateProvider interface {
	GetEquipmentTemplate(templateID int) *models.EquiptTemplateTemplate
	GetItemTemplate(templateID int) *models.ItemTemplateTemplate
}

type PetProvider interface {
	FindByID(ctx context.Context, id int64) (*pet.Pet, error)
	FindByCharacterID(ctx context.Context, characterID int64) ([]*pet.Pet, error)
	Save(ctx context.Context, p *pet.Pet) error
	Delete(ctx context.Context, id int64) error
}

type PlayerDataSaver interface {
	SavePlayer(ctx context.Context, charID int64) error
}

type StatFeatureStore interface {
	ListCharacterFeatureStates(ctx context.Context, charID int64) ([]*statfeature.CharacterFeatureState, error)
	UpsertCharacterFeatureState(ctx context.Context, state *statfeature.CharacterFeatureState) error
}

type RelationshipStore interface {
	ListByCharacterAll(ctx context.Context, characterID int64) ([]*social.Relationship, error)
	CreateTyped(ctx context.Context, rel *social.Relationship) error
	Create(ctx context.Context, rel *social.Relationship) error
	UpdateIntimacy(ctx context.Context, id int64, intimacy int) error
	UpdateNickname(ctx context.Context, id int64, nickname string) error
	UpdateGroup(ctx context.Context, id int64, groupID int) error
	ChangeType(ctx context.Context, id int64, newType int) error
	DeleteByIDAny(ctx context.Context, id int64) error
	GetCharacterIDByName(ctx context.Context, name string) (int64, string, error)
}

type Server struct {
	config                config.AdminHTTPConfig
	environment           string
	logger                *zap.Logger
	sessionProvider       SessionProvider
	hotStateProvider      HotStateProvider
	characterProvider     CharacterProvider
	characterUpdater      CharacterUpdater
	characterCacheUpdater CharacterCacheUpdater
	playerTransporter     PlayerTransporter
	itemProvider          ItemProvider
	itemFinder            ItemFinder
	templateProvider      ItemTemplateProvider
	petProvider           PetProvider
	playerDataSaver       PlayerDataSaver
	statFeatureStore      StatFeatureStore
	relationshipStore     RelationshipStore
	activityService       *appactivity.StartedActivityService
	authService           *appauth.Service
	server                *http.Server
}

type playerSessionItem struct {
	CharacterID int64  `json:"characterId"`
	AccountID   string `json:"accountId"`
	Username    string `json:"username"`
	MapID       int    `json:"mapId"`
	ChannelID   int    `json:"channelId"`
	LastActive  string `json:"lastActiveAt"`
	ConnectedAt string `json:"connectedAt"`
	Position    struct {
		X int `json:"x"`
		Y int `json:"y"`
	} `json:"position"`
}

type playerSessionsResponse struct {
	OK          bool                `json:"ok"`
	Items       []playerSessionItem `json:"items"`
	Total       int                 `json:"total"`
	RefreshedAt string              `json:"refreshedAt"`
}

func NewServer(
	cfg config.AdminHTTPConfig,
	environment string,
	logger *zap.Logger,
	sessionProvider SessionProvider,
	hotStateProvider HotStateProvider,
	characterProvider CharacterProvider,
	characterUpdater CharacterUpdater,
	characterCacheUpdater CharacterCacheUpdater,
	playerTransporter PlayerTransporter,
	itemProvider ItemProvider,
	itemFinder ItemFinder,
	templateProvider ItemTemplateProvider,
	petProvider PetProvider,
	playerDataSaver PlayerDataSaver,
	statFeatureStore StatFeatureStore,
	relationshipStore RelationshipStore,
	activityService *appactivity.StartedActivityService,
	authService *appauth.Service,
) *Server {
	return &Server{
		config:                cfg,
		environment:           environment,
		logger:                logger,
		sessionProvider:       sessionProvider,
		hotStateProvider:      hotStateProvider,
		characterProvider:     characterProvider,
		characterUpdater:      characterUpdater,
		characterCacheUpdater: characterCacheUpdater,
		playerTransporter:     playerTransporter,
		itemProvider:          itemProvider,
		itemFinder:            itemFinder,
		templateProvider:      templateProvider,
		petProvider:           petProvider,
		playerDataSaver:       playerDataSaver,
		statFeatureStore:      statFeatureStore,
		relationshipStore:     relationshipStore,
		activityService:       activityService,
		authService:           authService,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/admin/players/sessions", s.withAdminAuth(s.handlePlayerSessions))
	mux.HandleFunc("/api/admin/players/send-item", s.withAdminAuth(s.handlePlayerSendItem))
	mux.HandleFunc("/api/admin/players/action", s.withAdminAuth(s.handlePlayerAction))
	mux.HandleFunc("/api/admin/activities/broadcast", s.withAdminAuth(s.handleActivityBroadcast))
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/api/register", s.handleRegister)

	// Public game client assets (SWF, XML, images, and supporting files).
	// The frontend directory is copied into /app/frontend by the Dockerfile.
	mux.Handle("/", http.FileServer(http.Dir("/app/frontend")))

	s.server = &http.Server{
		Addr:    s.config.Address(),
		Handler: mux,
	}

	s.logger.Info("Admin HTTP server starting", zap.String("addr", s.config.Address()))

	err := s.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (s *Server) withAdminAuth(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        expected := strings.TrimSpace(s.config.Secret)
        if expected == "" {
            s.writeJSON(w, http.StatusServiceUnavailable, adminErrorResponse{
                OK: false, Message: "admin API secret is not configured",
            })
            return
        }

        provided := strings.TrimSpace(r.Header.Get("X-Admin-Secret"))
        if provided == "" {
            authorization := strings.TrimSpace(r.Header.Get("Authorization"))
            if len(authorization) >= 7 && strings.EqualFold(authorization[:7], "Bearer ") {
                provided = strings.TrimSpace(authorization[7:])
            }
        }

        if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
            s.writeJSON(w, http.StatusUnauthorized, adminErrorResponse{
                OK: false, Message: "admin authentication required",
            })
            return
        }

        next(w, r)
    }
}

func (s *Server) Stop() {
	if s.server == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.server.Shutdown(ctx)
}


var registrationUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}// Open-sourced by BaoLT

// Admin HTTP server exposes read/write endpoints for the web dashboard.
package adminhttp

import (
	"context"
	"crypto/subtle"
	"crypto/md5"
	"encoding/hex"
	"regexp"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	appactivity "mcgame-server/internal/application/activity"
	appauth "mcgame-server/internal/application/auth"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/social"
	"mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
)

type SessionProvider interface {
	GetOnlineSessionSnapshots() []rtmp.OnlineSessionSnapshot
	GetConnectionByCharacterID(characterID string) *rtmp.Connection
	BroadcastToAll(method string, data interface{})
}

type HotStateProvider interface {
	GetHotState(charID int64) *cache.PlayerHotState
}

type CharacterProvider interface {
	FindByID(ctx context.Context, id int64) (*character.Character, error)
}

type CharacterUpdater interface {
	Update(ctx context.Context, char *character.Character) error
}

type PlayerTransporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type CharacterCacheUpdater interface {
	UpdateCachedCharacter(charID int64, fn func(*character.Character)) *character.Character
}

type ItemProvider interface {
	FindByCharacterID(ctx context.Context, charID int64) ([]*item.Item, error)
	FindByCharacterAndSlotType(ctx context.Context, charID int64, slotType item.SlotType) ([]*item.Item, error)
	Create(ctx context.Context, it *item.Item) error
	Update(ctx context.Context, it *item.Item) error
	UpdateStack(ctx context.Context, id int64, stackCount int) error
	Delete(ctx context.Context, id int64) error
}

type ItemFinder interface {
	FindByID(ctx context.Context, id int64) (*item.Item, error)
}

type ItemTemplateProvider interface {
	GetEquipmentTemplate(templateID int) *models.EquiptTemplateTemplate
	GetItemTemplate(templateID int) *models.ItemTemplateTemplate
}

type PetProvider interface {
	FindByID(ctx context.Context, id int64) (*pet.Pet, error)
	FindByCharacterID(ctx context.Context, characterID int64) ([]*pet.Pet, error)
	Save(ctx context.Context, p *pet.Pet) error
	Delete(ctx context.Context, id int64) error
}

type PlayerDataSaver interface {
	SavePlayer(ctx context.Context, charID int64) error
}

type StatFeatureStore interface {
	ListCharacterFeatureStates(ctx context.Context, charID int64) ([]*statfeature.CharacterFeatureState, error)
	UpsertCharacterFeatureState(ctx context.Context, state *statfeature.CharacterFeatureState) error
}

type RelationshipStore interface {
	ListByCharacterAll(ctx context.Context, characterID int64) ([]*social.Relationship, error)
	CreateTyped(ctx context.Context, rel *social.Relationship) error
	Create(ctx context.Context, rel *social.Relationship) error
	UpdateIntimacy(ctx context.Context, id int64, intimacy int) error
	UpdateNickname(ctx context.Context, id int64, nickname string) error
	UpdateGroup(ctx context.Context, id int64, groupID int) error
	ChangeType(ctx context.Context, id int64, newType int) error
	DeleteByIDAny(ctx context.Context, id int64) error
	GetCharacterIDByName(ctx context.Context, name string) (int64, string, error)
}

type Server struct {
	config                config.AdminHTTPConfig
	environment           string
	logger                *zap.Logger
	sessionProvider       SessionProvider
	hotStateProvider      HotStateProvider
	characterProvider     CharacterProvider
	characterUpdater      CharacterUpdater
	characterCacheUpdater CharacterCacheUpdater
	playerTransporter     PlayerTransporter
	itemProvider          ItemProvider
	itemFinder            ItemFinder
	templateProvider      ItemTemplateProvider
	petProvider           PetProvider
	playerDataSaver       PlayerDataSaver
	statFeatureStore      StatFeatureStore
	relationshipStore     RelationshipStore
	activityService       *appactivity.StartedActivityService
	authService           *appauth.Service
	server                *http.Server
}

type playerSessionItem struct {
	CharacterID int64  `json:"characterId"`
	AccountID   string `json:"accountId"`
	Username    string `json:"username"`
	MapID       int    `json:"mapId"`
	ChannelID   int    `json:"channelId"`
	LastActive  string `json:"lastActiveAt"`
	ConnectedAt string `json:"connectedAt"`
	Position    struct {
		X int `json:"x"`
		Y int `json:"y"`
	} `json:"position"`
}

type playerSessionsResponse struct {
	OK          bool                `json:"ok"`
	Items       []playerSessionItem `json:"items"`
	Total       int                 `json:"total"`
	RefreshedAt string              `json:"refreshedAt"`
}

func NewServer(
	cfg config.AdminHTTPConfig,
	environment string,
	logger *zap.Logger,
	sessionProvider SessionProvider,
	hotStateProvider HotStateProvider,
	characterProvider CharacterProvider,
	characterUpdater CharacterUpdater,
	characterCacheUpdater CharacterCacheUpdater,
	playerTransporter PlayerTransporter,
	itemProvider ItemProvider,
	itemFinder ItemFinder,
	templateProvider ItemTemplateProvider,
	petProvider PetProvider,
	playerDataSaver PlayerDataSaver,
	statFeatureStore StatFeatureStore,
	relationshipStore RelationshipStore,
	activityService *appactivity.StartedActivityService,
	authService *appauth.Service,
) *Server {
	return &Server{
		config:                cfg,
		environment:           environment,
		logger:                logger,
		sessionProvider:       sessionProvider,
		hotStateProvider:      hotStateProvider,
		characterProvider:     characterProvider,
		characterUpdater:      characterUpdater,
		characterCacheUpdater: characterCacheUpdater,
		playerTransporter:     playerTransporter,
		itemProvider:          itemProvider,
		itemFinder:            itemFinder,
		templateProvider:      templateProvider,
		petProvider:           petProvider,
		playerDataSaver:       playerDataSaver,
		statFeatureStore:      statFeatureStore,
		relationshipStore:     relationshipStore,
		activityService:       activityService,
		authService:           authService,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/admin/players/sessions", s.withAdminAuth(s.handlePlayerSessions))
	mux.HandleFunc("/api/admin/players/send-item", s.withAdminAuth(s.handlePlayerSendItem))
	mux.HandleFunc("/api/admin/players/action", s.withAdminAuth(s.handlePlayerAction))
	mux.HandleFunc("/api/admin/activities/broadcast", s.withAdminAuth(s.handleActivityBroadcast))
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/api/register", s.handleRegister)

	// Public game client assets (SWF, XML, images, and supporting files).
	// The frontend directory is copied into /app/frontend by the Dockerfile.
	mux.Handle("/", http.FileServer(http.Dir("/app/frontend")))

	s.server = &http.Server{
		Addr:    s.config.Address(),
		Handler: mux,
	}

	s.logger.Info("Admin HTTP server starting", zap.String("addr", s.config.Address()))

	err := s.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (s *Server) withAdminAuth(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        expected := strings.TrimSpace(s.config.Secret)
        if expected == "" {
            s.writeJSON(w, http.StatusServiceUnavailable, adminErrorResponse{
                OK: false, Message: "admin API secret is not configured",
            })
            return
        }

        provided := strings.TrimSpace(r.Header.Get("X-Admin-Secret"))
        if provided == "" {
            authorization := strings.TrimSpace(r.Header.Get("Authorization"))
            if len(authorization) >= 7 && strings.EqualFold(authorization[:7], "Bearer ") {
                provided = strings.TrimSpace(authorization[7:])
            }
        }

        if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
            s.writeJSON(w, http.StatusUnauthorized, adminErrorResponse{
                OK: false, Message: "admin authentication required",
            })
            return
        }

        next(w, r)
    }
}

func (s *Server) Stop() {
	if s.server == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.server.Shutdown(ctx)
}

)

type registerPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email string `json:"email"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		s.writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"ok": false, "message": "Método não permitido."})
		return
	}
	if s.authService == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{"ok": false, "message": "Cadastro temporariamente indisponível."})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input registerPayload
	if err := decoder.Decode(&input); err != nil {
		s.writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "message": "Dados inválidos."})
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	input.Email = strings.TrimSpace(input.Email)
	if !registrationUsernamePattern.MatchString(input.Username) {
		s.writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "message": "O login deve ter de 3 a 20 caracteres: letras, números ou _."})
		return
	}
	if len(input.Password) < 8 || len(input.Password) > 72 {
		s.writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "message": "A senha deve ter entre 8 e 72 bytes."})
		return
	}
	if len(input.Email) > 254 || (input.Email != "" && (!strings.Contains(input.Email, "@") || strings.ContainsAny(input.Email, " \r\n\t"))) {
		s.writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "message": "E-mail inválido."})
		return
	}
	digest := md5.Sum([]byte(input.Password))
	passwordForGameClient := hex.EncodeToString(digest[:])
	err := s.authService.Register(r.Context(), &appauth.RegisterRequest{Username: input.Username, Password: passwordForGameClient, Email: input.Email})
	if err != nil {
		if pkgerrors.Is(err, pkgerrors.ErrAlreadyExists) {
			s.writeJSON(w, http.StatusConflict, map[string]interface{}{"ok": false, "message": "Este login já está em uso."})
			return
		}
		s.logger.Error("Public account registration failed", zap.Error(err))
		s.writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "message": "Não foi possível criar a conta agora."})
		return
	}
	s.writeJSON(w, http.StatusCreated, map[string]interface{}{"ok": true, "message": "Conta criada! Você já pode entrar no jogo."})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func (s *Server) handlePlayerSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	snapshots := s.sessionProvider.GetOnlineSessionSnapshots()
	items := make([]playerSessionItem, 0, len(snapshots))

	for _, snapshot := range snapshots {
		item := playerSessionItem{
			CharacterID: snapshot.CharacterIDNum,
			AccountID:   snapshot.AccountID,
			Username:    snapshot.Username,
			MapID:       snapshot.MapID,
			ChannelID:   snapshot.ChannelID,
			LastActive:  snapshot.LastActive.UTC().Format(time.RFC3339Nano),
			ConnectedAt: snapshot.ConnectedAt.UTC().Format(time.RFC3339Nano),
		}

		if s.hotStateProvider != nil {
			if hotState := s.hotStateProvider.GetHotState(snapshot.CharacterIDNum); hotState != nil {
				item.Position.X = int(hotState.PosX)
				item.Position.Y = int(hotState.PosY)
				if hotState.MapID > 0 {
					item.MapID = int(hotState.MapID)
				}
			}
		}

		items = append(items, item)
	}

	s.writeJSON(w, http.StatusOK, playerSessionsResponse{
		OK:          true,
		Items:       items,
		Total:       len(items),
		RefreshedAt: time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) storeReady(w http.ResponseWriter, ready bool, name string) bool {
	if ready {
		return true
	}
	s.writeJSON(w, http.StatusNotImplemented, adminErrorResponse{OK: false, Message: name + " not configured"})
	return false
}
